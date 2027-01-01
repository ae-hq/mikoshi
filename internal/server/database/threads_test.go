package database

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/madaagain/mikoshi/internal/protocol"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

func (o *office) read(reader store.Machine, thread uuid.UUID, before *uuid.UUID) protocol.Thread {
	o.t.Helper()
	got, err := o.store.Thread(o.t.Context(), reader.UserID, o.team, thread, before)
	o.must(err)
	return got
}

// linesOf returns the texts of the messages, with who sent them.
func linesOf(thread protocol.Thread) []string {
	var lines []string
	for _, message := range thread.Messages {
		lines = append(lines, fmt.Sprintf("%s %s %s", message.From, message.State, message.Parts[0].Text))
	}
	return lines
}

func TestBothPeopleReadTheirThread(t *testing.T) {
	o := newOffice(t)
	asked := o.question("bob")
	thread := asked.Body.(protocol.Question).Thread
	o.accept(o.alice, asked, o.bob)
	o.receive(o.bob)
	o.accept(o.bob, update(asked.ID, protocol.StateWorking), o.alice)
	if got := o.read(o.alice, thread, nil); got.State != protocol.StateWorking || len(got.Messages) != 1 {
		t.Errorf("the thread is %+v, want one message and the state of its question", got)
	}
	o.accept(o.bob, update(asked.ID, protocol.StateCompleted), o.alice)
	want := []string{"alice submitted Why?", "bob completed completed"}
	for reader, teammate := range map[*store.Machine]string{&o.alice: "bob", &o.bob: "alice", &o.bobs: "alice"} {
		got := o.read(*reader, thread, nil)
		if got.ID != thread || got.Teammate != teammate || got.State != protocol.StateCompleted || got.More || !slices.Equal(linesOf(got), want) {
			t.Errorf("%s reads %+v", reader.Name, got)
		}
		if got.Messages[1].Question != asked.ID || got.Messages[1].ID == asked.ID || time.Since(got.Messages[1].At) > time.Minute {
			t.Errorf("%s reads the answer %+v", reader.Name, got.Messages[1])
		}
	}
}

func TestNobodyElseReadsAThread(t *testing.T) {
	o := newOffice(t)
	asked := o.question("bob")
	thread := asked.Body.(protocol.Question).Thread
	o.accept(o.alice, asked, o.bob)
	other := o.newTeam()
	for _, machine := range []store.Machine{o.alice, o.bob} {
		o.must(o.store.AddTeamMember(t.Context(), store.AddTeamMemberParams{TeamID: other, UserID: machine.UserID, Role: "member"}))
	}
	refused := func(name string, reader store.Machine, team, thread uuid.UUID) {
		t.Helper()
		if got, err := o.store.Thread(t.Context(), reader.UserID, team, thread, nil); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: %+v, %v, want no thread", name, got, err)
		}
	}
	refused("someone else in the team", o.carol, o.team, thread)
	refused("someone outside the team", o.mallory, o.team, thread)
	refused("through another team of the two people", o.alice, other, thread)
	refused("an unknown thread", o.alice, o.team, uuid.New())
	o.leave(o.alice)
	refused("someone who left", o.alice, o.team, thread)
	o.read(o.bob, thread, nil)
}

func TestALongThreadIsReadInPages(t *testing.T) {
	o := newOffice(t)
	thread := uuid.New()
	var want []string
	for i := range threadPage + 3 {
		from, to, name := o.alice, o.bob, "bob"
		if i%2 == 1 {
			from, to, name = o.bob, o.alice, "alice"
		}
		o.accept(from, protocol.New(protocol.Question{Team: o.team, Thread: thread, Teammate: name, Parts: text(fmt.Sprint(i))}), to)
		want = append(want, fmt.Sprintf("%s submitted %d", from.Name, i))
	}
	last := o.read(o.alice, thread, nil)
	if !last.More || !slices.Equal(linesOf(last), want[3:]) {
		t.Errorf("the last page is %v, more: %t", linesOf(last), last.More)
	}
	first := o.read(o.alice, thread, &last.Messages[0].ID)
	if first.More || !slices.Equal(linesOf(first), want[:3]) {
		t.Errorf("the page before is %v, more: %t", linesOf(first), first.More)
	}
	if got := o.read(o.alice, thread, &first.Messages[0].ID); got.More || got.Messages == nil || len(got.Messages) != 0 {
		t.Errorf("before the first message: %+v, want an empty list", got)
	}
	// Otherwise, the page would say when a message of two other people was sent.
	foreign := o.accept(o.carol, o.question("bob"), o.bob)
	for name, before := range map[string]uuid.UUID{"unknown": uuid.New(), "in another thread": foreign} {
		if got, err := o.store.Thread(t.Context(), o.alice.UserID, o.team, thread, &before); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("before a message that is %s: %+v, %v, want nothing", name, got, err)
		}
	}
}

