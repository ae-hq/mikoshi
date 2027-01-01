package privacy

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// The secrets are made when the tests run, so that no scanner finds one in this file.
const (
	mixed = "aB3dE5fG7hJ9kL1mN2pQ4rS6tU8vW0xYzA1bC3dE5fG7hJ9kL1mN2pQ4rS6tU8vW0xYz"
	hex   = "3f9a1c7e5b2d8046a1c3e5f70b9d2468ace13579bdf02468ace13579bdf02468"
)

func clean(t *testing.T, folder, text string) string {
	t.Helper()
	got, err := Clean(t.Context(), folder, text)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestKnownFormats(t *testing.T) {
	folder := t.TempDir()
	begin, end := "-----BEGIN "+"PRIVATE KEY-----", "-----END "+"PRIVATE KEY-----"
	for name, secret := range map[string]string{
		"private key":             begin + "\n" + mixed + "\n" + mixed + "\nabc=\n" + end,
		"private key in one line": begin + `\n` + mixed + `\n` + end,
		"private key cut":         begin + "\n" + mixed + "\n" + mixed[:40],
		"openssh key":             strings.ReplaceAll(begin, "PRIVATE", "OPENSSH PRIVATE") + "\n" + mixed + "\n" + strings.ReplaceAll(end, "PRIVATE", "OPENSSH PRIVATE"),
		"pgp key":                 "-----BEGIN PGP " + "PRIVATE KEY BLOCK-----\n\n" + mixed + "\n-----END PGP " + "PRIVATE KEY BLOCK-----",
		"age":                     "AGE-SECRET-KEY-" + "1" + strings.ToUpper(mixed[:58]),
		"aws":                     "AKIA" + "Z7QW3ERTY5UIO2PA",
		"aws temporary":           "ASIA" + "Z7QW3ERTY5UIO2PA",
		"github":                  "ghp_" + mixed[:36],
		"github app":              "ghs_" + mixed[:36],
		"github fine-grained":     "github_pat_" + mixed[:22] + "_" + mixed[:59],
		"gitlab":                  "glpat-" + mixed[:20],
		"google":                  "AIza" + mixed[:35],
		"google oauth":            "GOCSPX-" + mixed[:28],
		"openai":                  "sk-proj-" + mixed[:48],
		"anthropic":               "sk-ant-api03-" + mixed + "-" + mixed[:20] + "AA",
		"groq":                    "gsk_" + mixed[:52],
		"hugging face":            "hf_" + mixed[:34],
		"stripe":                  "sk_live_" + mixed[:24],
		"stripe restricted":       "rk_test_" + mixed[:24],
		"stripe webhook":          "whsec_" + mixed[:32],
		"slack":                   "xoxb-" + "123456789012-1234567890123-" + mixed[:24],
		"slack webhook":           "https://hooks.slack.com/services/" + "T00000000/B00000000/" + mixed[:24],
		"discord webhook":         "https://discord.com/api/webhooks/" + "123456789012345678/" + mixed,
		"telegram":                "123456789:" + "AA" + mixed[:33],
		"twilio":                  "SK" + hex[:32],
		"sendgrid":                "SG." + mixed[:22] + "." + mixed[:43],
		"resend":                  "re_" + mixed[:8] + "_" + mixed[:24],
		"npm":                     "npm_" + mixed[:36],
		"pypi":                    "pypi-" + mixed,
		"docker":                  "dckr_pat_" + mixed[:27],
		"supabase":                "sbp_" + hex[:40],
		"digitalocean":            "dop_v1_" + hex,
		"vault":                   "hvs." + mixed[:24],
		"tailscale":               "tskey-auth-" + mixed[:30],
		"shopify":                 "shpat_" + hex[:32],
		"linear":                  "lin_api_" + mixed[:40],
		"figma":                   "figd_" + mixed[:40],
		"notion":                  "ntn_" + mixed[:46],
		"sentry":                  "sntrys_" + mixed,
		"jwt":                     "eyJhbGciOiJIUzI1NiJ9." + "eyJzdWIiOiIxMjM0NTY3ODkwIn0." + mixed[:43],
	} {
		t.Run(name, func(t *testing.T) {
			for _, around := range [][2]string{{"Use ", " for the tests."}, {"`", "`"}, {"KEY=", "\nNEXT=1"}, {`{"a":"`, `"}`}, {"", ""}} {
				got := clean(t, folder, around[0]+secret+around[1])
				if got != around[0]+Marker+around[1] {
					t.Errorf("%q\n became %q", around[0]+secret+around[1], got)
				}
			}
		})
	}
}

// The secrets are between « and ».
func TestSecretsNextToAName(t *testing.T) {
	folder := t.TempDir()
	marks := regexp.MustCompile("«(.*?)»")
	for _, marked := range []string{
		"postgres://admin:«hunter2»@db.example.com/prod",
		"redis://:«p@hunter2»@cache:6379",
		"Authorization: Bearer «" + hex[:23] + "»",
		`curl -H "authorization: token «` + hex[:40] + `»"`,
		"Authorization: Basic «" + "bWFkYT" + "pIdW50ZXJQYXNz" + "»",
		"DB_PASSWORD=«hunter2»",
		"DB_PASSWORD=«Winter-2024!»\nDB_HOST=db",
		"DB_PASSWORD=«acme_2024»",
		"DB_PASSWORD=«2024Winter!»",
		"DB_PASSWORD=«!Winter2024»",
		"DB_PASSWORD=«" + "kXqZvT" + "bNwLpRsD" + "»",
		"API_KEY=«" + "abcdefghijkl" + "123456" + "»",
		"API_KEY=«my-super-secret-key-2024»",
		"export API_KEY='«ab12cder2»'",
		`{"clientSecret": "«hunter2»", "a": 1}`,
		"The password is `«hunter2»`.",
		"**Token**: «ab12cder2»",
		"mysql --password «hunter2» -h db",
		"aws_secret_access_key = «" + mixed[:33] + "»",
		"Log in as admin (password: «hunter2»).",
		"{user:admin,password:«hunter2»}",
		"password: «Tr0ub4dor&3»",
		"The API key is «abc123def456er2»",
		`curl -d "{\"password\": \"«hunter2»\"}"`,
		"The password is: «hunter2»",
		"<password>«hunter2»</password>",
		"| password | «hunter2» |",
		`password="«a#b$c9x,d;e&fer2»"`,
		"secret_url=https://a.example.com/x?token=«abc123der2»&page=2",
		`'a\n«ghp_` + mixed[:39] + "»'",
	} {
		text, want := marks.ReplaceAllString(marked, "$1"), marks.ReplaceAllString(marked, Marker)
		if got := clean(t, folder, text); got != want {
			t.Errorf("%q\n became %q\n want %q", text, got, want)
		}
	}
}

func TestOrdinaryMessagesDoNotChange(t *testing.T) {
	folder := t.TempDir()
	write(t, `NODE_ENV=production
PORT=3000
API_URL=https://api.example.com/v2/users
AWS_REGION=eu-west-3
DB_PASSWORD=postgres
DATABASE_URL=postgres://postgres:postgres@localhost:5432/app
AUTH_URL=http://localhost:3000/api/auth
TOKEN_TTL=15m
MODEL=claude-opus-4-1-20250805
APP_NAME="My Application"
API_KEY=your-api-key-here
EMPTY_SECRET=
DEBUG=true
`, folder, ".env")
	for _, text := range []string{
		"",
		"Fixed in 2fd4e1c67a2d28fced849ee1bb76e7391b93eb12 (2fd4e1c), after 47deqpj8.",
		"The API key was removed in commit 2fd4e1c67a2d28fced849ee1bb76e7391b93eb12.",
		"The thread 0f0c1e4a-3b1c-4b1a-9c1e-7a4a1a7a1a7a is closed.",
		"sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
		"integrity sha256-47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=",
		"In production, the server listens on 3000 and connects to postgres, in eu-west-3.",
		"We use claude-opus-4-1-20250805 with https://api.example.com/v2/users for My Application.",
		`token := os.Getenv("GITHUB_TOKEN2")`,
		"const password = process.env.DB_PASSWORD2;",
		"password: string; token?: string | null; secret: z.string().min(8)",
		"DATABASE_URL=postgres://$USER:$PASSWORD@localhost/app or postgres://<user>:<password>@host",
		"API_KEY=${API_KEY2} and --token $TOKEN2",
		"The token is refreshed every 15 minutes, and the secret is rotated.",
		"http://localhost:5173/@vite/client and git@github.com:madaagain/mikoshi.git",
		"The file starts with -----BEGIN " + "PRIVATE KEY-----, so the parser reads it as PEM.",
		"class=\"task-list-item-checkbox-container\" risk-assessment-of-the-new-module",
		"Le jeton est renouvelé. 秘密 😀\r\n\ttabs and `code`",
	} {
		want := strings.ReplaceAll(text, "-----BEGIN "+"PRIVATE KEY-----", Marker)
		if got := clean(t, folder, text); got != want {
			t.Errorf("%q\n became %q", text, got)
		}
	}
}

func TestValuesOfBlockedFiles(t *testing.T) {
	secret := "Xk7" + "pQz2"
	for name, test := range map[string]struct{ file, content, value string }{
		"environment":       {".env", "A=1\nDB_PASS=%s\n", secret},
		"quotes":            {".env", "export DB_PASS=\"%s\" # comment\n", secret},
		"comment":           {".env", "DB_PASS=%s # comment\r\n", secret},
		"old value":         {".env", "#DB_PASS=%s\n", secret},
		"spaces":            {".env", "PASSPHRASE=%s\n", "correct horse battery staple"},
		"symbols":           {".env", "DB_PASS=%s\n", "a#b$c,d;e&f<g"},
		"unnamed":           {".env", "THING=%s\n", mixed[:24]},
		"uuid":              {".env", "HEROKU_API_KEY=%s\n", "0f0c1e4a-3b1c-4b1a-9c1e-7a4a1a7a1a7a"},
		"address":           {".env", "DATABASE_URL=postgres://me:%s@db/app\n", secret},
		"json":              {"credentials.json", `{"user":"me","password":"%s","n":1}`, secret},
		"yaml":              {"k8s/secrets.yaml", "db:\n  password: %s\n", secret},
		"xml":               {".m2/settings.xml", "<password>%s</password>", secret},
		"netrc":             {".netrc", "machine a login me password %s\n", secret},
		"pgpass":            {".pgpass", "db:5432:app:me:%s\n", secret},
		"npmrc":             {".npmrc", "//registry.npmjs.org/:_authToken=%s\n", secret},
		"vault password":    {".vault_pass", "%s\n", secret},
		"blocked folder":    {".aws/sso/cache/a.json", `{"accessToken": "%s"}`, secret},
		"any letter case":   {"sub/PROD.ENV", "DB_PASS=%s\n", secret},
		"git":               {".git/config", "url = https://me:%s@example.com/a.git\n", secret},
		"file of a project": {"contracts/bank.txt", "The key: %s\n", secret},
		"file from above":   {"private.txt", "token %s\n", secret},
	} {
		t.Run(name, func(t *testing.T) {
			root := project(t, "app/web", map[string]string{"": "contracts\n/private.txt\n"})
			if err := os.MkdirAll(filepath.Join(root, ".git"), 0o700); err != nil {
				t.Fatal(err)
			}
			write(t, strings.Replace(test.content, "%s", test.value, 1), root, test.file)
			// The session runs in a subfolder, and can have read the files above it.
			got := clean(t, filepath.Join(root, "app/web"), "It is `"+test.value+"`, "+test.value+".")
			if want := "It is `" + Marker + "`, " + Marker + "."; got != want {
				t.Errorf("Clean() = %q, want %q", got, want)
			}
		})
	}
}

func TestAValueWrittenInAnotherWay(t *testing.T) {
	folder := t.TempDir()
	write(t, `{"password": "p\"a/s+s1é"}`, folder, "secrets.json")
	for _, text := range []string{`p"a/s+s1é`, `p\"a/s+s1é`, "p%22a%2Fs%2Bs1%C3%A9"} {
		if got := clean(t, folder, "x "+text+" y"); got != "x "+Marker+" y" {
			t.Errorf("%s became %q", text, got)
		}
	}
	if got := clean(t, folder, "nothing"); got != "nothing" {
		t.Errorf("Clean() = %q", got)
	}
}

func TestAFileInUTF16(t *testing.T) {
	folder := t.TempDir()
	content := []byte{0xff, 0xfe}
	for _, unit := range utf16.Encode([]rune("DB_PASS=hunter22\r\n")) {
		content = binary.LittleEndian.AppendUint16(content, unit)
	}
	write(t, string(content), folder, ".env")
	if got := clean(t, folder, "hunter22"); got != Marker {
		t.Errorf("Clean() = %q", got)
	}
}

func TestShortValuesOnlyMatchWholeWords(t *testing.T) {
	folder := t.TempDir()
	write(t, "DB_PASS=abc123\nOTHER_SECRET=abc123"+"def456\n", folder, ".env")
	if got, want := clean(t, folder, "xabc123 abc1234 abc123_ abc123def456"), "xabc123 abc1234 "+Marker+"_ "+Marker; got != want {
		t.Errorf("Clean() = %q, want %q", got, want)
	}
}

func TestLinksToBlockedFiles(t *testing.T) {
	outside, folder := t.TempDir(), t.TempDir()
	write(t, "DB_PASS=hunter22\n", outside, "shared")
	for link, target := range map[string]string{".env": filepath.Join(outside, "shared"), ".env.gone": "missing", ".env.loop": ".env.loop"} {
		if err := os.Symlink(target, filepath.Join(folder, link)); err != nil {
			t.Skip(err)
		}
	}
	if got := clean(t, folder, "hunter22"); got != Marker {
		t.Errorf("Clean() = %q", got)
	}
}

func TestNoTextComesOutWhenTheFilterFails(t *testing.T) {
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	large := t.TempDir()
	write(t, strings.Repeat("a b\n", maxBlockedFile/4+1), large, ".env")
	for name, test := range map[string]struct {
		ctx          context.Context //nolint:containedctx // Each case has its own.
		folder, text string
	}{
		"not in UTF-8":         {t.Context(), t.TempDir(), "a\xff"},
		"missing folder":       {t.Context(), filepath.Join(t.TempDir(), "gone"), "a"},
		"bad project file":     {t.Context(), project(t, "", map[string]string{"": "!a\n"}), "a"},
		"bad project file up":  {t.Context(), filepath.Join(project(t, "app", map[string]string{"": "!a\n"}), "app"), "a"},
		"canceled":             {canceled, t.TempDir(), "a"},
		"whole account":        {t.Context(), home, "a"},
		"blocked file too big": {t.Context(), large, "a"},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := Clean(test.ctx, test.folder, test.text); err == nil || got != "" {
				t.Errorf("Clean() = %q, %v, want an error and no text", got, err)
			}
		})
	}
}

