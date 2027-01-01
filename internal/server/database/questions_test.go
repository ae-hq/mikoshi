package database

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/databasetest"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// office is a team where alice has one machine and bob has two. Carol is in the
// team too, and mallory is not.
type office struct {
	t     *testing.T
	pool  *pgxpool.Pool
	store *Store
	team  uuid.UUID

	alice, bob, bobs, carol, mallory store.Machine
}

func newOffice(t *testing.T) *office {
	t.Helper()
	address := databasetest.New(t)
	if _, err := Migrate(t.Context(), address); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	o := &office{t: t, pool: pool, store: NewStore(pool)}
	o.team = o.newTeam()
	o.alice = o.join(o.team, "alice")
	o.bob = o.join(o.team, "bob")
	o.bobs = o.machine(o.bob.UserID, "bob's desk")
	o.carol = o.join(o.team, "carol")
	o.mallory = o.join(o.newTeam(), "mallory")
	return o
}

func (o *office) must(err error) {
	o.t.Helper()
	if err != nil {
		o.t.Fatal(err)
	}
}

func (o *office) newTeam() uuid.UUID {
	o.t.Helper()
	team, err := o.store.CreateTeam(o.t.Context(), "Payments")
	o.must(err)
	return team.ID
}

func (o *office) join(team uuid.UUID, username string) store.Machine {
	o.t.Helper()
	user, err := o.store.CreateUser(o.t.Context(), store.CreateUserParams{Username: username, Email: username + "@example.com"})
	o.must(err)
	o.must(o.store.AddTeamMember(o.t.Context(), store.AddTeamMemberParams{TeamID: team, UserID: user.ID, Role: "member"}))
	return o.machine(user.ID, username)
}

func (o *office) machine(person uuid.UUID, name string) store.Machine {
	o.t.Helper()
	machine, err := o.store.CreateMachine(o.t.Context(), store.CreateMachineParams{UserID: person, Name: name, TokenHash: hash(name)})
	o.must(err)
	return machine
}

func (o *office) leave(machine store.Machine) {
	o.t.Helper()
	_, err := o.pool.Exec(o.t.Context(), "delete from team_members where user_id = $1", machine.UserID)
	o.must(err)
}

func (o *office) question(teammate string) protocol.Message {
	return protocol.New(protocol.Question{Team: o.team, Thread: uuid.New(), Teammate: teammate, Parts: text("Why?")})
}

func text(content string) []protocol.Part { return []protocol.Part{{Text: content}} }

func update(question uuid.UUID, state protocol.State) protocol.Message {
	return protocol.New(protocol.Update{Question: question, State: state, Parts: text(string(state))})
}

func detail(question uuid.UUID) protocol.Message {
	return protocol.New(protocol.Detail{Question: question, Parts: text("Only for one bank.")})
}

func (o *office) accept(from store.Machine, message protocol.Message, recipient store.Machine) uuid.UUID {
	o.t.Helper()
	got, err := o.store.Accept(o.t.Context(), from, message)
	if err != nil || got != recipient.UserID {
		o.t.Fatalf("Accept(%+v) = %s, %v, want it for %s", message.Body, got, err, recipient.Name)
	}
	return message.ID
}

func (o *office) refuse(from store.Machine, message protocol.Message, code protocol.Code) string {
	o.t.Helper()
	_, err := o.store.Accept(o.t.Context(), from, message)
	refusal, ok := errors.AsType[protocol.Error](err)
	if !ok || refusal.Code != code || refusal.ReplyTo != message.ID {
		o.t.Errorf("Accept(%+v) from %s = %v, want %s", message.Body, from.Name, err, code)
	}
	return refusal.Message
}

// receive takes the messages that wait for a machine, and confirms them.
func (o *office) receive(to store.Machine) []protocol.Message {
	o.t.Helper()
	var received []protocol.Message
	for {
		message, err := o.store.Next(o.t.Context(), to, true)
		if errors.Is(err, ErrNoMessage) {
			return received
		}
		o.must(err)
		if len(received) > 100 {
			o.t.Fatal("the same message comes back")
		}
		received = append(received, message)
		o.must(o.store.Delivered(o.t.Context(), to, message.ID))
	}
}

