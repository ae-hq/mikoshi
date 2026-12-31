package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/coder/websocket"

	"github.com/madaagain/mikoshi/internal/protocol"
)

// remote plays the server on every connection of a program.
type remote struct {
	*network
	mu       sync.Mutex
	socket   *websocket.Conn
	received []protocol.Message
	// confirms says how to answer each message of the program: nil stays silent.
	confirms func(message protocol.Message) protocol.Body
}

func newRemote(t *testing.T, confirms func(protocol.Message) protocol.Body) *remote {
	t.Helper()
	r := &remote{network: newNetwork(), confirms: confirms}
	r.serveSocket(t, func(socket *websocket.Conn) {
		socket.SetReadLimit(protocol.MaxSize)
		r.mu.Lock()
		r.socket = socket
		r.mu.Unlock()
		r.send(t, protocol.New(protocol.Hello{Build: "test"}))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go func() {
			for ctx.Err() == nil {
				_ = socket.Ping(ctx)
				select {
				case <-time.After(30 * time.Second):
				case <-ctx.Done():
				}
			}
		}()
		for {
			_, data, err := socket.Read(t.Context())
			if err != nil {
				return
			}
			message, err := protocol.Decode(data)
			if err != nil {
				t.Errorf("the program sent %.200s: %v", data, err)
				return
			}
			r.mu.Lock()
			if message.Body.Type() != protocol.TypeHello {
				r.received = append(r.received, message)
			}
			r.mu.Unlock()
			if _, ok := message.Body.(protocol.Update); ok {
				if confirmation := r.confirms(message); confirmation != nil {
					// The network of the tests has no buffer: writing here would stop the reading.
					go r.send(t, protocol.New(confirmation))
				}
			}
		}
	})
	return r
}

func confirm(message protocol.Message) protocol.Body { return protocol.Ack{ReplyTo: message.ID} }

func (r *remote) send(t *testing.T, message protocol.Message) {
	t.Helper()
	data, err := protocol.Encode(message)
	if err != nil {
		t.Error(err)
	}
	r.mu.Lock()
	socket := r.socket
	r.mu.Unlock()
	_ = socket.Write(t.Context(), websocket.MessageText, data)
}

func (r *remote) cut() {
	r.mu.Lock()
	defer r.mu.Unlock()
	_ = r.socket.CloseNow()
}

// got describes what the program sent since the last call.
func (r *remote) got() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var got []string
	for _, message := range r.received {
		switch body := message.Body.(type) {
		case protocol.Update:
			text := string(body.State)
			for _, part := range body.Parts {
				text += " " + part.Text
			}
			got = append(got, text)
		default:
			got = append(got, string(body.Type()))
		}
	}
	r.received = nil
	// The confirmation of a question and the start of its answer leave in any order.
	slices.SortStableFunc(got, func(a, b string) int {
		switch {
		case a == b:
			return 0
		case a == "ack":
			return -1
		case b == "ack":
			return 1
		}
		return 0
	})
	return got
}

func (r *remote) run(t *testing.T, program *Program) (stop func()) {
	t.Helper()
	program.ServerURL, program.Token, program.dialer = "http://mikoshi.test", token, r.dial
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- program.Run(ctx) }()
	return func() {
		t.Helper()
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

func aQuestion() protocol.Message {
	return protocol.New(protocol.Question{Team: uuid.New(), Thread: uuid.New(), Teammate: "alice", Parts: []protocol.Part{{Text: "Why?"}}})
}

func want(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("the program sent %.300q, want %q", got, want)
	}
}

// ownFolder creates the folder of the program that run starts.
func ownFolder(t *testing.T, pending string) string {
	t.Helper()
	folder := (&Program{ServerURL: "http://mikoshi.test", Token: token, Folder: pending}).questions()
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	return folder
}

func wantFiles(t *testing.T, folder string, count int) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(folder, "questions", "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != count {
		t.Errorf("%d files are left, want %d", len(files), count)
	}
}

