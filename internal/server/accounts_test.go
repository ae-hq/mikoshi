package server

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/madaagain/mikoshi/internal/server/database"
	"github.com/madaagain/mikoshi/internal/server/email"
)

// mailbox replaces the email service.
type mailbox struct {
	mu     sync.Mutex
	emails []email.Email
	err    error
}

func (m *mailbox) Send(_ context.Context, sent email.Email) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.emails = append(m.emails, sent)
	return nil
}

// signInWorld is a server with its real database, which browsers reach over TLS.
type signInWorld struct {
	t      *testing.T
	pool   *pgxpool.Pool
	emails *mailbox
	server *httptest.Server
}

func newSignInWorld(t *testing.T) *signInWorld {
	t.Helper()
	w := &signInWorld{t: t, pool: newPool(t), emails: &mailbox{}}
	s := newServer(database.NewStore(w.pool), Settings{
		PublicURL: url.URL{Scheme: "https", Host: "mikoshi.example.com"}, ClientIPHeader: "X-Real-IP", Emails: w.emails,
	})
	w.server = httptest.NewTLSServer(s.handler())
	t.Cleanup(w.server.Close)
	return w
}

// exec changes the database, such as the time of a code.
func (w *signInWorld) exec(sql string) {
	w.t.Helper()
	if _, err := w.pool.Exec(w.t.Context(), sql); err != nil {
		w.t.Fatal(err)
	}
}

// browser keeps its cookies. Each one is on a network of its own.
type browser struct {
	*signInWorld
	client  *http.Client
	network string
	headers map[string]string
}

func (w *signInWorld) browser(network string) *browser {
	w.t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		w.t.Fatal(err)
	}
	return &browser{signInWorld: w, client: &http.Client{Transport: w.server.Client().Transport, Jar: jar}, network: network}
}