func (o *office) wantReceived(to store.Machine, want ...uuid.UUID) {
	o.t.Helper()
	var got []uuid.UUID
	for _, message := range o.receive(to) {
		got = append(got, message.ID)
	}
	if !slices.Equal(got, want) {
		o.t.Errorf("%s received %v, want %v", to.Name, got, want)
	}
}

func TestAConversation(t *testing.T) {
	o := newOffice(t)
	question := o.question("BOB")
	id := o.accept(o.alice, question, o.bob)
	got := o.receive(o.bob)
	if len(got) != 1 || got[0].ID != id {
		t.Fatalf("bob received %+v, want the question", got)
	}
	asked, _ := question.Body.(protocol.Question)
	if body, ok := got[0].Body.(protocol.Question); !ok || body.Teammate != "alice" || body.Team != asked.Team || body.Thread != asked.Thread || !slices.Equal(body.Parts, asked.Parts) {
		t.Errorf("bob received %+v, want the question of alice", got[0].Body)
	}

	working := protocol.New(protocol.Update{Question: id, State: protocol.StateWorking})
	needs, gives, ends := update(id, protocol.StateInputRequired), detail(id), update(id, protocol.StateCompleted)
	o.accept(o.bob, working, o.alice)
	o.accept(o.bob, needs, o.alice)
	o.wantReceived(o.alice, working.ID, needs.ID)
	o.accept(o.alice, gives, o.bob)
	o.wantReceived(o.bob, gives.ID)
	o.accept(o.bob, ends, o.alice)
	last := o.receive(o.alice)
	if len(last) != 1 || last[0].ID != ends.ID {
		t.Fatalf("alice received %+v, want the answer", last)
	}
	if body, ok := last[0].Body.(protocol.Update); !ok || body.Question != id || body.State != protocol.StateCompleted || body.Parts[0].Text != "completed" {
		t.Errorf("alice received %+v, want the answer", last[0].Body)
	}

	// Either of them can ask the next question of the thread.
	back := protocol.New(protocol.Question{Team: o.team, Thread: asked.Thread, Teammate: "alice", Parts: text("And you?")})
	o.accept(o.bob, back, o.alice)
	o.wantReceived(o.alice, back.ID)
}

func TestAcceptRefusesAQuestion(t *testing.T) {
	o := newOffice(t)
	first := o.question("bob")
	o.accept(o.alice, first, o.bob)
	thread := func(thread, team uuid.UUID, teammate string) protocol.Message {
		return protocol.New(protocol.Question{Team: team, Thread: thread, Teammate: teammate, Parts: text("Why?")})
	}
	body, _ := first.Body.(protocol.Question)
	other := o.newTeam()
	for _, machine := range []store.Machine{o.alice, o.bob} {
		o.must(o.store.AddTeamMember(t.Context(), store.AddTeamMemberParams{TeamID: other, UserID: machine.UserID, Role: "member"}))
	}

	outside := o.refuse(o.mallory, o.question("bob"), protocol.CodeUnknownTeam)
	if unknown := o.refuse(o.alice, thread(uuid.New(), uuid.New(), "bob"), protocol.CodeUnknownTeam); unknown != outside {
		t.Errorf("messages = %q and %q, want the same for a team that does not exist", outside, unknown)
	}
	absent := o.refuse(o.alice, o.question("mallory"), protocol.CodeUnknownTeammate)
	if nobody := o.refuse(o.alice, o.question("nobody"), protocol.CodeUnknownTeammate); nobody != absent {
		t.Errorf("messages = %q and %q, want the same for someone of another team", absent, nobody)
	}
	o.refuse(o.alice, o.question("alice"), protocol.CodeUnknownTeammate)
	o.refuse(o.alice, thread(body.Thread, other, "bob"), protocol.CodeUnavailableThread)
	o.refuse(o.alice, thread(body.Thread, o.team, "carol"), protocol.CodeUnavailableThread)
	o.refuse(o.carol, thread(body.Thread, o.team, "bob"), protocol.CodeUnavailableThread)
	o.refuse(o.carol, protocol.Message{ID: first.ID, Body: o.question("bob").Body}, protocol.CodeInvalid)

	if _, err := o.pool.Exec(t.Context(), "update users set username = $1 where id = $2", strings.Repeat("a", 1000), o.alice.UserID); err != nil {
		t.Fatal(err)
	}
	huge := protocol.New(protocol.Question{Team: o.team, Thread: uuid.New(), Teammate: "bob", Parts: text(strings.Repeat("a", protocol.MaxSize-500))})
	o.refuse(o.alice, huge, protocol.CodeTooLarge)

	var questions, threads int
	o.must(o.pool.QueryRow(t.Context(), "select (select count(*) from questions), (select count(*) from threads)").Scan(&questions, &threads))
	if questions != 1 || threads != 1 {
		t.Errorf("%d questions and %d threads, want nothing left of what was refused", questions, threads)
	}
}