func TestAProjectWithManyFilesAndValuesIsFast(t *testing.T) {
	folder := t.TempDir()
	for i := range 50 {
		for j := range 50 {
			write(t, "", folder, fmt.Sprintf("d%d", i), fmt.Sprintf("file-%d.go", j))
		}
	}
	var b strings.Builder
	for i := range 5000 {
		fmt.Fprintf(&b, `"secret%d":%d%s,`, i, i, mixed[:20])
	}
	write(t, b.String(), folder, "secrets.json")
	text := strings.Repeat("An ordinary sentence about the password of the token.\n", 2000)
	start := time.Now()
	if got := clean(t, folder, text); got != text {
		t.Error("the text changed")
	}
	if took := time.Since(start); took > timeLimit {
		t.Errorf("it took %v", took)
	} else {
		t.Log(took)
	}
}

func TestCodeAndProseDoNotChange(t *testing.T) {
	folder := t.TempDir()
	for name, text := range map[string]string{
		"base64 prose":      "The secret is base64-encoded in the manifest.",
		"sha prose":         "The token is SHA-256 hashed before it is stored.",
		"argon2":            "password_hash: argon2id, with the default cost.",
		"ts non-null":       "const secret = process.env.JWT_SECRET!;",
		"graphql":           "input LoginInput {\n  email: String!\n  password: String!\n}",
		"go pointer":        "cfg := Config{Token: &token, Name: name}",
		"oauth2 path":       "token_endpoint: /oauth2/token",
		"oauth2 type":       "token_type: oauth2",
		"npm package":       "secrets: @aws-sdk/client-secrets-manager",
		"openapi ref":       "token: #/components/schemas/Token",
		"file and line":     "- token: src/oauth2/token.ts:12",
		"global file":       "Move it to global-setup.e2e.playwright.config.ts first.",
		"basic file":        "Here is a basic docker-compose.v2.yml to start.",
		"placeholder":       "Set API_KEY=your-api-key-1 in the file.",
		"option file":       "vault login --token-file ./k8s/token.txt",
		"css":               "--color-token: var(--green-500); --token-size: 0.875rem;",
		"python address":    `url = f"postgresql://{user}:{password}@{host}/{name}"`,
		"go address":        `dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", user, pass, host, port, name)`,
		"oauth variables":   `curl -d "username=$USER&password=$PASSWORD&grant_type=password" $URL`,
		"oauth placeholder": "client_id=YOUR_ID&client_secret=YOUR_SECRET&grant_type=client_credentials",
		"color token":       "--token-primary: #3b82f6;",
		"python base64":     "token = base64.b64encode(raw).decode()",
		"python compare":    "if password1 == password2:\n    user.save()",
		"typescript base64": "const token = toBase64Url(randomBytes(32));",
		"typescript hmac":   "const secret = hmacSha256Hex(key, body);",
		"kubernetes client": "secret := k8sClient.CoreV1().Secrets(ns)",
		"test user":         "password: e2eTestUser.password,",
		"oauth2 client":     "headers.authorization = await oauth2Client.getAccessToken();",
		"basic header":      "Send `Authorization: Basic base64-encoded-credentials`.",
		"django timeout":    "PASSWORD_RESET_TIMEOUT = 259200",
		"timestamp":         "password_changed_at: 1705312345",
		"curve":             "The private key is secp256k1.",
		"aws arn":           "arn:aws:secretsmanager:eu-west-3:123456789012:secret:prod/db-x7K2pQ",
	} {
		t.Run(name, func(t *testing.T) {
			if got := clean(t, folder, text); got != text {
				t.Errorf("%q\n became %q", text, got)
			}
		})
	}
}

