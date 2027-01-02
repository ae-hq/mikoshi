package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"mime"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/server/database"
	"github.com/madaagain/mikoshi/internal/server/database/store"
	"github.com/madaagain/mikoshi/internal/server/email"
)

var (
	startDetails = fmt.Sprintf(`The body is JSON: `+"`{\"email\": \"ada@example.com\"}`"+`. The server sends a code of %d
digits to this address, and gives a cookie to the browser. The code works for %d minutes,
%d times at most, and only with this cookie.

| Status | Meaning |
| --- | --- |
| 204 | The code is on its way. The answer is the same when the address has no account. |
| 400 | This is not an email address. |
| 403 | The request comes from a web page of another site. |
| 415 | The body is not JSON. |
| 429 | In the last hour, this address received %d codes, or this network asked for %d. |
| 502 | The email cannot be sent. Try again later. |
| 503 | The server cannot use the database. Try again later. |`,
		database.CodeDigits, int(database.CodeLifetime.Minutes()), database.CodeTries,
		database.CodesPerAddress, database.CodesPerNetwork)

	codeDetails = fmt.Sprintf(`The body is JSON: `+"`{\"code\": \"12345678\"}`"+`. With the cookie of
[POST /api/sign-in](#post-apisign-in), the right code opens a session for %d days, in
another cookie that scripts cannot read.

It returns `+"`{\"username\": \"ada\"}`"+`, or `+"`{}`"+` when the address has no account yet. The person
then has %d minutes to choose a name with [POST /api/sign-in/name](#post-apisign-inname).

It answers 403 when the code is wrong, expired, already used, tried too many times or
asked for by another browser, without saying which one it is.`,
		int(database.SessionLifetime.Hours()/24), int(database.NameLifetime.Minutes()))

	nameDetails = fmt.Sprintf(`The body is JSON: `+"`{\"username\": \"ada\"}`"+`. It comes after the right code of an address
without an account, in the same browser. It creates the account, opens its session, and
returns the name.

A name has 1 to %d letters without accents, digits, `+"`-` or `_`"+`, and starts with a letter or a
digit. Teammates use it to ask something. It answers 400 when the name is not valid, 403
without the right code, and 409 when someone has this name, even with other capitals.`, maxUsername)
)

const meDetails = `It reads the cookie of the session, and answers 401 when there is none, or when it
expired.`

const signOutDetails = `It answers 204, even without a session. The cookie stops working everywhere, because the
server forgets it.`

const (
	maxBody     = 4 << 10
	maxEmail    = 254
	maxUsername = 32
)

var (
	// The rule of the email fields of browsers.
	validEmail = regexp.MustCompile("^[A-Za-z0-9.!#$%&'*+/=?^_`{|}~-]+@[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?(?:\\.[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*$")
	// People type it in a terminal, so it has no space, cannot look like an option, and
	// has no letter of another alphabet that looks like one of ours.
	validUsername = regexp.MustCompile(fmt.Sprintf(`^[A-Za-z0-9][A-Za-z0-9_-]{0,%d}$`, maxUsername-1))
)

// person is who a session belongs to.
type person struct {
	// Username is empty for someone who has no account yet.
	Username string `json:"username,omitempty"`
}

// startSignIn sends a code to an address.
func (s *server) startSignIn(w http.ResponseWriter, r *http.Request) {
	var asked struct {
		Email string `json:"email"`
	}
	if !readJSON(w, r, &asked) {
		return
	}
	address := strings.TrimSpace(asked.Email)
	if len(address) > maxEmail || !validEmail.MatchString(address) {
		http.Error(w, "this is not an email address", http.StatusBadRequest)
		return
	}
	// Only now, because some letters of other alphabets become an ASCII one.
	address = strings.ToLower(address)
	code, err := newCode()
	if err != nil {
		slog.Error("create a code", "error", err)
		http.Error(w, "the code cannot be created for now", http.StatusServiceUnavailable)
		return
	}
	browser := rand.Text()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), queryTimeout)
	defer cancel()
	err = s.database.StartSignIn(ctx, database.SignIn{
		Email: address, Network: s.network(r), Browser: hash(browser), Code: hash(browser + code),
	})
	if errors.Is(err, database.ErrTooManyCodes) {
		http.Error(w, "too many codes were asked for, try again in an hour", http.StatusTooManyRequests)
		return
	}
	if err != nil {
		refuseForNow(w, "store a code", err)
		return
	}
	message := email.SignInCode(address, code, s.settings.PublicURL.Host, database.CodeLifetime)
	if err := s.settings.Emails.Send(context.WithoutCancel(r.Context()), message); err != nil {
		slog.Error("send a code", "error", err)
		if errors.Is(err, email.ErrRefused) {
			s.giveCodeBack(r, browser)
		}
		http.Error(w, "the email cannot be sent for now", http.StatusBadGateway)
		return
	}
	s.setCookie(w, signInCookie, browser, database.CodeLifetime+database.NameLifetime)
	w.WriteHeader(http.StatusNoContent)
}

// giveCodeBack lets people try again during a failure, and still sign in after it.
func (s *server) giveCodeBack(r *http.Request, browser string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), queryTimeout)
	defer cancel()
	if err := s.database.FailSignIn(ctx, hash(browser)); err != nil {
		slog.Error("give a code back", "error", err)
	}
}

// checkCode signs a person in, or tells the page to ask for their name.
func (s *server) checkCode(w http.ResponseWriter, r *http.Request) {
	var typed struct {
		Code string `json:"code"`
	}
	if !readJSON(w, r, &typed) {
		return
	}
	s.openSession(w, r, func(ctx context.Context, browser string, session []byte) (string, error) {
		// The email shows the code in two groups.
		code := strings.Join(strings.Fields(typed.Code), "")
		return s.database.CheckCode(ctx, hash(browser), hash(browser+code), session)
	})
}