func TestAcceptRefusesAReply(t *testing.T) {
	o := newOffice(t)
	id := o.accept(o.alice, o.question("bob"), o.bob)
	hidden := o.refuse(o.carol, update(id, protocol.StateCompleted), protocol.CodeUnknownQuestion)
	if unknown := o.refuse(o.carol, update(uuid.New(), protocol.StateCompleted), protocol.CodeUnknownQuestion); unknown != hidden {
		t.Errorf("messages = %q and %q, want the same for a question that does not exist", hidden, unknown)
	}
	// Each side has its own changes.
	o.refuse(o.alice, update(id, protocol.StateCompleted), protocol.CodeRefusedState)
	o.refuse(o.alice, update(id, protocol.StateFailed), protocol.CodeRefusedState)
	o.refuse(o.bob, update(id, protocol.StateCanceled), protocol.CodeRefusedState)
	o.refuse(o.bob, detail(id), protocol.CodeRefusedState)
	// Nobody asked for a detail.
	o.refuse(o.alice, detail(id), protocol.CodeRefusedState)
	// An ID is used once, even by the same sender.
	taken := o.accept(o.bob, update(id, protocol.StateWorking), o.alice)
	o.refuse(o.bob, protocol.Message{ID: taken, Body: update(id, protocol.StateFailed).Body}, protocol.CodeInvalid)
	question := o.question("bob")
	o.accept(o.alice, question, o.bob)
	o.refuse(o.bob, protocol.Message{ID: question.ID, Body: update(id, protocol.StateWorking).Body}, protocol.CodeInvalid)
	o.accept(o.bob, update(id, protocol.StateInputRequired), o.alice)
	o.refuse(o.alice, protocol.Message{ID: id, Body: detail(id).Body}, protocol.CodeInvalid)
	o.accept(o.alice, detail(id), o.bob)

	o.accept(o.bob, update(id, protocol.StateCompleted), o.alice)
	for _, state := range []protocol.State{protocol.StateCompleted, protocol.StateFailed, protocol.StateWorking} {
		o.refuse(o.bob, update(id, state), protocol.CodeRefusedState)
	}
	o.refuse(o.alice, update(id, protocol.StateCanceled), protocol.CodeRefusedState)

	second := o.accept(o.alice, o.question("bob"), o.bob)
	o.leave(o.bob)
	o.refuse(o.bob, update(second, protocol.StateCompleted), protocol.CodeUnknownQuestion)
}

// The sender missed the confirmation, so it sends the same message again.
func TestAMessageThatComesAgainIsConfirmedAgain(t *testing.T) {
	o := newOffice(t)
	question := o.question("bob")
	needs, gives, ends := update(question.ID, protocol.StateInputRequired), detail(question.ID), update(question.ID, protocol.StateCompleted)
	steps := []struct {
		message  protocol.Message
		from, to store.Machine
	}{{question, o.alice, o.bob}, {needs, o.bob, o.alice}, {gives, o.alice, o.bob}, {ends, o.bob, o.alice}}
	for i, step := range steps {
		o.accept(step.from, step.message, step.to)
		for _, before := range steps[:i+1] {
			o.accept(before.from, before.message, before.to)
		}
	}
	o.leave(o.alice)
	o.accept(o.alice, question, o.bob)
	o.wantReceived(o.bob)
	var count int
	o.must(o.pool.QueryRow(t.Context(), "select count(*) from messages").Scan(&count))
	if count != len(steps) {
		t.Errorf("%d messages, want %d", count, len(steps))
	}
}

