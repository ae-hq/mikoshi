package database

import (
	"context"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/databasetest"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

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
	address := databasetest.New(t)
	first, err := Migrate(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) == 0 {
		t.Fatal("no migration was applied to an empty database")
	}
	conn := connect(t, address)
	want := []string{"machines", "messages", "questions", "sessions", "sign_ins", "team_members", "teams", "threads", "users"}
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
	address := databasetest.New(t)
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
	// asking belongs to alice, and machine to bob.
	asking, machine store.Machine
	thread          store.Thread
	question        uuid.UUID
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	address := databasetest.New(t)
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
	f.alice, err = f.store.CreateUser(ctx, store.CreateUserParams{Username: "alice", Email: "alice@example.com"})
	check()
	f.bob, err = f.store.CreateUser(ctx, store.CreateUserParams{Username: "bob", Email: "bob@example.com"})
	check()
	f.team, err = f.store.CreateTeam(ctx, "Payments")
	check()
	err = f.store.AddTeamMember(ctx, store.AddTeamMemberParams{TeamID: f.team.ID, UserID: f.alice.ID, Role: "owner"})
	check()
	err = f.store.AddTeamMember(ctx, store.AddTeamMemberParams{TeamID: f.team.ID, UserID: f.bob.ID, Role: "member"})
	check()
	f.asking, err = f.store.CreateMachine(ctx, store.CreateMachineParams{
		UserID: f.alice.ID, Name: "laptop", TokenHash: hash("alice"),
	})
	check()
	f.machine, err = f.store.CreateMachine(ctx, store.CreateMachineParams{
		UserID: f.bob.ID, Name: "laptop", TokenHash: hash("bob"),
	})
	check()
	thread := uuid.NewV7()
	err = f.store.CreateThread(ctx, store.CreateThreadParams{
		ID: thread, TeamID: f.team.ID, AskerID: f.alice.ID, AnswererID: f.bob.ID,
	})
	check()
	f.thread, err = f.store.FindThread(ctx, thread)
	check()
	f.ask(t, f.question, "Why does it stop after 7 retries?")
	_, err = f.store.CreateMessage(ctx, store.CreateMessageParams{
		ID: uuid.NewV7(), QuestionID: f.question, SenderID: &f.bob.ID, RecipientID: f.alice.ID, State: "completed", Parts: parts("The bank blocks the card."),
	})
	check()
	if !f.change(t, f.question, protocol.StateCompleted) {
		t.Fatal("the question cannot be answered")
	}
	return f
}

func (f fixture) newQuestion(id uuid.UUID) store.CreateQuestionParams {
	return store.CreateQuestionParams{
		ID: id, ThreadID: f.thread.ID, AskerID: f.alice.ID, AnswererID: f.bob.ID, AskerMachineID: f.asking.ID,
	}
}

// ask stores a question of alice.
func (f fixture) ask(t *testing.T, id uuid.UUID, text string) {
	t.Helper()
	if stored, err := f.store.CreateQuestion(t.Context(), f.newQuestion(id)); err != nil || stored != 1 {
		t.Fatalf("CreateQuestion() = %d, %v, want 1", stored, err)
	}
	if stored, err := f.store.CreateMessage(t.Context(), store.CreateMessageParams{
		ID: id, QuestionID: id, SenderID: &f.alice.ID, RecipientID: f.bob.ID, State: "submitted", Parts: parts(text),
	}); err != nil || stored != 1 {
		t.Fatalf("CreateMessage() = %d, %v, want 1", stored, err)
	}
}

// change applies the rules of the protocol, and says whether the state changed.
func (f fixture) change(t *testing.T, id uuid.UUID, state protocol.State) bool {
	t.Helper()
	from := []string{}
	for _, previous := range state.From() {
		from = append(from, string(previous))
	}
	changed, err := f.store.ChangeQuestionState(t.Context(), store.ChangeQuestionStateParams{
		ID: id, State: string(state), FromStates: from,
	})
	if err != nil {
		t.Fatal(err)
	}
	return changed == 1
}