// nameAccount creates the account of a newcomer.
func (s *server) nameAccount(w http.ResponseWriter, r *http.Request) {
	var chosen person
	if !readJSON(w, r, &chosen) {
		return
	}
	if !validUsername.MatchString(chosen.Username) {
		http.Error(w, "this name cannot be used", http.StatusBadRequest)
		return
	}
	s.openSession(w, r, func(ctx context.Context, browser string, session []byte) (string, error) {
		return s.database.NameAccount(ctx, hash(browser), session, chosen.Username)
	})
}

// openSession gives a session to the browser when open returns a name.
func (s *server) openSession(w http.ResponseWriter, r *http.Request, open func(ctx context.Context, browser string, session []byte) (string, error)) {
	browser, err := r.Cookie(s.cookieName(signInCookie))
	if err != nil {
		http.Error(w, database.ErrWrongCode.Error(), http.StatusForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), queryTimeout)
	defer cancel()
	token := rand.Text()
	username, err := open(ctx, browser.Value, hash(token))
	switch {
	case errors.Is(err, database.ErrWrongCode):
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	case errors.Is(err, database.ErrNameTaken):
		http.Error(w, err.Error(), http.StatusConflict)
		return
	case err != nil:
		refuseForNow(w, "sign a person in", err)
		return
	}
	if username != "" {
		// The new cookie replaces this one, so signing out could no longer end its session.
		if old, err := r.Cookie(s.cookieName(sessionCookie)); err == nil {
			if err := s.database.DeleteSession(ctx, hash(old.Value)); err != nil {
				slog.Error("end a session that is replaced", "error", err)
			}
		}
		s.setCookie(w, signInCookie, "", -1)
		s.setCookie(w, sessionCookie, token, database.SessionLifetime)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, person{Username: username})
}

// me says who is signed in.
func (s *server) me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if user, ok := s.signedIn(w, r); ok {
		writeJSON(w, person{Username: user.Username})
	}
}

// signedIn finds the person who sends a request. When it returns false, it has already
// answered.
func (s *server) signedIn(w http.ResponseWriter, r *http.Request) (user store.User, ok bool) {
	cookie, err := r.Cookie(s.cookieName(sessionCookie))
	if err == nil {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), queryTimeout)
		defer cancel()
		user, err = s.database.FindSession(ctx, hash(cookie.Value))
	}
	if errors.Is(err, http.ErrNoCookie) || errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "nobody is signed in", http.StatusUnauthorized)
		return store.User{}, false
	}
	if err != nil {
		refuseForNow(w, "find a session", err)
		return store.User{}, false
	}
	return user, true
}

// signOut ends the session.
func (s *server) signOut(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(s.cookieName(sessionCookie)); err == nil {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), queryTimeout)
		defer cancel()
		if err := s.database.DeleteSession(ctx, hash(cookie.Value)); err != nil {
			refuseForNow(w, "end a session", err)
			return
		}
	}
	s.setCookie(w, sessionCookie, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

// The cookies of the web app. signInCookie ties a code to the browser that asked for it.
const (
	signInCookie  = "mikoshi-sign-in"
	sessionCookie = "mikoshi-session"
)

func (s *server) isSecure() bool { return s.settings.PublicURL.Scheme == "https" }

// cookieName adds the prefix that makes browsers refuse a cookie set by another site of
// the same domain, or without encryption.
func (s *server) cookieName(name string) string {
	if s.isSecure() {
		return "__Host-" + name
	}
	return name
}

// setCookie deletes the cookie when its lifetime is negative.
func (s *server) setCookie(w http.ResponseWriter, name, value string, lifetime time.Duration) {
	age := int(lifetime.Seconds())
	if lifetime < 0 {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is only off on a local server, which has no HTTPS.
		Name: s.cookieName(name), Value: value, Path: "/", MaxAge: age,
		Secure: s.isSecure(), HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

// network returns where a request comes from: an IPv4 address, or the block that a
// provider gives to one customer in IPv6.
func (s *server) network(r *http.Request) string {
	text := r.RemoteAddr
	if port, err := netip.ParseAddrPort(text); err == nil {
		text = port.Addr().String()
	}
	if s.settings.ClientIPHeader != "" {
		// A proxy adds its own value after the ones that the visitor wrote.
		values := strings.Split(strings.Join(r.Header.Values(s.settings.ClientIPHeader), ","), ",")
		text = strings.TrimSpace(values[len(values)-1])
	}
	address, err := netip.ParseAddr(text)
	if err != nil {
		// Everyone then shares one limit, which is safer than none.
		return "unknown"
	}
	address = address.Unmap().WithZone("")
	if address.Is4() {
		return address.String()
	}
	return netip.PrefixFrom(address, 64).Masked().String()
}

// newCode returns digits that nobody can guess.
func newCode() (string, error) {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(database.CodeDigits), nil)
	number, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", database.CodeDigits, number), nil
}

func hash(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

// readJSON reads the body of a request. When it returns false, it has already answered.
func readJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
		http.Error(w, "the body must be JSON", http.StatusUnsupportedMediaType)
		return false
	}
	if err := json.UnmarshalRead(http.MaxBytesReader(w, r.Body, maxBody), into); err != nil {
		http.Error(w, "the body cannot be read", http.StatusBadRequest)
		return false
	}
	return true
}

// refuseForNow hides the cause from the client, and keeps it in the logs.
func refuseForNow(w http.ResponseWriter, what string, err error) {
	slog.Error(what, "error", err)
	http.Error(w, "the server cannot do this for now", http.StatusServiceUnavailable)
}