func TestManyMachinesAtTheSameTime(t *testing.T) {
	o := newOffice(t)
	question := o.question("bob")
	answers := make([]protocol.Message, 10)
	for i := range answers {
		answers[i] = update(question.ID, protocol.StateCompleted)
	}
	var lock sync.Mutex
	var group sync.WaitGroup
	accepted := 0
	for range answers {
		group.Go(func() {
			if _, err := o.store.Accept(t.Context(), o.alice, question); err != nil {
				t.Errorf("the same question: %v", err)
			}
		})
	}
	group.Wait()
	for i, answer := range answers {
		group.Go(func() {
			from := o.bob
			if i%2 == 1 {
				from = o.bobs
			}
			_, err := o.store.Accept(t.Context(), from, answer)
			lock.Lock()
			defer lock.Unlock()
			if err == nil {
				accepted++
			} else if refusal, ok := errors.AsType[protocol.Error](err); !ok || refusal.Code != protocol.CodeRefusedState {
				t.Errorf("answer: %v, want it accepted or refused", err)
			}
		})
	}
	group.Wait()
	if got := len(o.receive(o.alice)); accepted != 1 || got != 1 {
		t.Errorf("%d answers accepted and %d received, want 1", accepted, got)
	}
}

func TestOneMachineTakesTheQuestion(t *testing.T) {
	o := newOffice(t)
	first, second := o.accept(o.alice, o.question("bob"), o.bob), o.accept(o.alice, o.question("bob"), o.bob)
	if got, err := o.store.Next(t.Context(), o.bobs, false); !errors.Is(err, ErrNoMessage) {
		t.Errorf("a machine that takes no question received %+v, %v", got, err)
	}
	// Both machines received it, and only one confirmed it first.
	for _, machine := range []store.Machine{o.bob, o.bobs} {
		if got, err := o.store.Next(t.Context(), machine, true); err != nil || got.ID != first {
			t.Fatalf("%s received %+v, %v, want the first question", machine.Name, got, err)
		}
	}
	o.must(o.store.Delivered(t.Context(), o.bob, first))
	o.must(o.store.Delivered(t.Context(), o.bobs, first))
	o.refuse(o.bobs, update(first, protocol.StateCompleted), protocol.CodeRefusedState)
	needs := o.accept(o.bob, update(first, protocol.StateInputRequired), o.alice)
	o.wantReceived(o.alice, needs)
	gives := o.accept(o.alice, detail(first), o.bob)
	o.wantReceived(o.bobs, second)
	o.wantReceived(o.bob, gives)

	// The answers go to the machine that asked.
	elsewhere := o.machine(o.alice.UserID, "alice's desk")
	ends := o.accept(o.bob, update(first, protocol.StateCompleted), o.alice)
	o.wantReceived(elsewhere)
	o.must(o.store.Delivered(t.Context(), elsewhere, ends))
	o.wantReceived(o.alice, ends)
}

func TestWhatIsNotDelivered(t *testing.T) {
	o := newOffice(t)
	t.Run("a canceled question that no machine took", func(*testing.T) {
		id := o.accept(o.alice, o.question("bob"), o.bob)
		cancels := o.accept(o.alice, update(id, protocol.StateCanceled), o.bob)
		o.wantReceived(o.bob)
		// The confirmation was late: the machine has the question after all.
		o.must(o.store.Delivered(t.Context(), o.bob, id))
		o.wantReceived(o.bob, cancels)
	})
	t.Run("a message for someone else", func(*testing.T) {
		id := o.accept(o.alice, o.question("bob"), o.bob)
		o.wantReceived(o.carol)
		o.must(o.store.Delivered(t.Context(), o.carol, id))
		o.wantReceived(o.bob, id)
	})
	t.Run("a question to someone who left, until they come back", func(*testing.T) {
		id := o.accept(o.alice, o.question("carol"), o.carol)
		o.leave(o.carol)
		o.wantReceived(o.carol)
		o.must(o.store.AddTeamMember(t.Context(), store.AddTeamMemberParams{TeamID: o.team, UserID: o.carol.UserID, Role: "member"}))
		o.wantReceived(o.carol, id)
	})
}

