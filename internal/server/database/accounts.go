package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// How codes and sessions are limited. With 8 digits, someone who asks for every code
// that they can, and uses every try, needs centuries to open a given account.
const (
	CodeDigits   = 8
	CodeLifetime = 10 * time.Minute
	// CodeTries is how many times one code can be tried.
	CodeTries = 5
	// NameLifetime is how long a newcomer has to choose a name after the right code.
	NameLifetime = 30 * time.Minute

	LimitWindow     = time.Hour
	CodesPerAddress = 5
	// CodesPerNetwork is higher, because a whole office can share a network.
	CodesPerNetwork = 30

	// maxStarting is how many codes are stored at once. Each one can wait for the locks of
	// the others with a connection to the database, and the rest of the server needs some.
	maxStarting = 2

	SessionLifetime = 30 * 24 * time.Hour
)

// uniqueViolation is the code of Postgres for a value that is already there.
const uniqueViolation = "23505"

var (
	// ErrTooManyCodes means that an address or a network asked for too many codes.
	ErrTooManyCodes = errors.New("too many codes were asked for")
	// ErrWrongCode covers a code that is wrong, expired, used, tried too many times or
	// asked for by another browser, so that nobody learns which one it is.
	ErrWrongCode = errors.New("the code is wrong or no longer works")
	// ErrNameTaken means that someone else has this name.
	ErrNameTaken = errors.New("this name is taken")
)

// SignIn is a code that is about to leave for an address.
type SignIn struct {
	Email string
	// Network is where the request comes from.
	Network string
	// Browser and Code are the hashes of the secret of the browser, and of this secret
	// with the code.
	Browser, Code []byte
}

// StartSignIn stores a code, or returns ErrTooManyCodes. It never looks for an account,
// so its time and its answer say nothing about one.
func (s *Store) StartSignIn(ctx context.Context, signIn SignIn) error {
	select {
	case s.starting <- struct{}{}:
		defer func() { <-s.starting }()
	case <-ctx.Done():
		return ctx.Err()
	}
	// A flood of requests mostly stops here, which is faster than in the transaction.
	if err := underLimits(ctx, s.Queries, signIn); err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		queries := s.WithTx(tx)
		// Without the locks, requests at the same time would all be under the limit.
		if err := queries.LockAddress(ctx, signIn.Email); err != nil {
			return fmt.Errorf("lock an address: %w", err)
		}
		if err := queries.LockNetwork(ctx, signIn.Network); err != nil {
			return fmt.Errorf("lock a network: %w", err)
		}
		if err := underLimits(ctx, queries, signIn); err != nil {
			return err
		}
		return queries.CreateSignIn(ctx, store.CreateSignInParams{
			BrowserHash: signIn.Browser, Email: signIn.Email, Network: signIn.Network,
			CodeHash: signIn.Code, Seconds: CodeLifetime.Seconds(),
		})
	})
}

func underLimits(ctx context.Context, queries *store.Queries, signIn SignIn) error {
	count, err := queries.CountSignIns(ctx, store.CountSignInsParams{
		Email: signIn.Email, Network: signIn.Network, Seconds: LimitWindow.Seconds(),
	})
	if err != nil {
		return fmt.Errorf("count the codes: %w", err)
	}
	if count.ToAddress >= CodesPerAddress || count.FromNetwork >= CodesPerNetwork {
		return ErrTooManyCodes
	}
	return nil
}

// CheckCode uses a code. With an account, it opens the session and returns the name of
// the person. Without one, it returns no name, and NameAccount comes next.
func (s *Store) CheckCode(ctx context.Context, browser, code, session []byte) (username string, err error) {
	wrong := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		queries := s.WithTx(tx)
		tried, err := queries.TryCode(ctx, store.TryCodeParams{
			BrowserHash: browser, CodeHash: code, MaxTries: CodeTries, Seconds: NameLifetime.Seconds(),
		})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !tried.Verified) {
			// An error would roll back, and the try would not count.
			wrong = true
			return nil
		}
		if err != nil {
			return fmt.Errorf("try a code: %w", err)
		}
		user, err := queries.FindUserByEmail(ctx, tried.Email)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find an account: %w", err)
		}
		username = user.Username
		return openSession(ctx, queries, user, browser, session)
	})
	if err == nil && wrong {
		err = ErrWrongCode
	}
	return username, err
}

// NameAccount creates the account of a newcomer whose code was right, and opens their
// session. It returns their name, which is the one they already have if another browser
// of theirs was faster.
func (s *Store) NameAccount(ctx context.Context, browser, session []byte, username string) (name string, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		queries := s.WithTx(tx)
		email, err := queries.LockVerifiedSignIn(ctx, browser)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWrongCode
		}
		if err != nil {
			return fmt.Errorf("find a code: %w", err)
		}
		if err := queries.LockAddress(ctx, email); err != nil {
			return fmt.Errorf("lock an address: %w", err)
		}
		user, err := queries.FindUserByEmail(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			user, err = queries.CreateUser(ctx, store.CreateUserParams{Username: username, Email: email})
		}
		var refused *pgconn.PgError
		if errors.As(err, &refused) && refused.Code == uniqueViolation && refused.ConstraintName == "users_username_key" {
			return ErrNameTaken
		}
		if err != nil {
			return fmt.Errorf("create an account: %w", err)
		}
		name = user.Username
		return openSession(ctx, queries, user, browser, session)
	})
	return name, err
}

func openSession(ctx context.Context, queries *store.Queries, user store.User, browser, session []byte) error {
	if err := queries.UseSignIn(ctx, browser); err != nil {
		return fmt.Errorf("use a code: %w", err)
	}
	if err := queries.CreateSession(ctx, store.CreateSessionParams{
		UserID: user.ID, TokenHash: session, Seconds: SessionLifetime.Seconds(),
	}); err != nil {
		return fmt.Errorf("open a session: %w", err)
	}
	return nil
}

// Forget deletes the sessions that expired, and the codes that limits no longer count.
func (s *Store) Forget(ctx context.Context) error {
	return errors.Join(s.DeleteExpiredSessions(ctx), s.DeleteOldSignIns(ctx))
}