const manifest = "apiVersion: v1\nkind: Secret\nmetadata:\n  name: app-secrets\ntype: Opaque\n"

func TestSettingsOfBlockedFilesDoNotChange(t *testing.T) {
	for name, test := range map[string]struct{ file, content, text string }{
		"branch":                       {".git/config", "[branch \"feat/PROJ-1234-fix-login-redirect\"]\n\tremote = origin\n\tmerge = refs/heads/feat/PROJ-1234-fix-login-redirect\n", "I pushed the fix on feat/PROJ-1234-fix-login-redirect."},
		"max tokens":                   {".env", "MAX_TOKENS=128000\n", "The context window is 128000 tokens."},
		"token expiry":                 {".env", "TOKEN_EXPIRES_SECONDS=604800\n", "A week is 604800 seconds."},
		"gcp path":                     {".env", "GOOGLE_APPLICATION_CREDENTIALS=./service-account.json\n", "Put the file at ./service-account.json."},
		"key prefix":                   {".env", "S3_KEY_PREFIX=uploads/avatars/v2\n", "The images are in uploads/avatars/v2."},
		"mcp bearer":                   {".mcp.json", `{"headers": {"Authorization": "Bearer ${GH_TOKEN}"}}`, "It sends `Bearer ${GH_TOKEN}` as a header."},
		"allowed hash":                 {".claude/settings.local.json", `{"permissions":{"allow":["Bash(git show 2fd4e1c67a2d28fced849ee1bb76e7391b93eb12)"]}}`, "Fixed in 2fd4e1c67a2d28fced849ee1bb76e7391b93eb12."},
		"allowed path":                 {".claude/settings.local.json", `{"permissions":{"allow":["Read(//src/components/OAuth2CallbackHandler.tsx)"]}}`, "See src/components/OAuth2CallbackHandler.tsx."},
		"aws zone":                     {"main.tfstate", `{"index_key": "eu-west-3a"}`, "The subnet is in eu-west-3a."},
		"virtualenv":                   {".env/lib/python3.12/site-packages/a.py", "token = \"application/x-www-form-urlencoded\"\n", "Send it as application/x-www-form-urlencoded."},
		"placeholder":                  {".env.example", "JWT_SECRET=replace-me-with-a-long-random-value\n", "Change replace-me-with-a-long-random-value."},
		"keycloak":                     {".env", "KEYCLOAK_REALM=acme2024\nAUTH_MODE=oauth2\n", "The realm is acme2024, with oauth2."},
		"line after an empty password": {".env", "DB_PASSWORD=\n\nBROADCAST_DRIVER=log\n", "Set BROADCAST_DRIVER=log in the tests."},
		"line after a comment":         {".env", "# Database password\nDB_HOST=localhost\n", "Set DB_HOST=localhost first."},
		"sentence of a comment":        {".env", "# JWT secret: openssl rand -base64 32\nJWT_SECRET=\n", "Run openssl rand -base64 32 to make one."},
		"kubernetes metadata":          {"secrets.yaml", manifest, "kind: Deployment\nmetadata:\n  name: web\n"},
		"kubernetes type":              {"secrets.yaml", manifest, "The manifest has type: Opaque."},
		"field inside secrets":         {"secrets.json", `{"secrets": {"databaseUrl": "x"}}`, "Rename databaseUrl to dbUrl in config.ts."},
		"field after an empty one":     {"credentials.json", `{"password": "", "displayName": "Me"}`, "The type User has a displayName field."},
		"passport":                     {".env", "PASSPORT_STRATEGY=google-oauth20\n", "Install passport-google-oauth20."},
		"secret id":                    {".env", "AWS_SECRET_ID=prod/my-app/database\n", "It reads prod/my-app/database in Secrets Manager."},
		"password timeout":             {".env", "PASSWORD_RESET_TIMEOUT=259200\n", "3 days is 259200 seconds."},
		"allowed search":               {".claude/settings.local.json", `{"permissions":{"allow":["Bash(rg secret internal/agent/privacy/values.go)"]}}`, "The fix is in internal/agent/privacy/values.go, line 12."},
		"allowed test":                 {".claude/settings.local.json", `{"permissions":{"allow":["Bash(npx vitest run password src/auth/login2.test.ts)"]}}`, "Run src/auth/login2.test.ts."},
		"allowed kubectl":              {".claude/settings.local.json", `{"permissions":{"allow":["Bash(kubectl get secret payments-api-config -o yaml)"]}}`, "The deployment payments-api-config restarts."},
		"local address":                {".env", "NODE_ENV=production\nA=1\n", "Open http://localhost:3000?email=me@example.com in the browser."},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			write(t, test.content, folder, test.file)
			if got := clean(t, folder, test.text); got != test.text {
				t.Errorf("%s: %q\n%q\n became %q", test.file, test.content, test.text, got)
			}
		})
	}
}

