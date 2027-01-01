package email

import (
	"fmt"
	"html"
	"time"
)

// SignInCode writes the email that gives a code to someone who signs in to a host. The
// same email goes to an address without an account.
func SignInCode(to, code, host string, lifetime time.Duration) Email {
	half := len(code) / 2
	code = code[:half] + " " + code[half:]
	intro := fmt.Sprintf("Type this code to sign in to %s:", host)
	warning := fmt.Sprintf("It works for %d minutes, in the browser where you asked for it. Never give it to anyone. "+
		"If you did not ask for it, ignore this email.", int(lifetime.Minutes()))
	return Email{
		To:      to,
		Subject: "Your Mikoshi code: " + code,
		Text:    intro + "\n\n" + code + "\n\n" + warning + "\n",
		HTML: fmt.Sprintf(`<!doctype html>
<html lang="en">
<body style="margin:0;padding:32px 16px;background:#fff;color:#000;font:17px/1.4 Helvetica,Arial,sans-serif">
<p style="margin:0 0 24px">%s</p>
<p style="display:inline-block;margin:0 0 24px;padding:16px 24px;background:#000;color:#fff;font-size:40px;line-height:1">%s</p>
<p style="margin:0;max-width:480px">%s</p>
</body>
</html>
`, html.EscapeString(intro), code, warning),
	}
}