func (f fixture) state(t *testing.T, id uuid.UUID) protocol.State {
	t.Helper()
	questions, err := f.store.ListQuestions(t.Context(), f.thread.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, question := range questions {
		if question.ID == id {
			return protocol.State(question.State)
		}
	}
	t.Fatalf("question %s is not in its thread", id)
	return ""
}

func parts(text string) []byte {
	data, err := json.Marshal([]protocol.Part{{Text: text}})
	if err != nil {
		panic(err)
	}
	return data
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
	stranger, err := f.store.CreateUser(t.Context(), store.CreateUserParams{Username: "mallory", Email: "mallory@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	const (
		addMember   = "insert into team_members (team_id, user_id, role) values ($1, $2, $3)"
		addMachine  = "insert into machines (user_id, name, token_hash) values ($1, $2, $3)"
		addThread   = "insert into threads (id, team_id, asker_id, answerer_id) values ($1, $2, $3, $4)"
		addMessage  = "insert into messages (id, question_id, sender_id, state, parts, recipient_id) select $1, $2, $3, $4, $5, id from users where username = 'alice'"
		addQuestion = "insert into questions (id, thread_id, asker_id, answerer_id, asker_machine_id) values ($1, $2, $3, $4, $5)"
	)
	id := uuid.NewV7()

	tests := map[string]struct {
		code string
		sql  string
		args []any
	}{
		"user without a name":            {check, "insert into users (username, email) values (' ', 'eve@example.com')", nil},
		"same name in other letters":     {unique, "insert into users (username, email) values ('Alice', 'eve@example.com')", nil},
		"team without a name":            {check, "insert into teams (name) values ('')", nil},
		"team with a long name":          {check, "insert into teams (name) values ($1)", []any{strings.Repeat("a", 81)}},
		"member of no team":              {foreignKey, addMember, []any{id, f.bob.ID, "member"}},
		"member who does not exist":      {foreignKey, addMember, []any{f.team.ID, id, "member"}},
		"same member twice":              {unique, addMember, []any{f.team.ID, f.bob.ID, "member"}},
		"unknown role":                   {check, addMember, []any{f.team.ID, stranger.ID, "admin"}},
		"machine without an owner":       {notNull, addMachine, []any{nil, "laptop", hash("new")}},
		"machine of nobody":              {foreignKey, addMachine, []any{id, "laptop", hash("new")}},
		"machine without a name":         {check, addMachine, []any{f.bob.ID, "", hash("new")}},
		"machine without a token":        {notNull, addMachine, []any{f.bob.ID, "laptop", nil}},
		"token that is not hashed":       {check, addMachine, []any{f.bob.ID, "laptop", []byte("token")}},
		"two machines with one token":    {unique, addMachine, []any{f.alice.ID, "laptop", hash("bob")}},
		"thread without a team":          {notNull, addThread, []any{id, nil, f.alice.ID, f.bob.ID}},
		"thread that asks nobody":        {notNull, addThread, []any{id, f.team.ID, f.alice.ID, nil}},
		"thread asked by nobody":         {notNull, addThread, []any{id, f.team.ID, nil, f.bob.ID}},
		"question without a thread":      {notNull, addQuestion, []any{id, nil, f.alice.ID, f.bob.ID, f.asking.ID}},
		"question in an unknown thread":  {foreignKey, addQuestion, []any{id, id, f.alice.ID, f.bob.ID, f.asking.ID}},
		"question to oneself":            {check, addQuestion, []any{id, f.thread.ID, f.bob.ID, f.bob.ID, f.machine.ID}},
		"question without a machine":     {notNull, addQuestion, []any{id, f.thread.ID, f.alice.ID, f.bob.ID, nil}},
		"message for nobody":             {notNull, "update messages set recipient_id = null", nil},
		"unknown state of a question":    {check, "update questions set state = 'dancing'", nil},
		"question without a state":       {notNull, "update questions set state = null", nil},
		"message without a question":     {notNull, addMessage, []any{id, nil, f.alice.ID, "submitted", "[1]"}},
		"message on an unknown question": {foreignKey, addMessage, []any{id, id, f.alice.ID, "submitted", "[1]"}},
		"message without a sender":       {check, addMessage, []any{id, f.question, nil, "submitted", "[1]"}},
		"answer of the server":           {check, addMessage, []any{id, f.question, nil, "completed", "[1]"}},
		"answer without a content":       {check, addMessage, []any{id, f.question, f.bob.ID, "completed", "[]"}},
		"message without a state":        {notNull, addMessage, []any{id, f.question, f.alice.ID, nil, "[1]"}},
		"unknown state of a message":     {check, addMessage, []any{id, f.question, f.alice.ID, "dancing", "[1]"}},
		"message without parts":          {notNull, addMessage, []any{id, f.question, f.alice.ID, "submitted", nil}},
		"empty message":                  {check, addMessage, []any{id, f.question, f.alice.ID, "submitted", "[]"}},
		"message that is not a list":     {check, addMessage, []any{id, f.question, f.alice.ID, "submitted", `{"text":"a"}`}},
		"second answer to a question":    {unique, addMessage, []any{id, f.question, f.bob.ID, "completed", "[1]"}},
		"failure after an answer":        {unique, addMessage, []any{id, f.question, f.bob.ID, "failed", "[1]"}},
		"question deleted with messages": {foreignKey, "delete from questions where id = $1", []any{f.question}},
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
	if err != nil || got.ID != f.machine.ID || got.UserID != f.bob.ID {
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
	stored, err := f.store.CreateQuestion(t.Context(), f.newQuestion(f.question))
	if err != nil || stored != 0 {
		t.Errorf("CreateQuestion() = %d, %v, want nothing stored", stored, err)
	}
	stored, err = f.store.CreateMessage(t.Context(), store.CreateMessageParams{
		ID: f.question, QuestionID: f.question, SenderID: &f.alice.ID, RecipientID: f.bob.ID, State: "submitted", Parts: parts("Something else"),
	})
	if err != nil || stored != 0 {
		t.Errorf("CreateMessage() = %d, %v, want nothing stored", stored, err)
	}
	if got := f.state(t, f.question); got != protocol.StateCompleted {
		t.Errorf("state = %s, want it unchanged", got)
	}
	messages, err := f.store.ListMessages(t.Context(), f.thread.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].ID != f.question || messages[1].State != "completed" {
		t.Fatalf("messages = %+v, want the first question and its answer", messages)
	}
	var content []protocol.Part
	if err := json.Unmarshal(messages[0].Parts, &content); err != nil {
		t.Fatal(err)
	}
	if want := []protocol.Part{{Text: "Why does it stop after 7 retries?"}}; !reflect.DeepEqual(content, want) {
		t.Errorf("parts = %+v, want %+v", content, want)
	}
}

func TestTheStateOfAQuestionFollowsTheProtocol(t *testing.T) {
	f := newFixture(t)
	for _, from := range protocol.States() {
		for _, to := range protocol.States() {
			id := uuid.NewV7()
			f.ask(t, id, "Is it the same for refunds?")
			if _, err := f.conn.Exec(t.Context(), "update questions set state = $1 where id = $2", from.State, id); err != nil {
				t.Fatal(err)
			}
			want, allowed := from.State, slices.Contains(to.From, from.State)
			if allowed {
				want = to.State
			}
			if changed := f.change(t, id, to.State); changed != allowed {
				t.Errorf("from %s to %s: changed = %t, want %t", from.State, to.State, changed, allowed)
			}
			if got := f.state(t, id); got != want {
				t.Errorf("from %s to %s: state = %s, want %s", from.State, to.State, got, want)
			}
		}
	}
}

func TestAnAgentCanAskForADetail(t *testing.T) {
	f := newFixture(t)
	id := uuid.NewV7()
	f.ask(t, id, "Is it the same for refunds?")
	if got := f.state(t, id); got != protocol.StateSubmitted {
		t.Fatalf("state = %s, want a new question to be submitted", got)
	}
	steps := []struct {
		sender uuid.UUID
		state  protocol.State
		text   string
	}{
		{f.bob.ID, protocol.StateInputRequired, "Which bank?"},
		{f.alice.ID, protocol.StateSubmitted, "The French one."},
		{f.bob.ID, protocol.StateCompleted, "Yes."},
	}
	for _, step := range steps {
		if _, err := f.store.CreateMessage(t.Context(), store.CreateMessageParams{
			ID: uuid.NewV7(), QuestionID: id, SenderID: &step.sender, RecipientID: f.alice.ID, State: string(step.state), Parts: parts(step.text),
		}); err != nil {
			t.Fatal(err)
		}
		if !f.change(t, id, step.state) {
			t.Fatalf("the question cannot become %s", step.state)
		}
	}
	if messages, err := f.store.ListMessages(t.Context(), f.thread.ID); err != nil || len(messages) != 6 {
		t.Errorf("ListMessages() = %d messages, %v, want the 2 of the first question and 4 more", len(messages), err)
	}
}

func TestSomeMessagesNeedNoPartsOrNoSender(t *testing.T) {
	f := newFixture(t)
	empty, err := json.Marshal([]protocol.Part(nil))
	if err != nil {
		t.Fatal(err)
	}
	for name, message := range map[string]store.CreateMessageParams{
		"working":                   {SenderID: &f.bob.ID, State: "working", Parts: empty},
		"canceled without a reason": {SenderID: &f.alice.ID, State: "canceled", Parts: empty},
		"expired on the server":     {State: "failed", Parts: parts("Nobody answered in time.")},
	} {
		message.ID, message.QuestionID, message.RecipientID = uuid.NewV7(), uuid.NewV7(), f.alice.ID
		f.ask(t, message.QuestionID, "Is it the same for refunds?")
		if stored, err := f.store.CreateMessage(t.Context(), message); err != nil || stored != 1 {
			t.Errorf("%s: CreateMessage() = %d, %v, want 1", name, stored, err)
		}
		if !f.change(t, message.QuestionID, protocol.State(message.State)) {
			t.Errorf("%s: the state did not change", name)
		}
	}
}

func TestIsTeamMember(t *testing.T) {
	f := newFixture(t)
	other, err := f.store.CreateTeam(t.Context(), "Search")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.AddTeamMember(t.Context(), store.AddTeamMemberParams{TeamID: other.ID, UserID: f.alice.ID, Role: "owner"}); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name       string
		team, user uuid.UUID
		want       bool
	}{
		{"alice in her first team", f.team.ID, f.alice.ID, true},
		{"alice in her second team", other.ID, f.alice.ID, true},
		{"bob in his team", f.team.ID, f.bob.ID, true},
		{"bob in the other team", other.ID, f.bob.ID, false},
		{"a team that does not exist", uuid.New(), f.alice.ID, false},
	} {
		got, err := f.store.IsTeamMember(t.Context(), store.IsTeamMemberParams{TeamID: test.team, UserID: test.user})
		if err != nil || got != test.want {
			t.Errorf("%s: IsTeamMember() = %t, %v, want %t", test.name, got, err, test.want)
		}
	}
}

func TestAMemberWhoLeavesKeepsMachinesAndMessages(t *testing.T) {
	f := newFixture(t)
	if _, err := f.conn.Exec(t.Context(), "delete from team_members where user_id = $1", f.bob.ID); err != nil {
		t.Fatal(err)
	}
	// The machine can still serve the other teams of bob.
	if machine, err := f.store.FindActiveMachine(t.Context(), hash("bob")); err != nil || machine.ID != f.machine.ID {
		t.Errorf("FindActiveMachine() = %+v, %v, want the machine of bob", machine, err)
	}
	if messages, err := f.store.ListMessages(t.Context(), f.thread.ID); err != nil || len(messages) != 2 {
		t.Errorf("ListMessages() = %d messages, %v, want 2", len(messages), err)
	}
}