func (b *browser) send(method, path, body string) (status int, answer string) {
	b.t.Helper()
	request, err := http.NewRequestWithContext(b.t.Context(), method, b.server.URL+path, strings.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Real-IP", b.network)
	for name, value := range b.headers {
		request.Header.Set(name, value)
	}
	response, err := b.client.Do(request)
	if err != nil {
		b.t.Error(err)
		return 0, ""
	}
	defer func() { _ = response.Body.Close() }()
	var text bytes.Buffer
	if _, err := text.ReadFrom(response.Body); err != nil {
		b.t.Error(err)
	}
	return response.StatusCode, strings.TrimSpace(text.String())
}

func (b *browser) want(status int, answer, method, path, body string) {
	b.t.Helper()
	gotStatus, got := b.send(method, path, body)
	if gotStatus != status || (answer != "" && got != answer) {
		b.t.Fatalf("%s %s %s = %d %q, want %d %q", method, path, body, gotStatus, got, status, answer)
	}
}

var codeInText = regexp.MustCompile(`\n(\d{4} \d{4})\n`)

// ask asks for a code and reads it in the last email.
func (b *browser) ask(address string) (code string) {
	b.t.Helper()
	b.want(http.StatusNoContent, "", http.MethodPost, "/api/sign-in", `{"email":"`+address+`"}`)
	return b.lastCode()
}

func (w *signInWorld) lastCode() string {
	w.t.Helper()
	w.emails.mu.Lock()
	defer w.emails.mu.Unlock()
	if len(w.emails.emails) == 0 {
		w.t.Fatal("no email left")
	}
	found := codeInText.FindStringSubmatch(w.emails.emails[len(w.emails.emails)-1].Text)
	if found == nil {
		w.t.Fatal("no code in the last email")
	}
	return found[1]
}

func (b *browser) wantCode(status int, answer, code string) {
	b.t.Helper()
	b.want(status, answer, http.MethodPost, "/api/sign-in/code", `{"code":"`+code+`"}`)
}

// join signs in Ada, who is new.
func (b *browser) join(address string) {
	b.t.Helper()
	b.wantCode(http.StatusOK, `{}`, b.ask(address))
	b.want(http.StatusOK, `{"username":"ada"}`, http.MethodPost, "/api/sign-in/name", `{"username":"ada"}`)
}

// another returns a code that is not this one.
func another(code string) string {
	if code == "0000 0000" {
		return "0000 0001"
	}
	return "0000 0000"
}

func TestSigningInOutAndInAgain(t *testing.T) {
	w := newSignInWorld(t)
	b := w.browser("198.51.100.1")
	b.want(http.StatusUnauthorized, "", http.MethodGet, "/api/me", "")
	b.join("Ada@Example.com")
	b.want(http.StatusOK, `{"username":"ada"}`, http.MethodGet, "/api/me", "")

	address, err := url.Parse(w.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := b.client.Jar.Cookies(address)
	b.want(http.StatusNoContent, "", http.MethodPost, "/api/sign-out", "")
	b.want(http.StatusUnauthorized, "", http.MethodGet, "/api/me", "")
	b.client.Jar.SetCookies(address, old)
	b.want(http.StatusUnauthorized, "", http.MethodGet, "/api/me", "")

	// Other capitals, another browser, the same account.
	again := w.browser("198.51.100.2")
	again.wantCode(http.StatusOK, `{"username":"ada"}`, again.ask(" aDA@example.COM "))
	again.want(http.StatusOK, `{"username":"ada"}`, http.MethodGet, "/api/me", "")
	w.exec("update sessions set expires_at = now()")
	again.want(http.StatusUnauthorized, "", http.MethodGet, "/api/me", "")
	again.want(http.StatusNoContent, "", http.MethodPost, "/api/sign-out", "")
}

func TestACodeThatMustNotWork(t *testing.T) {
	w := newSignInWorld(t)
	for name, test := range map[string]func(b *browser, code string) (typed string){
		"wrong":   func(_ *browser, code string) string { return another(code) },
		"empty":   func(*browser, string) string { return "" },
		"expired": func(_ *browser, code string) string { w.exec("update sign_ins set expires_at = now()"); return code },
		"used":    func(b *browser, code string) string { b.wantCode(http.StatusOK, "", code); return code },
		"too many tries": func(b *browser, code string) string {
			for range database.CodeTries {
				b.wantCode(http.StatusForbidden, "", another(code))
			}
			return code
		},
		"replaced by a new one": func(b *browser, code string) string {
			for b.ask("ada@example.com") == code {
				continue // One time in a hundred million.
			}
			return code
		},
		"asked for by another browser": func(b *browser, code string) string {
			b.client = w.browser("").client
			return code
		},
		"asked for by another browser that has its own": func(b *browser, code string) string {
			other := w.browser("192.0.2.77")
			for other.ask("mallory@example.com") == code {
				continue
			}
			b.client = other.client
			return code
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := w.browser("198.51.100.1")
			b.t = t
			w.exec("delete from sign_ins")
			code := test(b, b.ask("ada@example.com"))
			b.wantCode(http.StatusForbidden, database.ErrWrongCode.Error(), code)
			b.want(http.StatusUnauthorized, "", http.MethodGet, "/api/me", "")
		})
	}
}

// Every try happens at the same time, so the limit cannot be passed by being fast.
func TestTriesAtTheSameTime(t *testing.T) {
	w := newSignInWorld(t)
	b := w.browser("198.51.100.1")
	code := b.ask("ada@example.com")
	together := func(count int, send func() int) map[int]int {
		statuses := make(chan int, count)
		for range count {
			go func() { statuses <- send() }()
		}
		counts := map[int]int{}
		for range count {
			counts[<-statuses]++
		}
		return counts
	}
	try := func(code string) func() int {
		return func() int {
			status, _ := b.send(http.MethodPost, "/api/sign-in/code", `{"code":"`+code+`"}`)
			return status
		}
	}
	if got := together(20, try(another(code))); got[http.StatusForbidden] != 20 {
		t.Errorf("wrong codes: %v, want 20 refusals", got)
	}
	var tries int
	if err := w.pool.QueryRow(t.Context(), "select tries from sign_ins").Scan(&tries); err != nil || tries != database.CodeTries {
		t.Errorf("tries = %d, %v, want %d", tries, err, database.CodeTries)
	}
	b.wantCode(http.StatusForbidden, "", code)

	w.exec("delete from sign_ins")
	if got := together(5, try(b.ask("ada@example.com"))); got[http.StatusOK] != 1 {
		t.Errorf("the right code 5 times: %v, want it to work once", got)
	}

	w.exec("delete from sign_ins")
	got := together(20, func() int {
		status, _ := w.browser("198.51.100.1").send(http.MethodPost, "/api/sign-in", `{"email":"ada@example.com"}`)
		return status
	})
	if got[http.StatusNoContent] != database.CodesPerAddress || got[http.StatusTooManyRequests] != 20-database.CodesPerAddress {
		t.Errorf("20 codes for one address: %v, want %d", got, database.CodesPerAddress)
	}
}

func TestTheLimitOfCodes(t *testing.T) {
	w := newSignInWorld(t)
	ask := func(network, address string) int {
		status, _ := w.browser(network).send(http.MethodPost, "/api/sign-in", `{"email":"`+address+`"}`)
		return status
	}
	for range database.CodesPerAddress {
		if got := ask("198.51.100.1", "ada@example.com"); got != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", got)
		}
	}
	if got := ask("198.51.100.2", "ADA@example.com"); got != http.StatusTooManyRequests {
		t.Errorf("one more code from another network = %d, want 429", got)
	}
	if got := ask("198.51.100.1", "bob@example.com"); got != http.StatusNoContent {
		t.Errorf("a code for someone else = %d, want 204", got)
	}
	w.exec("update sign_ins set created_at = now() - interval '61 minutes'")
	if got := ask("198.51.100.2", "ada@example.com"); got != http.StatusNoContent {
		t.Errorf("a code one hour later = %d, want 204", got)
	}

	w.exec(`insert into sign_ins (browser_hash, email, network, code_hash, expires_at)
		select sha256(n::text::bytea), n || '@example.com', '2001:db8:0:1::/64', sha256('code'), now() from generate_series(1, 30) n`)
	if got := ask("2001:db8:0:1:ffff::9", "carol@example.com"); got != http.StatusTooManyRequests {
		t.Errorf("a code from the same IPv6 network = %d, want 429", got)
	}
	if got := ask("2001:db8:0:2::9", "carol@example.com"); got != http.StatusNoContent {
		t.Errorf("a code from another IPv6 network = %d, want 204", got)
	}
}

