package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"uuid"

	"github.com/madaagain/mikoshi/internal/protocol"
)

// maxPending is how many questions wait at once. Each one keeps a file and memory.
const maxPending = 100

// answers follows the questions that this machine has to answer.
type answers struct {
	// work ends once no copy of a session runs anymore.
	work sync.WaitGroup
	mu   sync.Mutex
	// running holds how to stop each question.
	running map[uuid.UUID]context.CancelFunc
}

// pending is a question that the server believes this machine is answering.
type pending struct {
	// question has no body when its file could not be read.
	question protocol.Message
	// answer is the last update, once it exists. Its body is nil before.
	answer protocol.Message
	// accepted is for a question of a previous run, which already had its place.
	accepted bool
}

// take handles a message that the server passes on. It returns once the message cannot
// be lost anymore, so that the server can forget it.
func (p *Program) take(ctx context.Context, message protocol.Message) {
	switch body := message.Body.(type) {
	case protocol.Question:
		p.begin(ctx, message.ID, pending{question: message})
	case protocol.Update:
		if body.State == protocol.StateCanceled {
			p.cancel(body.Question)
			return
		}
		p.asked.tell(body)
	}
	// A detail answers a copy that asked for one, and none does.
}

// begin answers a question in the background, unless this is already the case.
func (p *Program) begin(ctx context.Context, id uuid.UUID, known pending) {
	p.answers.mu.Lock()
	defer p.answers.mu.Unlock()
	if _, running := p.answers.running[id]; running {
		return // The server did not see that this machine has it.
	}
	if p.answers.running == nil {
		p.answers.running = map[uuid.UUID]context.CancelFunc{}
	}
	if known.answer.Body == nil && !known.accepted && len(p.answers.running) >= maxPending {
		known.answer = ending(id, protocol.StateRejected, "Too many questions are waiting for this person. Ask again later.")
	}
	ctx, cancel := context.WithCancel(ctx)
	p.answers.running[id] = cancel
	if known.question.Body != nil {
		p.save(id, known)
	}
	p.answers.work.Go(func() {
		defer func() {
			cancel()
			p.answers.mu.Lock()
			defer p.answers.mu.Unlock()
			delete(p.answers.running, id)
		}()
		p.answer(ctx, id, known)
	})
}

// answer answers a question, and returns once the server knows the result.
func (p *Program) answer(ctx context.Context, id uuid.UUID, known pending) {
	if known.answer.Body == nil {
		// A copy costs something. The server refuses this when the question has ended, or
		// when another machine has it.
		err := p.outbox.deliver(ctx, protocol.New(protocol.Update{Question: id, State: protocol.StateWorking}))
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			p.forget(id)
			return
		}
		state, text := p.Answer(ctx, id, known.question.Body.(protocol.Question))
		known.answer = ending(id, state, text)
		if _, err := protocol.Encode(known.answer); err != nil {
			slog.Warn("an answer cannot be sent", "question", id, "error", err)
			known.answer = ending(id, protocol.StateFailed, "The answer cannot be sent: it is empty, too long, or not a text.")
		}
		if !p.keep(ctx, id, known) {
			return
		}
	}
	err := p.outbox.deliver(ctx, known.answer)
	if ctx.Err() != nil {
		return
	}
	update := known.answer.Body.(protocol.Update)
	slog.Info("a question ended", "question", id, "state", update.State, "refused", err != nil)
	p.forget(id)
}

func ending(question uuid.UUID, state protocol.State, text string) protocol.Message {
	return protocol.New(protocol.Update{Question: question, State: state, Parts: []protocol.Part{{Text: text}}})
}

// keep saves an answer, unless its question was canceled or the program stops.
func (p *Program) keep(ctx context.Context, id uuid.UUID, known pending) bool {
	p.answers.mu.Lock()
	defer p.answers.mu.Unlock()
	if ctx.Err() != nil {
		return false
	}
	p.save(id, known)
	return true
}

// cancel stops the answer to a question that is not needed anymore.
func (p *Program) cancel(id uuid.UUID) {
	p.answers.mu.Lock()
	defer p.answers.mu.Unlock()
	if stop := p.answers.running[id]; stop != nil {
		stop()
	}
	p.forget(id)
}