func TestTheWaysToWriteAValueInABlockedFile(t *testing.T) {
	short := "Xk7" + "pQz!2"
	for name, test := range map[string]struct{ file, content, value string }{
		"gmail app password":        {".env", "SMTP_PASSWORD=\"%s\"\n", "kqzv" + " wbxr" + " tmpl" + " hjdf"},
		"gmail app password joined": {".env", "SMTP_PASSWORD=%s\n", "kqzv" + "wbxr" + "tmpl" + "hjdf"},
		"random letters":            {".env", "DB_PASSWORD=%s\n", "kXqZvT" + "bNwLpR"},
		"connection string end":     {"local.settings.json", `{"Db": "Server=db;User Id=sa;Password=%s"}`, short},
		"dsn end":                   {".env", "DB=\"host=db user=me password=%s\"\n", short},
		"query":                     {".env", "JDBC=jdbc:postgresql://db/app?user=me&password=%s&ssl=true\n", short},
		"wp-config":                 {"wp-config.php", "define( 'DB_PASSWORD', '%s' );\n", short},
		"php arrow":                 {"wp-config.php", "$db = ['password' => '%s'];\n", short},
		"nuget":                     {"nuget.config", `<add key="ClearTextPassword" value="%s" />`, short},
		"csv":                       {"credentials.csv", "User name,Password,Console login link\nbob,%s,https://1.signin.aws.amazon.com/console\n", short},
		"tfstate output":            {"terraform.tfstate", "{\"outputs\": {\"db_password\": {\n  \"value\": \"%s\",\n  \"type\": \"string\"}}}", short},
		"yaml block":                {"secrets.yaml", "password: |-\n  %s\n", short},
		"yaml flow":                 {"secrets.yaml", "db: {user: me, password: %s}\n", short},
		"yaml name value":           {"secrets.yaml", "- name: DB_PASSWORD\n  value: %s\n", short},
		"yaml list":                 {"secrets.yaml", "passwords:\n  - %s\n", short},
		"json list":                 {"secrets.json", `{"passwords": ["%s", "other"]}`, short},
		"starts with dollar":        {".env", "DB_PASSWORD='%s'\n", "$" + short},
		"starts with star":          {".env", "DB_PASSWORD=%s\n", "*" + short},
		"starts with percent":       {".env", "DB_PASSWORD=%s\n", "%" + short},
		"pw":                        {".env", "ADMIN_PW=%s\n", short},
		"toml":                      {"secrets.toml", "[db]\npassword = '''%s'''\n", short},
		"key made of words":         {".env", "JWT_KEY=%s\n", "my-super-secret-" + "jwt-key-2024"},
		"token made of words":       {".env", "ADMIN_TOKEN=%s\n", "dev-admin-" + "token-12345"},
		"key ending in digits":      {".env", "API_KEY=%s\n", "acmeinternal" + "service2024"},
		"name ending in admin":      {".env", "PASSWORD_ADMIN=%s\n", "Hunter" + "22x"},
		"name ending in email":      {".env", "PASSWORD_EMAIL=%s\n", "Hunter" + "22x"},
		"name ending in account":    {".env", "TOKEN_SERVICE_ACCOUNT=%s\n", "Xk7" + "pQz29a"},
		"user and password":         {".env", "A=1\nNEO4J_AUTH=neo4j/%s\n", "Winter" + "2024"},
		"user, then password":       {".env", "A=1\nBASIC_AUTH=admin:%s\n", "Winter" + "2024"},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			write(t, strings.Replace(test.content, "%s", test.value, 1), folder, test.file)
			text := "I logged in as `me` with `" + test.value + "` and it works."
			if got := clean(t, folder, text); strings.Contains(got, test.value) {
				t.Errorf("%s: %q\n leaks in %q", test.file, test.content, got)
			}
		})
	}
}