func TestTheAnswerNeverTellsWhetherAnAddressHasAnAccount(t *testing.T) {
	w := newSignInWorld(t)
	w.browser("198.51.100.1").join("ada@example.com")
	known, unknown := w.browser("198.51.100.2"), w.browser("198.51.100.3")
	known.ask("ada@example.com")
	unknown.ask("bob@example.com")
	emails := w.emails.emails[len(w.emails.emails)-2:]
	withoutCode := func(sent email.Email) email.Email {
		digits := regexp.MustCompile(`\d{4} \d{4}`)
		return email.Email{
			Subject: digits.ReplaceAllString(sent.Subject, ""), Text: digits.ReplaceAllString(sent.Text, ""), HTML: digits.ReplaceAllString(sent.HTML, ""),
		}
	}
	if withoutCode(emails[0]) != withoutCode(emails[1]) {
		t.Errorf("the emails differ: %+v and %+v", emails[0], emails[1])
	}
	_, one := known.send(http.MethodPost, "/api/sign-in/code", `{"code":"1"}`)
	_, other := unknown.send(http.MethodPost, "/api/sign-in/code", `{"code":"1"}`)
	if one != other {
		t.Errorf("a wrong code answers %q and %q, want the same", one, other)
	}
}

func TestChoosingAName(t *testing.T) {
	w := newSignInWorld(t)
	w.browser("198.51.100.1").join("ada@example.com")
	b := w.browser("198.51.100.2")
	choose := func(b *browser, status int, name string) {
		t.Helper()
		body, err := json.Marshal(person{Username: name})
		if err != nil {
			t.Fatal(err)
		}
		b.want(status, "", http.MethodPost, "/api/sign-in/name", string(body))
	}
	choose(b, http.StatusForbidden, "bob")
	code := b.ask("bob@example.com")
	choose(b, http.StatusForbidden, "bob")
	b.wantCode(http.StatusOK, `{}`, code)
	for _, name := range []string{"", " ", "-bob", "_bob", "bob smith", "bob\n", "bób", "bob;ls", strings.Repeat("b", maxUsername+1)} {
		choose(b, http.StatusBadRequest, name)
	}
	choose(b, http.StatusConflict, "ADA")

	// The same person in two browsers has one account.
	other := w.browser("198.51.100.3")
	other.wantCode(http.StatusOK, `{}`, other.ask("bob@example.com"))
	choose(b, http.StatusOK, strings.Repeat("b", maxUsername))
	other.want(http.StatusOK, `{"username":"`+strings.Repeat("b", maxUsername)+`"}`, http.MethodPost, "/api/sign-in/name", `{"username":"bobby"}`)
	choose(other, http.StatusForbidden, "again")

	late := w.browser("198.51.100.4")
	late.wantCode(http.StatusOK, `{}`, late.ask("carol@example.com"))
	w.exec("update sign_ins set expires_at = now()")
	choose(late, http.StatusForbidden, "carol")
}