func TestAThreadSaysThatTheServerEndedAQuestion(t *testing.T) {
	o := newOffice(t)
	asked := o.question("bob")
	o.accept(o.alice, asked, o.bob)
	_, err := o.store.Expire(t.Context(), time.Now().Add(time.Minute))
	o.must(err)
	got := o.read(o.bob, asked.Body.(protocol.Question).Thread, nil)
	if want := []string{"alice submitted Why?", " failed Nobody answered in time."}; !slices.Equal(linesOf(got), want) {
		t.Errorf("the thread is %q, want %q", linesOf(got), want)
	}
}

func TestPagesOfMessagesWithTheSameDateLoseNothing(t *testing.T) {
	o := newOffice(t)
	thread := uuid.New()
	var want []string
	for i := range 2*threadPage + 3 {
		message := protocol.Message{ID: uuid.New(), Body: protocol.Question{Team: o.team, Thread: thread, Teammate: "bob", Parts: text(fmt.Sprint(i))}}
		want = append(want, o.accept(o.alice, message, o.bob).String())
	}
	_, err := o.pool.Exec(t.Context(), "update messages set created_at = now()")
	o.must(err)
	slices.Sort(want)
	var got []string
	var before *uuid.UUID
	for more, pages := true, 0; more; pages++ {
		if pages > 3 {
			t.Fatal("the pages do not end")
		}
		page := o.read(o.alice, thread, before)
		var ids []string
		for _, message := range page.Messages {
			ids = append(ids, message.ID.String())
		}
		got = append(ids, got...)
		before, more = &page.Messages[0].ID, page.More
	}
	if !slices.Equal(got, want) {
		t.Errorf("the pages hold %d messages: %v, want %d: %v", len(got), got, len(want), want)
	}
}

func TestAClosedThreadTakesNoNewQuestion(t *testing.T) {
	o := newOffice(t)
	asked := o.question("bob")
	body := asked.Body.(protocol.Question)
	o.accept(o.alice, asked, o.bob)
	for name, reader := range map[string]store.Machine{"carol": o.carol, "mallory": o.mallory} {
		if _, err := o.store.Close(t.Context(), reader.UserID, o.team, body.Thread); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s closes the thread: %v", name, err)
		}
	}
	if got := o.read(o.alice, body.Thread, nil); got.Closed {
		t.Error("the thread is closed")
	}
	for _, reader := range []store.Machine{o.bob, o.alice} {
		got, err := o.store.Close(t.Context(), reader.UserID, o.team, body.Thread)
		if err != nil || !got.Closed || len(got.Messages) != 1 {
			t.Errorf("Close() = %+v, %v", got, err)
		}
	}
	for _, from := range []store.Machine{o.alice, o.bob} {
		teammate := map[string]string{"alice": "bob", "bob": "alice"}[from.Name]
		o.refuse(from, protocol.New(protocol.Question{Team: o.team, Thread: body.Thread, Teammate: teammate, Parts: text("Why?")}), protocol.CodeClosedThread)
	}
	// The question that was already there continues, even when it is sent again.
	o.accept(o.alice, asked, o.bob)
	o.receive(o.bob)
	o.accept(o.bob, update(asked.ID, protocol.StateCompleted), o.alice)
	o.leave(o.alice)
	if _, err := o.store.Close(t.Context(), o.alice.UserID, o.team, body.Thread); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("someone who left closes the thread: %v", err)
	}
}