func TestEscapedValuesOfBlockedFiles(t *testing.T) {
	for name, test := range map[string]struct{ file, content, value string }{
		"dollar in env": {".env", "DB_PASSWORD=\"Xk7" + `\$pQz\$2"` + "\n", "Xk7" + "$pQz$2"},
		"xml entity":    {".m2/settings.xml", "<password>Xk7" + "&amp;pQz2</password>", "Xk7" + "&pQz2"},
		"address":       {".env", "DATABASE_URL=postgres://me:Xk7" + "%40pQz%212@db/app\n", "Xk7" + "@pQz!2"},
		"yaml quote":    {"secrets.yaml", "password: 'Xk7" + "''pQz2'\n", "Xk7" + "'pQz2"},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			write(t, test.content, folder, test.file)
			if got := clean(t, folder, "I logged in with `"+test.value+"`."); strings.Contains(got, test.value) {
				t.Errorf("%s: %q\n leaks in %q", test.file, test.content, got)
			}
		})
	}
}

// A repository can hold files that were written to hang the program.
func TestAHostileProjectIsFast(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T, folder string){
		"stars at each level": func(t *testing.T, folder string) {
			write(t, strings.Repeat("**/*/", 40)+"zzz\n", folder, ProjectFile)
			write(t, "", folder, strings.Repeat("a/", 60), "b")
		},
		"values everywhere": func(t *testing.T, folder string) {
			var b strings.Builder
			for i := range 1000 {
				b.WriteString(strings.Repeat("key ", 250) + fmt.Sprint(i) + "\n")
			}
			write(t, b.String(), folder, "secrets.json")
		},
		"link to the whole disk": func(t *testing.T, folder string) {
			if err := os.Symlink("/", filepath.Join(folder, ".env")); err != nil {
				t.Skip(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			prepare(t, folder)
			start := time.Now()
			_, err := Clean(t.Context(), folder, strings.Repeat("-----BEGIN "+"PRIVATE KEY-----\n", 5000)+strings.Repeat("token=abc&", 4000)+strings.Repeat("token=a1b", 4000))
			if took := time.Since(start); took > timeLimit {
				t.Errorf("%v after %v", err, took)
			}
		})
	}
}