// says answers every question after a delay, and counts them.
func says(text string, delay time.Duration, count *atomic.Int64) func(context.Context, uuid.UUID, protocol.Question) (protocol.State, string) {
	return func(ctx context.Context, _ uuid.UUID, _ protocol.Question) (protocol.State, string) {
		count.Add(1)
		select {
		case <-time.After(delay):
		case <-ctx.Done():
		}
		return protocol.StateCompleted, text
	}
}

func TestAQuestionIsAnsweredOnce(t *testing.T) {
	pending := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		r := newRemote(t, confirm)
		var count atomic.Int64
		stop := r.run(t, &Program{Answer: says("The bank.", time.Minute, &count), Folder: pending})
		defer stop()
		time.Sleep(time.Second)
		question := aQuestion()
		r.send(t, question)
		time.Sleep(time.Second)
		want(t, r.got(), "ack", "working")
		wantFiles(t, pending, 1)
		r.send(t, question) // The server did not see the confirmation.
		time.Sleep(time.Second)
		want(t, r.got(), "ack")
		time.Sleep(time.Hour)
		want(t, r.got(), "completed The bank.")
		wantFiles(t, pending, 0)
		if count.Load() != 1 {
			t.Errorf("%d answers, want 1", count.Load())
		}
	})
}

func TestAnAnswerSurvivesALostConnection(t *testing.T) {
	pending := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		var silent atomic.Bool
		r := newRemote(t, func(message protocol.Message) protocol.Body {
			if silent.Load() {
				return nil
			}
			return confirm(message)
		})
		var count atomic.Int64
		stop := r.run(t, &Program{Answer: says("The bank.", time.Minute, &count), Folder: pending})
		defer stop()
		time.Sleep(time.Second)
		r.send(t, aQuestion())
		time.Sleep(time.Second)
		r.cut() // While the copy answers.
		silent.Store(true)
		time.Sleep(2 * time.Minute)
		want(t, r.got(), "ack", "working", "completed The bank.")
		r.cut() // Before the confirmation.
		silent.Store(false)
		time.Sleep(2 * time.Minute)
		want(t, r.got(), "completed The bank.")
		wantFiles(t, pending, 0)
		if count.Load() != 1 {
			t.Errorf("%d answers, want 1", count.Load())
		}
	})
}

func TestAProgramThatStartsAgainContinues(t *testing.T) {
	for name, test := range map[string]struct {
		stopsAfter time.Duration
		copies     int64
	}{"during the answer": {time.Second, 2}, "before the confirmation": {2 * time.Minute, 1}} {
		t.Run(name, func(t *testing.T) {
			pending := t.TempDir()
			synctest.Test(t, func(t *testing.T) {
				var restarted atomic.Bool
				r := newRemote(t, func(message protocol.Message) protocol.Body {
					if message.Body.(protocol.Update).State.Final() && !restarted.Load() {
						return nil
					}
					return confirm(message)
				})
				var count atomic.Int64
				stop := r.run(t, &Program{Answer: says("The bank.", time.Minute, &count), Folder: pending})
				time.Sleep(time.Second)
				r.send(t, aQuestion())
				time.Sleep(test.stopsAfter)
				stop()
				wantFiles(t, pending, 1)
				r.got()
				restarted.Store(true)
				stop = r.run(t, &Program{Answer: says("The bank.", time.Minute, &count), Folder: pending})
				defer stop()
				time.Sleep(2 * time.Minute)
				if got := r.got(); !slices.Equal(got[len(got)-1:], []string{"completed The bank."}) {
					t.Errorf("the program sent %q", got)
				}
				wantFiles(t, pending, 0)
				if count.Load() != test.copies {
					t.Errorf("%d answers, want %d", count.Load(), test.copies)
				}
			})
		})
	}
}

func TestNoCopyStartsForAQuestionThatHasEnded(t *testing.T) {
	pending := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		r := newRemote(t, func(message protocol.Message) protocol.Body {
			return protocol.Error{ReplyTo: message.ID, Code: protocol.CodeRefusedState, Message: "it is canceled"}
		})
		var count atomic.Int64
		stop := r.run(t, &Program{Answer: says("The bank.", 0, &count), Folder: pending})
		defer stop()
		time.Sleep(time.Second)
		r.send(t, aQuestion())
		time.Sleep(time.Minute)
		want(t, r.got(), "ack", "working")
		wantFiles(t, pending, 0)
		if count.Load() != 0 {
			t.Error("a copy started")
		}
	})
}