func TestExpire(t *testing.T) {
	o := newOffice(t)
	ago := func(id uuid.UUID, age time.Duration) uuid.UUID {
		_, err := o.pool.Exec(t.Context(), "update questions set created_at = $2 where id = $1", id, time.Now().Add(-age))
		o.must(err)
		return id
	}
	const limit = 72 * time.Hour
	recent := ago(o.accept(o.alice, o.question("bob"), o.bob), limit-time.Minute)
	pending := ago(o.accept(o.alice, o.question("carol"), o.carol), limit+time.Minute)
	taken := ago(o.accept(o.alice, o.question("bob"), o.bob), limit+time.Minute)
	needs := o.accept(o.bob, update(taken, protocol.StateInputRequired), o.alice)
	ended := ago(o.accept(o.alice, o.question("bob"), o.bob), limit+time.Minute)
	ends := o.accept(o.bob, update(ended, protocol.StateCompleted), o.alice)

	var group sync.WaitGroup
	var lock sync.Mutex
	var askers []uuid.UUID
	for range 4 { // Several servers can look at the same time.
		group.Go(func() {
			got, err := o.store.Expire(t.Context(), time.Now().Add(-limit))
			if err != nil {
				t.Error(err)
			}
			lock.Lock()
			defer lock.Unlock()
			askers = append(askers, got...)
		})
	}
	group.Wait()
	if !slices.Equal(askers, []uuid.UUID{o.alice.UserID, o.alice.UserID}) {
		t.Errorf("Expire() = %v, want alice twice", askers)
	}

	got := o.receive(o.alice)
	if len(got) != 4 || got[0].ID != needs || got[1].ID != ends {
		t.Fatalf("alice received %+v, want 2 updates of bob then 2 failures", got)
	}
	var failed []uuid.UUID
	for _, message := range got[2:] {
		body, ok := message.Body.(protocol.Update)
		if !ok || body.State != protocol.StateFailed || len(body.Parts) != 1 {
			t.Errorf("alice received %+v, want a failure with its reason", message.Body)
		}
		failed = append(failed, body.Question)
	}
	if !slices.Contains(failed, pending) || !slices.Contains(failed, taken) {
		t.Errorf("failed = %v, want %s and %s", failed, pending, taken)
	}
	o.refuse(o.bob, update(taken, protocol.StateCompleted), protocol.CodeRefusedState)
	o.wantReceived(o.carol)
	o.wantReceived(o.bob, recent)
}

func TestExpireManyQuestions(t *testing.T) {
	o := newOffice(t)
	first := o.accept(o.alice, o.question("bob"), o.bob)
	if _, err := o.pool.Exec(t.Context(), `insert into questions (id, thread_id, asker_id, answerer_id, asker_machine_id)
		select uuidv7(), thread_id, asker_id, answerer_id, asker_machine_id from questions, generate_series(1, 249) where id = $1`, first); err != nil {
		t.Fatal(err)
	}
	var counts []int
	for {
		askers, err := o.store.Expire(t.Context(), time.Now().Add(time.Minute))
		o.must(err)
		if len(askers) == 0 {
			break
		}
		counts = append(counts, len(askers))
	}
	if !slices.Equal(counts, []int{100, 100, 50}) {
		t.Errorf("Expire() ended %v questions, want 250 in small groups", counts)
	}
}