func TestAPasswordWithSignsInACommand(t *testing.T) {
	folder := t.TempDir()
	write(t, "A=1\nDB_PASSWORD='Xk7"+"$p&z@2!'\n", folder, ".env")
	for _, text := range []string{`Xk7$p&z@2!`, `Xk7\$p&z@2!`, `Xk7$$p&z@2!`, `Xk7%24p%26z%402!`, `Xk7%24p%26z%402%21`, `Xk7$p&amp;z@2!`} {
		if got := clean(t, folder, "Use `"+text+"` here."); got != "Use `"+Marker+"` here." {
			t.Errorf("%s became %q", text, got)
		}
	}
}

// Chinese and Japanese put no space between two words, and Korean adds its particles.
func TestAValueInALanguageWithoutSpaces(t *testing.T) {
	folder := t.TempDir()
	write(t, "DB_PASS=hunter22\nOTHER_PASS=пароль2024\n", folder, ".env")
	for text, want := range map[string]string{
		"密码是hunter22。":       "密码是" + Marker + "。",
		"パスワードはhunter22です。":  "パスワードは" + Marker + "です。",
		"비밀번호는 hunter22입니다.": "비밀번호는 " + Marker + "입니다.",
		"Это пароль2024.":    "Это " + Marker + ".",
		"éhunter22é":         "éhunter22é",
	} {
		if got := clean(t, folder, text); got != want {
			t.Errorf("%q became %q, want %q", text, got, want)
		}
	}
}