func TestACanceledQuestionStops(t *testing.T) {
	pending := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		r := newRemote(t, confirm)
		var ended atomic.Bool
		stop := r.run(t, &Program{Folder: pending, Answer: func(ctx context.Context, _ uuid.UUID, _ protocol.Question) (protocol.State, string) {
			<-ctx.Done()
			ended.Store(true)
			return protocol.StateFailed, "stopped"
		}})
		defer stop()
		time.Sleep(time.Second)
		question := aQuestion()
		r.send(t, question)
		time.Sleep(time.Second)
		r.send(t, protocol.New(protocol.Update{Question: question.ID, State: protocol.StateCanceled}))
		time.Sleep(time.Minute)
		want(t, r.got(), "ack", "ack", "working")
		wantFiles(t, pending, 0)
		if !ended.Load() {
			t.Error("the copy still runs")
		}
	})
}

func TestTheProgramWaitsForItsCopiesBeforeItStops(t *testing.T) {
	pending := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		r := newRemote(t, confirm)
		var ended atomic.Bool
		stop := r.run(t, &Program{Folder: pending, Answer: func(ctx context.Context, _ uuid.UUID, _ protocol.Question) (protocol.State, string) {
			<-ctx.Done()
			time.Sleep(time.Second)
			ended.Store(true)
			return protocol.StateFailed, "stopped"
		}})
		time.Sleep(time.Second)
		r.send(t, aQuestion())
		time.Sleep(time.Second)
		stop()
		if !ended.Load() {
			t.Error("the program stopped before its copy")
		}
		want(t, r.got(), "ack", "working")
		wantFiles(t, pending, 1)
	})
}

func TestAnAnswerThatCannotBeSentIsAFailure(t *testing.T) {
	for name, text := range map[string]string{"too long": strings.Repeat("a", protocol.MaxSize), "empty": " ", "null character": "a\x00"} {
		t.Run(name, func(t *testing.T) {
			pending := t.TempDir()
			synctest.Test(t, func(t *testing.T) {
				r := newRemote(t, confirm)
				var count atomic.Int64
				stop := r.run(t, &Program{Answer: says(text, 0, &count), Folder: pending})
				defer stop()
				time.Sleep(time.Second)
				r.send(t, aQuestion())
				time.Sleep(time.Second)
				want(t, r.got(), "ack", "working", "failed The answer cannot be sent: it is empty, too long, or not a text.")
			})
		})
	}
}

func TestALargeAnswerIsSent(t *testing.T) {
	pending, text := t.TempDir(), strings.Repeat("a", protocol.MaxSize-1024)
	synctest.Test(t, func(t *testing.T) {
		r := newRemote(t, confirm)
		var count atomic.Int64
		stop := r.run(t, &Program{Answer: says(text, 0, &count), Folder: pending})
		defer stop()
		time.Sleep(time.Second)
		r.send(t, aQuestion())
		time.Sleep(time.Second)
		if got := r.got(); len(got) != 3 || got[2] != "completed "+text {
			t.Errorf("the program sent %.200q", got)
		}
	})
}