func TestARequestFromAnotherSite(t *testing.T) {
	w := newSignInWorld(t)
	b := w.browser("198.51.100.1")
	b.join("ada@example.com")
	for _, headers := range []map[string]string{
		{"Sec-Fetch-Site": "cross-site"}, {"Sec-Fetch-Site": "same-site"}, {"Origin": "https://evil.example"}, {"Origin": "null"},
	} {
		b.headers = headers
		b.want(http.StatusForbidden, "", http.MethodPost, "/api/sign-out", "")
		b.want(http.StatusForbidden, "", http.MethodPost, "/api/sign-in", `{"email":"bob@example.com"}`)
	}
	b.headers = map[string]string{"Content-Type": "text/plain"}
	b.want(http.StatusUnsupportedMediaType, "", http.MethodPost, "/api/sign-in", `{"email":"bob@example.com"}`)
	b.headers = map[string]string{"Sec-Fetch-Site": "same-origin"}
	b.want(http.StatusOK, `{"username":"ada"}`, http.MethodGet, "/api/me", "")
	b.want(http.StatusNoContent, "", http.MethodPost, "/api/sign-out", "")
}

func TestWhatIsNotAnEmailAddress(t *testing.T) {
	w := newSignInWorld(t)
	b := w.browser("198.51.100.1")
	for _, body := range []string{
		`{}`, `{"email":""}`, `{"email":"ada"}`, `{"email":"ada@"}`, `{"email":"Ada <ada@example.com>"}`, `{"email":"ada@example.com, bob@example.com"}`,
		`{"email":"İda@example.com"}`, "{\"email\":\"ada@\u212aiwi.example\"}", `{"email":"ada@example.com\nBcc: bob@example.com"}`, `{"email":["ada@example.com"]}`, `not JSON`, `{"email":"ada@ex ample.com"}`,
		`{"email":"` + strings.Repeat("a", maxEmail) + `@example.com"}`, `{"email":"` + strings.Repeat("a", maxBody) + `"}`,
	} {
		b.want(http.StatusBadRequest, "", http.MethodPost, "/api/sign-in", body)
	}
	if len(w.emails.emails) != 0 {
		t.Errorf("emails = %v, want none", w.emails.emails)
	}
}

func TestAServerInPublicNeverWritesACodeInItsLogs(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	w := newSignInWorld(t)
	b := w.browser("198.51.100.1")
	code := b.ask("ada@example.com")
	b.wantCode(http.StatusForbidden, "", another(code))
	b.wantCode(http.StatusOK, "", code)
	w.emails.err = errors.New("the service is down")
	b.want(http.StatusBadGateway, "", http.MethodPost, "/api/sign-in", `{"email":"ada@example.com"}`)
	w.pool.Close()
	b.want(http.StatusServiceUnavailable, "the server cannot do this for now", http.MethodPost, "/api/sign-in", `{"email":"ada@example.com"}`)
	b.want(http.StatusServiceUnavailable, "the server cannot do this for now", http.MethodPost, "/api/sign-in/code", `{"code":"12345678"}`)

	if !strings.Contains(logs.String(), "the service is down") {
		t.Errorf("logs = %q, want the cause of the failure", logs.String())
	}
	if strings.Contains(logs.String(), code) || strings.Contains(logs.String(), strings.ReplaceAll(code, " ", "")) || strings.Contains(logs.String(), "ada@") {
		t.Errorf("a code or an address is in the logs: %s", logs.String())
	}
}

