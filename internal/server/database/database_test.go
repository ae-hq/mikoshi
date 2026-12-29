package database

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/madaagain/mikoshi/internal/config"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// newDatabase creates an empty database for one test, next to the development
// one, and returns its address.
func newDatabase(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("needs Postgres")
	}
	cfg, err := config.Load(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgx.Connect(t.Context(), cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("start Postgres with \"make db\", or skip these tests with \"go test -short\": %v", err)
	}
	name := pgx.Identifier{"test_" + uuid.New().String()}
	if _, err := admin.Exec(t.Context(), "create database "+name.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// The context of the test is already canceled here.
		ctx := context.WithoutCancel(t.Context())
		if _, err := admin.Exec(ctx, "drop database "+name.Sanitize()+" with (force)"); err != nil {
			t.Error(err)
		}
		if err := admin.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	address, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	address.Path = "/" + name[0]
	return address.String()
}

func connect(t *testing.T, address string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(context.WithoutCancel(t.Context())); err != nil {
			t.Error(err)
		}
	})
	return conn
}

func tables(t *testing.T, conn *pgx.Conn) []string {
	t.Helper()
	rows, err := conn.Query(t.Context(), `select tablename::text from pg_tables
		where schemaname = 'public' and tablename <> 'goose_db_version' order by 1`)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func TestMigrationsApplyAndRollBack(t *testing.T) {
	address := newDatabase(t)
	first, err := Migrate(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) == 0 {
		t.Fatal("no migration was applied to an empty database")
	}
	conn := connect(t, address)
	want := []string{"machines", "messages", "team_members", "teams", "threads", "users"}
	if got := tables(t, conn); !reflect.DeepEqual(got, want) {
		t.Errorf("tables = %v, want %v", got, want)
	}
	if again, err := Migrate(t.Context(), address); err != nil || len(again) != 0 {
		t.Errorf("second Migrate() = %v, %v, want nothing to apply", again, err)
	}

	provider, err := newProvider(address)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
	if err := provider.Close(); err != nil {
		t.Fatal(err)
	}
	if got := tables(t, conn); len(got) != 0 {
		t.Errorf("tables after the rollback = %v, want none", got)
	}
	if again, err := Migrate(t.Context(), address); err != nil || !reflect.DeepEqual(again, first) {
		t.Errorf("Migrate() after the rollback = %v, %v, want %v", again, err, first)
	}
}

func TestTwoServersCanMigrateAtTheSameTime(t *testing.T) {
	address := newDatabase(t)
	type result struct {
		applied []string
		err     error
	}
	results := make(chan result)
	for range 2 {
		go func() {
			applied, err := Migrate(t.Context(), address)
			results <- result{applied, err}
		}()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil {
		t.Fatalf("errors = %v and %v", a.err, b.err)
	}
	if (len(a.applied) == 0) == (len(b.applied) == 0) {
		t.Errorf("applied %v and %v, want one of them to do all the work", a.applied, b.applied)
	}
}

// fixture is a team of two, with one machine and one answered question.
type fixture struct {
	conn       *pgx.Conn
	store      *store.Queries
	team       store.Team
	alice, bob store.User
	machine    store.Machine
	thread     store.Thread
	question   uuid.UUID
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	address := newDatabase(t)
	if _, err := Migrate(t.Context(), address); err != nil {
		t.Fatal(err)
	}
	conn := connect(t, address)
	f := fixture{conn: conn, store: store.New(conn), question: uuid.NewV7()}
	ctx := t.Context()

	var err error
	check := func() {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	f.alice, err = f.store.CreateUser(ctx, "alice")
	check()
	f.bob, err = f.store.CreateUser(ctx, "bob")
	check()
	f.team, err = f.store.CreateTeam(ctx, "Payments")
	check()
	err = f.store.AddTeamMember(ctx, store.AddTeamMemberParams{TeamID: f.team.ID, UserID: f.alice.ID, Role: "owner"})
	check()
	err = f.store.AddTeamMember(ctx, store.AddTeamMemberParams{TeamID: f.team.ID, UserID: f.bob.ID, Role: "member"})
	check()
	f.machine, err = f.store.CreateMachine(ctx, store.CreateMachineParams{
		TeamID: f.team.ID, UserID: f.bob.ID, Name: "laptop", TokenHash: hash("bob"),
	})
	check()
	f.thread, err = f.store.CreateThread(ctx, store.CreateThreadParams{
		ID: uuid.NewV7(), TeamID: f.team.ID, AskerID: f.alice.ID, AnswererID: f.bob.ID,
	})
	check()
	_, err = f.store.CreateMessage(ctx, store.CreateMessageParams{
		ID: f.question, ThreadID: f.thread.ID, SenderID: f.alice.ID, Body: "Why does it stop after 7 retries?",
	})
	check()
	_, err = f.store.CreateMessage(ctx, store.CreateMessageParams{
		ID: uuid.NewV7(), ThreadID: f.thread.ID, SenderID: f.bob.ID, ReplyTo: &f.question, Body: "The bank blocks the card.",
	})
	check()
	return f
}

func hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func TestConstraintsProtectTheData(t *testing.T) {
	const (
		notNull    = "23502"
		foreignKey = "23503"
		unique     = "23505"
		check      = "23514"
	)
	f := newFixture(t)
	other, err := f.store.CreateThread(t.Context(), store.CreateThreadParams{
		ID: uuid.NewV7(), TeamID: f.team.ID, AskerID: f.bob.ID, AnswererID: f.alice.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	stranger, err := f.store.CreateUser(t.Context(), "mallory")
	if err != nil {
		t.Fatal(err)
	}
	open := uuid.NewV7()
	if _, err := f.store.CreateMessage(t.Context(), store.CreateMessageParams{
		ID: open, ThreadID: f.thread.ID, SenderID: f.alice.ID, Body: "Is it the same for refunds?",
	}); err != nil {
		t.Fatal(err)
	}
	const (
		addMember  = "insert into team_members (team_id, user_id, role) values ($1, $2, $3)"
		addMachine = "insert into machines (team_id, user_id, name, token_hash) values ($1, $2, $3, $4)"
		addThread  = "insert into threads (id, team_id, asker_id, answerer_id) values ($1, $2, $3, $4)"
		addMessage = "insert into messages (id, thread_id, sender_id, reply_to, body) values ($1, $2, $3, $4, $5)"
	)
	id := uuid.NewV7()

	tests := map[string]struct {
		code string
		sql  string
		args []any
	}{
		"user without a name":            {check, "insert into users (username) values (' ')", nil},
		"same name in other letters":     {unique, "insert into users (username) values ('Alice')", nil},
		"team without a name":            {check, "insert into teams (name) values ('')", nil},
		"team with a long name":          {check, "insert into teams (name) values ($1)", []any{strings.Repeat("a", 81)}},
		"member of no team":              {foreignKey, addMember, []any{id, f.bob.ID, "member"}},
		"member who does not exist":      {foreignKey, addMember, []any{f.team.ID, id, "member"}},
		"same member twice":              {unique, addMember, []any{f.team.ID, f.bob.ID, "member"}},
		"unknown role":                   {check, addMember, []any{f.team.ID, stranger.ID, "admin"}},
		"machine without an owner":       {notNull, addMachine, []any{f.team.ID, nil, "laptop", hash("new")}},
		"machine of a stranger":          {foreignKey, addMachine, []any{f.team.ID, stranger.ID, "laptop", hash("new")}},
		"machine without a name":         {check, addMachine, []any{f.team.ID, f.bob.ID, "", hash("new")}},
		"machine without a token":        {notNull, addMachine, []any{f.team.ID, f.bob.ID, "laptop", nil}},
		"token that is not hashed":       {check, addMachine, []any{f.team.ID, f.bob.ID, "laptop", []byte("token")}},
		"two machines with one token":    {unique, addMachine, []any{f.team.ID, f.alice.ID, "laptop", hash("bob")}},
		"thread without a team":          {notNull, addThread, []any{id, nil, f.alice.ID, f.bob.ID}},
		"thread that asks nobody":        {notNull, addThread, []any{id, f.team.ID, f.alice.ID, nil}},
		"thread asked by nobody":         {notNull, addThread, []any{id, f.team.ID, nil, f.bob.ID}},
		"message without a thread":       {notNull, addMessage, []any{id, nil, f.alice.ID, nil, "a"}},
		"message in an unknown thread":   {foreignKey, addMessage, []any{id, id, f.alice.ID, nil, "a"}},
		"message without a sender":       {notNull, addMessage, []any{id, f.thread.ID, nil, nil, "a"}},
		"empty message":                  {check, addMessage, []any{id, f.thread.ID, f.alice.ID, nil, " "}},
		"second answer to a question":    {unique, addMessage, []any{id, f.thread.ID, f.bob.ID, f.question, "a"}},
		"answer in another thread":       {foreignKey, addMessage, []any{id, other.ID, f.bob.ID, open, "a"}},
		"answer to an unknown question":  {foreignKey, addMessage, []any{id, f.thread.ID, f.bob.ID, uuid.NewV7(), "a"}},
		"message that answers itself":    {check, addMessage, []any{id, f.thread.ID, f.bob.ID, id, "a"}},
		"team deleted with its threads":  {foreignKey, "delete from teams where id = $1", []any{f.team.ID}},
		"thread deleted with a question": {foreignKey, "delete from threads where id = $1", []any{f.thread.ID}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := f.conn.Exec(t.Context(), test.sql, test.args...)
			var refused *pgconn.PgError
			if !errors.As(err, &refused) || refused.Code != test.code {
				t.Errorf("error = %v, want code %s", err, test.code)
			}
		})
	}
}

func TestFindActiveMachine(t *testing.T) {
	f := newFixture(t)
	got, err := f.store.FindActiveMachine(t.Context(), hash("bob"))
	if err != nil || got.ID != f.machine.ID || got.UserID != f.bob.ID || got.TeamID != f.team.ID {
		t.Errorf("FindActiveMachine() = %+v, %v, want the machine of bob", got, err)
	}
	if _, err := f.store.FindActiveMachine(t.Context(), hash("unknown")); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("unknown token: error = %v, want no rows", err)
	}
	if _, err := f.conn.Exec(t.Context(), "update machines set revoked_at = now()"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.FindActiveMachine(t.Context(), hash("bob")); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("revoked machine: error = %v, want no rows", err)
	}
}

func TestAMessageThatArrivesTwiceIsStoredOnce(t *testing.T) {
	f := newFixture(t)
	stored, err := f.store.CreateMessage(t.Context(), store.CreateMessageParams{
		ID: f.question, ThreadID: f.thread.ID, SenderID: f.alice.ID, Body: "Something else",
	})
	if err != nil || stored != 0 {
		t.Errorf("CreateMessage() = %d, %v, want nothing stored", stored, err)
	}
	messages, err := f.store.ListMessages(t.Context(), f.thread.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].ID != f.question || messages[0].Body == "Something else" {
		t.Fatalf("messages = %+v, want the first question and its answer", messages)
	}
	if messages[0].ReplyTo != nil || messages[1].ReplyTo == nil || *messages[1].ReplyTo != f.question {
		t.Errorf("replyTo = %v and %v, want nothing and the question", messages[0].ReplyTo, messages[1].ReplyTo)
	}
}

func TestAMemberWhoLeavesLosesMachinesButNotMessages(t *testing.T) {
	f := newFixture(t)
	if _, err := f.conn.Exec(t.Context(), "delete from team_members where user_id = $1", f.bob.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.FindActiveMachine(t.Context(), hash("bob")); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("error = %v, want the machine to be gone", err)
	}
	if messages, err := f.store.ListMessages(t.Context(), f.thread.ID); err != nil || len(messages) != 2 {
		t.Errorf("ListMessages() = %d messages, %v, want 2", len(messages), err)
	}
}