// Everything that can end a question happens at once, while its machines receive and
// confirm it. Only one end can win, and it must never change.
func TestEveryEndOfAQuestionAtOnce(t *testing.T) {
	o := newOffice(t)
	const rounds = 40
	for range rounds {
		id := o.accept(o.alice, o.question("bob"), o.bob)
		var lock sync.Mutex
		ends := 0
		end := func() {
			lock.Lock()
			defer lock.Unlock()
			ends++
		}
		change := func(from store.Machine, state protocol.State) {
			_, err := o.store.Accept(t.Context(), from, update(id, state))
			if err == nil && state.Final() {
				end()
			}
			if refusal, ok := errors.AsType[protocol.Error](err); err != nil && (!ok || refusal.Code != protocol.CodeRefusedState) {
				t.Errorf("%s: %v, want it accepted or refused", state, err)
			}
		}
		expire := func() {
			askers, err := o.store.Expire(t.Context(), time.Now().Add(time.Minute))
			if err != nil {
				t.Errorf("Expire() = %v", err)
			}
			for range askers {
				end()
			}
		}
		take := func(machine store.Machine) {
			if _, err := o.store.Next(t.Context(), machine, true); err != nil && !errors.Is(err, ErrNoMessage) {
				t.Errorf("Next() = %v", err)
			}
			if err := o.store.Delivered(t.Context(), machine, id); err != nil {
				t.Errorf("Delivered() = %v", err)
			}
		}
		start := make(chan struct{})
		var group sync.WaitGroup
		for _, action := range []func(){
			func() { change(o.bob, protocol.StateWorking) },
			func() { change(o.bob, protocol.StateCompleted) },
			func() { change(o.bobs, protocol.StateCompleted) },
			func() { change(o.alice, protocol.StateCanceled) },
			func() { take(o.bob) }, func() { take(o.bobs) },
			expire, expire,
		} {
			group.Go(func() { <-start; action() })
		}
		close(start)
		group.Wait()

		state := func() (state string) {
			o.must(o.pool.QueryRow(t.Context(), "select state from questions where id = $1", id).Scan(&state))
			return state
		}
		ended := state()
		if ends != 1 || !protocol.State(ended).Final() {
			t.Fatalf("%d ends accepted, and the question is %s, want one end", ends, ended)
		}
		change(o.bob, protocol.StateCompleted)
		change(o.bobs, protocol.StateFailed)
		change(o.alice, protocol.StateCanceled)
		expire()
		if got := state(); ends != 1 || got != ended {
			t.Fatalf("the question went from %s to %s", ended, got)
		}
		finals := 0
		for _, message := range o.receive(o.alice) {
			if body, ok := message.Body.(protocol.Update); ok && body.State.Final() {
				finals++
			}
		}
		if want := map[bool]int{true: 0, false: 1}[ended == string(protocol.StateCanceled)]; finals != want {
			t.Fatalf("alice received %d ends of a question that is %s, want %d", finals, ended, want)
		}
		o.receive(o.bob)
		o.receive(o.bobs)
	}
}

func TestStrangeTextsComeOutAsTheyWentIn(t *testing.T) {
	o := newOffice(t)
	id := o.accept(o.alice, o.question("bob"), o.bob)
	o.wantReceived(o.bob, id)
	// full fills a detail up to the last byte that the protocol allows.
	full := func(unit string) []protocol.Part {
		empty, err := protocol.Encode(protocol.New(protocol.Detail{Question: id, Parts: text("a")}))
		o.must(err)
		one, err := protocol.Encode(protocol.New(protocol.Detail{Question: id, Parts: text("a" + unit)}))
		o.must(err)
		room := protocol.MaxSize - len(empty)
		size := len(one) - len(empty)
		return text("a" + strings.Repeat(unit, room/size) + strings.Repeat("b", room%size))
	}
	for name, parts := range map[string][]protocol.Part{
		"escapes":              text(`\u0000 \\u0000 \ud800 "quoted" \n </script> & ' $1 {} []`),
		"control characters":   text("\x01\x02\b\f\n\r\t\x1b[31m\x7f"),
		"odd characters":       text("\u2028\u2029\uFFFD\uFFFF\u202E\U0010FFFF e\u0301 \u00e9 😀"),
		"spaces around":        text("  a\n\n"),
		"many parts":           slices.Repeat(text("a"), 20_000),
		"maximum size":         full("a"),
		"maximum of quotes":    full(`"`),
		"maximum of controls":  full("\x01"),
		"maximum of emoticons": full("😀"),
	} {
		o.accept(o.bob, update(id, protocol.StateInputRequired), o.alice)
		sent, err := protocol.Encode(protocol.New(protocol.Detail{Question: id, Parts: parts}))
		o.must(err)
		message, err := protocol.Decode(sent)
		o.must(err)
		o.accept(o.alice, message, o.bob)
		got := o.receive(o.bob)
		if len(got) != 1 || !reflect.DeepEqual(got[0], message) {
			t.Errorf("%s: %d messages that differ from the one that was sent", name, len(got))
			continue
		}
		if data, err := protocol.Encode(got[0]); err != nil || !slices.Equal(data, sent) {
			t.Errorf("%s: the message changed on the way: %v", name, err)
		}
	}
}

// The date and not the ID, which each sender chooses, gives the order.
func TestMessagesStoredInARowStayInOrder(t *testing.T) {
	o := newOffice(t)
	var want []uuid.UUID
	for range 40 {
		question := protocol.Message{ID: uuid.New(), Body: o.question("bob").Body}
		want = append(want, o.accept(o.alice, question, o.bob))
	}
	o.wantReceived(o.bob, want...)
}