func TestTheCookies(t *testing.T) {
	for scheme, want := range map[string]string{
		"https": "__Host-mikoshi-session=token; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax",
		"http":  "mikoshi-session=token; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax",
	} {
		recorder := httptest.NewRecorder()
		newServer(nil, Settings{PublicURL: url.URL{Scheme: scheme}}).setCookie(recorder, sessionCookie, "token", database.SessionLifetime)
		if got := recorder.Header().Get("Set-Cookie"); got != want {
			t.Errorf("%s: %s, want %s", scheme, got, want)
		}
	}
}

func TestTheNetworkOfAVisitor(t *testing.T) {
	for _, test := range []struct {
		header   string
		values   []string
		remote   string
		expected string
	}{
		{"", nil, "198.51.100.1:5000", "198.51.100.1"},
		{"", []string{"203.0.113.9"}, "198.51.100.1:5000", "198.51.100.1"},
		{"", nil, "[::ffff:198.51.100.1]:5000", "198.51.100.1"},
		{"", nil, "[fe80::1%eth0]:5000", "fe80::/64"},
		{"X-Forwarded-For", []string{"1.1.1.1, 203.0.113.9"}, "10.0.0.1:5000", "203.0.113.9"},
		{"X-Forwarded-For", []string{"1.1.1.1", "203.0.113.9"}, "10.0.0.1:5000", "203.0.113.9"},
		{"X-Forwarded-For", []string{"nonsense"}, "10.0.0.1:5000", "unknown"},
		{"X-Forwarded-For", nil, "10.0.0.1:5000", "unknown"},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)
		request.RemoteAddr = test.remote
		request.Header["X-Forwarded-For"] = test.values
		if got := newServer(nil, Settings{ClientIPHeader: test.header}).network(request); got != test.expected {
			t.Errorf("%+v: network = %q", test, got)
		}
	}
}

