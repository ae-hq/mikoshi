package privacy

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Marker is what replaces a secret.
const Marker = "[secret removed]"

// Clean returns a text without its secrets: the ones that have a known form, and the
// values of the blocked files in the project of a folder. After an error, the text must
// not leave the machine.
func Clean(ctx context.Context, folder, text string) (string, error) {
	if !utf8.ValidString(text) {
		return "", errors.New("the text is not in UTF-8")
	}
	values, err := blockedValues(ctx, folder)
	if err != nil {
		return "", fmt.Errorf("read the values of the blocked files: %w", err)
	}
	found := knownSecrets(text)
	// There can be many values, and nearly none is in the text.
	starts := map[string]bool{}
	for i := range len(text) - shortValue + 1 {
		starts[text[i:i+shortValue]] = true
	}
	for _, value := range values {
		if starts[string(value[:shortValue])] {
			found = append(found, value.find(text)...)
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return replace(text, found), nil
}

// span is a part of a text.
type span struct{ start, end int }

// replace puts one marker in place of the spans that touch each other.
func replace(text string, spans []span) string {
	slices.SortFunc(spans, func(a, b span) int { return a.start - b.start })
	var b strings.Builder
	end := 0
	for i, found := range spans {
		if i == 0 || found.start > end {
			b.WriteString(text[end:found.start])
			b.WriteString(Marker)
		}
		end = max(end, found.end)
	}
	b.WriteString(text[end:])
	return b.String()
}