// Code, logs and addresses write some characters with letters.
func TestAValueAfterAnEscapedCharacter(t *testing.T) {
	folder := t.TempDir()
	write(t, "DB_PASS=hunter22\n", folder, ".env")
	for _, text := range []string{
		`printf 'admin\nhunter22\n' | login`, `{"stdin":"user\thunter22"}`, `"\u003dhunter22"`, `"\x3dhunter22"`, "/login%3Fuser%3Dhunter22%26a", "mysql -phunter22",
	} {
		if got, want := clean(t, folder, text), strings.Replace(text, "hunter22", Marker, 1); got != want {
			t.Errorf("%q became %q, want %q", text, got, want)
		}
	}
}

func TestAPasswordInsideAQuotedValue(t *testing.T) {
	folder := t.TempDir()
	for _, text := range []string{
		`DB_CREDENTIALS="host=db user=app password=hunter2x sslmode=require"`,
		`The token is "expired, set password: hunter2x and retry"`,
		"secret: 'a password=hunter2x b' and token: \"c password=hunter2x d\"",
	} {
		if got, want := clean(t, folder, text), strings.ReplaceAll(text, "hunter2x", Marker); got != want {
			t.Errorf("%q became %q, want %q", text, got, want)
		}
	}
}

func TestAPasswordThatLooksLikeCode(t *testing.T) {
	folder := t.TempDir()
	for _, text := range []string{
		"DB_PASSWORD=Hunter.Two2", "DB_PASSWORD=Blue.Sky!2024", `password = "Blue.Sky2024!"`, `password: "Summer.2024!"`, `{"password": "J.Smith#2024"}`,
		"DB_PASSWORD=Blue.Sky2024$", `"password": "Blue.Sky2024?"`, `"password": "Blue.Sky$2024&"`,
	} {
		if got := clean(t, folder, text); !strings.Contains(got, Marker) {
			t.Errorf("%q did not change", text)
		}
	}
	for _, text := range []string{
		"DB_PASSWORD=config.password", "password: user.password2", `"password": "form.password.label"`, "PASSWORD=os.getenv(name)",
		`"password": "validation.min10"`, `password: "auth.errors.http404"`, "password = 'bcrypt.sha256'", "PASSWORD=cfg.PASS_V12", `"password": "Sha256"`, `"password": "user?.password2"`,
	} {
		if got := clean(t, folder, text); got != text {
			t.Errorf("%q became %q", text, got)
		}
	}
}

func TestAValueOnTheLineAfterItsName(t *testing.T) {
	for file, content := range map[string]string{
		"prod.tfvars":      "db_password = <<EOT\nhunter22\nEOT\n",
		".m2/settings.xml": "<password>\n  hunter22\n</password>\n",
	} {
		folder := t.TempDir()
		write(t, content, folder, file)
		if got := clean(t, folder, "It is hunter22."); got != "It is "+Marker+"." {
			t.Errorf("with %q: %q", content, got)
		}
	}
}

func TestABlockedFileThatEndsWithAName(t *testing.T) {
	for _, end := range []string{"API_KEY", "API_KEY ", "API_KEY\t", "API_KEY =", "API_KEY = "} {
		folder := t.TempDir()
		write(t, "DB_PASS=hunter22\n"+end, folder, ".env")
		if got := clean(t, folder, "It is hunter22."); got != "It is "+Marker+"." {
			t.Errorf("with %q at the end: %q", end, got)
		}
	}
}