func TestTheFilesOfTheLastRunAreNotTrusted(t *testing.T) {
	pending := t.TempDir()
	question := aQuestion()
	encoded, err := protocol.Encode(question)
	if err != nil {
		t.Fatal(err)
	}
	other := uuid.New().String()
	for name, content := range map[string]string{
		uuid.New().String() + ".json": "{",
		uuid.New().String() + ".json": `{"question":{}}`,
		other + ".json":               `{"question":` + string(encoded) + `}`,
		"notes.txt":                   "keep",
	} {
		if err := os.WriteFile(filepath.Join(ownFolder(t, pending), name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	synctest.Test(t, func(t *testing.T) {
		r := newRemote(t, confirm)
		var count atomic.Int64
		stop := r.run(t, &Program{Answer: says("The bank.", 0, &count), Folder: pending})
		defer stop()
		time.Sleep(time.Minute)
		lost := "failed The program of this person restarted and lost the question. Ask it again."
		want(t, r.got(), lost, lost, lost)
		wantFiles(t, pending, 1)
	})
}

func TestAQuestionWithoutADiskIsStillAnswered(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		r := newRemote(t, confirm)
		var count atomic.Int64
		stop := r.run(t, &Program{Answer: says("The bank.", 0, &count), Folder: file})
		defer stop()
		time.Sleep(time.Second)
		r.send(t, aQuestion())
		time.Sleep(time.Second)
		want(t, r.got(), "ack", "working", "completed The bank.")
	})
}

// ask sends a question from a program, and plays the server that confirms it.
func (r *remote) ask(t *testing.T, program *Program) *Asked {
	t.Helper()
	type result struct {
		asked *Asked
		err   error
	}
	done := make(chan result, 1)
	folder := t.TempDir()
	go func() {
		asked, err := program.Ask(t.Context(), folder, aQuestion().Body.(protocol.Question))
		done <- result{asked, err}
	}()
	for {
		time.Sleep(100 * time.Millisecond)
		r.mu.Lock()
		received := r.received
		r.received = nil
		r.mu.Unlock()
		for _, message := range received {
			if _, ok := message.Body.(protocol.Question); ok {
				r.send(t, protocol.New(protocol.Ack{ReplyTo: message.ID}))
				got := <-done
				if got.err != nil {
					t.Fatal(got.err)
				}
				return got.asked
			}
		}
	}
}

func writeQuestion(t *testing.T, folder, name string, question protocol.Message) {
	t.Helper()
	encoded, err := protocol.Encode(question)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, name), []byte(`{"question":`+string(encoded)+`}`), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAnAnswerDoesNotGoToAnotherServer(t *testing.T) {
	pending := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		var back atomic.Bool
		first := newRemote(t, func(message protocol.Message) protocol.Body {
			if message.Body.(protocol.Update).State.Final() && !back.Load() {
				return nil // The connection is lost before the confirmation.
			}
			return confirm(message)
		})
		second := newRemote(t, func(message protocol.Message) protocol.Body {
			return protocol.Error{ReplyTo: message.ID, Code: protocol.CodeUnknownQuestion, Message: "you take part in no question with this ID"}
		})
		var count atomic.Int64
		run := func(r *remote, server, token string) {
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan error, 1)
			program := &Program{ServerURL: server, Token: token, Answer: says("The bank.", 0, &count), Folder: pending, dialer: r.dial}
			go func() { done <- program.Run(ctx) }()
			time.Sleep(time.Second)
			if r == first && !back.Load() {
				r.send(t, aQuestion())
			}
			time.Sleep(time.Minute)
			cancel()
			if err := <-done; err != nil {
				t.Error(err)
			}
		}
		run(first, "http://first.test", "first")
		want(t, first.got(), "ack", "working", "completed The bank.")
		run(second, "http://second.test", "second")
		if got := second.got(); len(got) != 0 {
			t.Errorf("another server received %q", got)
		}
		back.Store(true)
		run(first, "http://first.test", "first")
		want(t, first.got(), "completed The bank.")
	})
}

func TestARequestForADetailDoesNotHideTheEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRemote(t, confirm)
		program := &Program{Folder: t.TempDir()}
		stop := r.run(t, program)
		defer stop()
		time.Sleep(time.Second)
		asked := r.ask(t, program)
		// Nobody reads the first one before the second one arrives.
		r.send(t, protocol.New(protocol.Update{Question: asked.ID, State: protocol.StateInputRequired, Parts: []protocol.Part{{Text: "Which bank?"}}}))
		time.Sleep(time.Second)
		r.send(t, protocol.New(protocol.Update{Question: asked.ID, State: protocol.StateFailed, Parts: []protocol.Part{{Text: "Nobody answered in time."}}}))
		time.Sleep(time.Second)
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()
		for {
			update, err := asked.Answer(ctx)
			if err != nil {
				t.Fatalf("the end of the question never came: %v", err)
			}
			if update.State.Final() {
				return
			}
		}
	})
}