func TestOldCodesAndSessionsAreForgotten(t *testing.T) {
	w := newSignInWorld(t)
	w.browser("198.51.100.1").join("ada@example.com")
	w.browser("198.51.100.2").wantCode(http.StatusForbidden, "", "")
	left := func() (sessions, codes int) {
		if err := database.NewStore(w.pool).Forget(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := w.pool.QueryRow(t.Context(), "select (select count(*) from sessions), (select count(*) from sign_ins)").Scan(&sessions, &codes); err != nil {
			t.Fatal(err)
		}
		return sessions, codes
	}
	if sessions, codes := left(); sessions != 1 || codes != 1 {
		t.Errorf("%d sessions and %d codes, want them kept", sessions, codes)
	}
	w.exec("update sessions set expires_at = now()")
	w.exec("update sign_ins set created_at = now() - interval '25 hours'")
	if sessions, codes := left(); sessions != 0 || codes != 0 {
		t.Errorf("%d sessions and %d codes, want them deleted", sessions, codes)
	}
}

func TestAFailureOfTheEmailsDoesNotLockPeopleOut(t *testing.T) {
	w := newSignInWorld(t)
	b := w.browser("198.51.100.1")
	w.emails.err = email.ErrRefused
	for range database.CodesPerAddress + 1 {
		b.want(http.StatusBadGateway, "", http.MethodPost, "/api/sign-in", `{"email":"ada@example.com"}`)
	}
	w.emails.err = nil
	b.join("ada@example.com")

	// An email whose answer is lost may have arrived.
	w.emails.err = errors.New("the answer is lost")
	for range database.CodesPerAddress {
		b.want(http.StatusBadGateway, "", http.MethodPost, "/api/sign-in", `{"email":"dave@example.com"}`)
	}
	b.want(http.StatusTooManyRequests, "", http.MethodPost, "/api/sign-in", `{"email":"dave@example.com"}`)

	// Someone who uses the failure to send without a limit is still stopped.
	w.exec("update sign_ins set failed_at = now()")
	w.exec("insert into sign_ins (browser_hash, email, network, code_hash, expires_at, failed_at) " +
		"select sha256(n::text::bytea), 'bob@example.com', '198.51.100.1', sha256('code'), now(), now() from generate_series(1, 30) n")
	b.want(http.StatusTooManyRequests, "", http.MethodPost, "/api/sign-in", `{"email":"carol@example.com"}`)
}

// A person signs in from two tabs of the same browser.
func TestANewSessionEndsTheOneThatItReplaces(t *testing.T) {
	w := newSignInWorld(t)
	b := w.browser("198.51.100.1")
	b.join("ada@example.com")
	b.wantCode(http.StatusOK, `{"username":"ada"}`, b.ask("ada@example.com"))
	b.want(http.StatusNoContent, "", http.MethodPost, "/api/sign-out", "")
	var left int
	if err := w.pool.QueryRow(t.Context(), "select count(*) from sessions").Scan(&left); err != nil || left != 0 {
		t.Errorf("%d sessions left, %v, want none", left, err)
	}
}

// Refused requests must not wait for each other, or they take every connection to the
// database. Here, someone else has the lock of this address.
func TestAFloodOfRefusedRequestsDoesNotWait(t *testing.T) {
	w := newSignInWorld(t)
	b := w.browser("198.51.100.1")
	for range database.CodesPerAddress {
		b.ask("ada@example.com")
	}
	lock, err := w.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := lock.Exec(t.Context(), "select pg_advisory_xact_lock(1, hashtext('ada@example.com'))"); err != nil {
		t.Fatal(err)
	}
	b.want(http.StatusTooManyRequests, "", http.MethodPost, "/api/sign-in", `{"email":"ada@example.com"}`)
}

// A burst comes before any code exists, so that no request is refused at once. Each one
// then wants the lock of this address, that someone else has.
func TestABurstLeavesTheDatabaseToTheOthers(t *testing.T) {
	w := newSignInWorld(t)
	lock, err := w.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lock.Exec(t.Context(), "select pg_advisory_xact_lock(1, hashtext('ada@example.com'))"); err != nil {
		t.Fatal(err)
	}
	var burst sync.WaitGroup
	for range 4 * w.pool.Config().MaxConns {
		burst.Go(func() {
			w.browser("198.51.100.1").send(http.MethodPost, "/api/sign-in", `{"email":"ada@example.com"}`)
		})
	}
	time.Sleep(300 * time.Millisecond) // The burst has every connection that it can take.
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := w.pool.Ping(ctx); err != nil {
		t.Errorf("nothing is left for the others: %v", err)
	}
	if err := lock.Rollback(t.Context()); err != nil {
		t.Error(err)
	}
	burst.Wait()
}

func TestALocalServerOnlyAnswersToItsMachine(t *testing.T) {
	for host, want := range map[string]int{
		"localhost:8080": http.StatusUnauthorized, "127.0.0.1:8080": http.StatusUnauthorized, "[::1]:8080": http.StatusUnauthorized,
		"evil.example": http.StatusForbidden, "localhost.evil.example:8080": http.StatusForbidden, "": http.StatusForbidden,
	} {
		for _, isLocal := range []bool{true, false} {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/me", nil)
			request.Host = host
			response := httptest.NewRecorder()
			newServer(nil, Settings{IsLocal: isLocal}).handler().ServeHTTP(response, request)
			if !isLocal {
				want = http.StatusUnauthorized
			}
			if response.Code != want {
				t.Errorf("host %q, local %v: status = %d, want %d", host, isLocal, response.Code, want)
			}
			if response.Code == http.StatusUnauthorized && response.Header().Get("Cache-Control") != "no-store" {
				t.Error("the answer about a person can be cached")
			}
		}
	}
}