// resume starts again the questions that a previous run left.
func (p *Program) resume(ctx context.Context) {
	entries, err := os.ReadDir(p.questions())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Error("read the questions of the last run", "error", err)
	}
	for _, entry := range entries {
		name, unfinished := strings.CutSuffix(entry.Name(), unfinishedSuffix)
		id, err := uuid.Parse(strings.TrimSuffix(name, ".json"))
		if err != nil {
			continue
		}
		if unfinished { // The program stopped while it wrote this file.
			p.remove(fileOf(id) + unfinishedSuffix)
			continue
		}
		known, err := p.load(id)
		if err != nil {
			// Another version of the program can have written it.
			slog.Error("read a question of the last run", "question", id, "error", err)
			known = pending{answer: ending(id, protocol.StateFailed, "The program of this person restarted and lost the question. Ask it again.")}
		}
		known.accepted = true
		p.begin(ctx, id, known)
	}
}

// saved is the file of a question. The messages are the ones of the protocol.
type saved struct {
	Question jsontext.Value `json:"question"`
	Answer   jsontext.Value `json:"answer,omitzero"`
}

// questions is where the questions of this machine are. An answer must never go to another
// server, or to the teams of another person.
func (p *Program) questions() string {
	hash := sha256.Sum256([]byte(strings.TrimRight(p.ServerURL, "/") + "\n" + p.Token))
	return filepath.Join(p.Folder, "questions", hex.EncodeToString(hash[:16]))
}

// onDisk uses the folder of the questions, and nothing outside of it: the names of the
// files come from another machine.
func (p *Program) onDisk(use func(*os.Root) error) error {
	if err := os.MkdirAll(p.questions(), 0o700); err != nil {
		return err
	}
	disk, err := os.OpenRoot(p.questions())
	if err != nil {
		return err
	}
	defer func() { _ = disk.Close() }()
	return use(disk)
}

func fileOf(id uuid.UUID) string { return id.String() + ".json" }

const unfinishedSuffix = ".new"

func (p *Program) load(id uuid.UUID) (pending, error) {
	var data []byte
	err := p.onDisk(func(disk *os.Root) (err error) {
		data, err = disk.ReadFile(fileOf(id))
		return err
	})
	if err != nil {
		return pending{}, err
	}
	var file saved
	if err := json.Unmarshal(data, &file); err != nil {
		return pending{}, err
	}
	var known pending
	if known.question, err = protocol.Decode(file.Question); err != nil {
		return pending{}, err
	}
	if _, ok := known.question.Body.(protocol.Question); !ok || known.question.ID != id {
		return pending{}, errors.New("the file does not hold this question")
	}
	if file.Answer == nil {
		return known, nil
	}
	if known.answer, err = protocol.Decode(file.Answer); err != nil {
		return pending{}, err
	}
	if update, ok := known.answer.Body.(protocol.Update); !ok || update.Question != id {
		return pending{}, errors.New("the file does not hold the answer to this question")
	}
	return known, nil
}

// save keeps a question on the disk. After an error, the question continues in memory:
// only a crash would lose it.
func (p *Program) save(id uuid.UUID, known pending) {
	err := func() error {
		var file saved
		var err error
		if file.Question, err = protocol.Encode(known.question); err != nil {
			return err
		}
		if known.answer.Body != nil {
			if file.Answer, err = protocol.Encode(known.answer); err != nil {
				return err
			}
		}
		data, err := json.Marshal(file)
		if err != nil {
			return err
		}
		return p.onDisk(func(disk *os.Root) error {
			// A crash must not leave half of a file.
			temporary := fileOf(id) + unfinishedSuffix
			if err := write(disk, temporary, data); err != nil {
				return errors.Join(err, disk.Remove(temporary))
			}
			if err := disk.Rename(temporary, fileOf(id)); err != nil {
				return err
			}
			// A power cut must not undo the new name either. Some systems cannot promise it.
			if folder, err := disk.Open("."); err == nil {
				_ = errors.Join(folder.Sync(), folder.Close())
			}
			return nil
		})
	}()
	if err != nil {
		slog.Error("keep a question on the disk", "question", id, "error", err)
	}
}

// write returns once the file would survive a power cut.
func write(disk *os.Root, name string, data []byte) error {
	file, err := disk.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return errors.Join(err, file.Sync(), file.Close())
}

func (p *Program) forget(id uuid.UUID) { p.remove(fileOf(id)) }

func (p *Program) remove(name string) {
	err := p.onDisk(func(disk *os.Root) error { return disk.Remove(name) })
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Error("remove a question from the disk", "error", err)
	}
}