// The cancellation arrives while the answer is being written on the disk.
func TestACancellationDuringTheSaveLeavesNoFile(t *testing.T) {
	folder, text := t.TempDir(), strings.Repeat("a", protocol.MaxSize-1024)
	const attempts = 100
	left := 0
	for attempt := range attempts {
		answered := make(chan struct{})
		program := &Program{Folder: folder, Answer: func(context.Context, uuid.UUID, protocol.Question) (protocol.State, string) {
			close(answered)
			return protocol.StateCompleted, text
		}}
		question := aQuestion()
		program.begin(t.Context(), question.ID, pending{question: question})
		for waiting := false; !waiting; { // Confirm that it is working.
			program.outbox.mu.Lock()
			waiting = len(program.outbox.waiting) == 1
			if waiting {
				program.outbox.waiting[0].settled <- nil
			}
			program.outbox.mu.Unlock()
		}
		<-answered
		time.Sleep(time.Duration(attempt%30) * 50 * time.Microsecond)
		program.cancel(question.ID)
		program.answers.work.Wait()
		if _, err := os.Stat(filepath.Join(program.questions(), fileOf(question.ID))); err == nil {
			left++
		}
	}
	if left > 0 {
		t.Errorf("the answer to a canceled question stayed on the disk %d times out of %d", left, attempts)
	}
}

// A crash leaves the file that save was writing. The question ends before the restart, so
// the server refuses it or does not send it again.
func TestAnUnfinishedFileDoesNotStay(t *testing.T) {
	for name, test := range map[string]struct {
		saved bool
		sent  []string
	}{"during the first save": {false, nil}, "during the save of the answer": {true, []string{"working"}}} {
		t.Run(name, func(t *testing.T) {
			folder, question := t.TempDir(), aQuestion()
			if test.saved {
				writeQuestion(t, ownFolder(t, folder), question.ID.String()+".json", question)
			}
			if err := os.WriteFile(filepath.Join(ownFolder(t, folder), question.ID.String()+".json.new"), []byte(`{"question":{"body":{"parts":[{"text":"Wh`), 0o600); err != nil {
				t.Fatal(err)
			}
			synctest.Test(t, func(t *testing.T) {
				r := newRemote(t, func(message protocol.Message) protocol.Body {
					return protocol.Error{ReplyTo: message.ID, Code: protocol.CodeRefusedState, Message: "it is canceled"}
				})
				var count atomic.Int64
				for range 2 {
					stop := r.run(t, &Program{Answer: says("The bank.", 0, &count), Folder: folder})
					time.Sleep(time.Minute)
					stop()
				}
				want(t, r.got(), test.sent...)
				wantFiles(t, folder, 0)
			})
		})
	}
}

// The server recognizes an answer that comes again by its ID.
func TestAnAnswerAtTheLimitIsTheSameAfterARestart(t *testing.T) {
	folder := t.TempDir()
	odd := "<&>\u2028\u2029\"\\\t\u200b\U0001F600\uFFFD"
	empty, err := protocol.Encode(protocol.New(protocol.Update{Question: uuid.New(), State: protocol.StateCompleted, Parts: []protocol.Part{{Text: odd}}}))
	if err != nil {
		t.Fatal(err)
	}
	text := odd + strings.Repeat("a", protocol.MaxSize-len(empty))
	synctest.Test(t, func(t *testing.T) {
		var restarted atomic.Bool
		var mu sync.Mutex
		var answers []protocol.Message
		r := newRemote(t, func(message protocol.Message) protocol.Body {
			if message.Body.(protocol.Update).State.Final() {
				mu.Lock()
				answers = append(answers, message)
				mu.Unlock()
				if !restarted.Load() {
					return nil
				}
			}
			return confirm(message)
		})
		var count atomic.Int64
		stop := r.run(t, &Program{Answer: says(text, 0, &count), Folder: folder})
		time.Sleep(time.Second)
		r.send(t, aQuestion())
		time.Sleep(time.Second)
		stop()
		restarted.Store(true)
		stop = r.run(t, &Program{Answer: says("another", 0, &count), Folder: folder})
		defer stop()
		time.Sleep(time.Minute)
		mu.Lock()
		defer mu.Unlock()
		if len(answers) != 2 || fmt.Sprint(answers[0]) != fmt.Sprint(answers[1]) || answers[1].Body.(protocol.Update).Parts[0].Text != text {
			t.Errorf("%d answers, want the same one twice", len(answers))
		}
		if count.Load() != 1 {
			t.Errorf("%d copies, want 1", count.Load())
		}
		wantFiles(t, folder, 0)
	})
}

func TestAFloodOfMessagesLeavesNothing(t *testing.T) {
	folder := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		const questions = 1000
		r := newRemote(t, confirm)
		var count, running atomic.Int64
		stop := r.run(t, &Program{Folder: folder, Answer: func(ctx context.Context, _ uuid.UUID, _ protocol.Question) (protocol.State, string) {
			count.Add(1)
			running.Add(1)
			defer running.Add(-1)
			<-ctx.Done()
			return protocol.StateFailed, "stopped"
		}})
		time.Sleep(time.Second)
		var sent []protocol.Message
		for range questions {
			question := aQuestion()
			sent = append(sent, question)
			unknown := uuid.New()
			for _, message := range []protocol.Message{
				question, question,
				protocol.New(protocol.Detail{Question: question.ID, Parts: []protocol.Part{{Text: "a"}}}),
				protocol.New(protocol.Update{Question: unknown, State: protocol.StateCanceled}),
				protocol.New(protocol.Update{Question: unknown, State: protocol.StateCompleted, Parts: []protocol.Part{{Text: "a"}}}),
				protocol.New(protocol.Ack{ReplyTo: unknown}),
			} {
				r.send(t, message)
			}
		}
		time.Sleep(time.Minute)
		if count.Load() != maxPending {
			t.Errorf("%d answers started, want %d", count.Load(), maxPending)
		}
		wantFiles(t, folder, maxPending)
		for _, question := range sent {
			cancellation := protocol.New(protocol.Update{Question: question.ID, State: protocol.StateCanceled})
			r.send(t, cancellation)
			r.send(t, cancellation)
		}
		time.Sleep(time.Minute)
		if running.Load() != 0 {
			t.Errorf("%d answers still run", running.Load())
		}
		wantFiles(t, folder, 0)
		start := time.Now()
		stop()
		if took := time.Since(start); took > closeTimeout {
			t.Errorf("the program took %v to stop", took)
		}
	})
}

func TestTheFolderOfTheQuestions(t *testing.T) {
	folder := func(server, token string) string {
		return (&Program{ServerURL: server, Token: token, Folder: "questions"}).questions()
	}
	first := folder("https://mikoshi.test", "a")
	if got := folder("https://mikoshi.test/", "a"); got != first {
		t.Errorf("the same server has two folders: %s and %s", first, got)
	}
	for _, other := range []string{folder("https://mikoshi.test", "b"), folder("https://other.test", "a")} {
		if other == first {
			t.Error("two servers or two tokens share a folder")
		}
	}
}

// The refusals that wait for the server have an older ID, and take no place of the
// questions that were accepted.
func TestAcceptedQuestionsStayAcceptedAfterARestart(t *testing.T) {
	pending := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		var silent atomic.Bool
		silent.Store(true)
		r := newRemote(t, func(message protocol.Message) protocol.Body {
			if silent.Load() {
				return nil
			}
			return confirm(message)
		})
		late := aQuestion()
		time.Sleep(time.Second)
		var count atomic.Int64
		program := func() *Program { return &Program{Answer: says("The bank.", time.Second, &count), Folder: pending} }
		stop := r.run(t, program())
		time.Sleep(time.Second)
		for range maxPending {
			r.send(t, aQuestion())
		}
		r.send(t, late)
		time.Sleep(time.Second)
		stop()
		wantFiles(t, pending, maxPending+1)
		r.got()
		silent.Store(false)
		stop = r.run(t, program())
		time.Sleep(time.Hour)
		stop()
		all := strings.Join(r.got(), "\n")
		if completed, rejected := strings.Count(all, "completed The bank."), strings.Count(all, "rejected"); completed != maxPending || rejected != 1 {
			t.Errorf("%d answers and %d refusals, want %d and 1", completed, rejected, maxPending)
		}
	})
}
