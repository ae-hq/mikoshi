package protocol

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"strings"
	"testing"
	"uuid"
)

const id = "0197a3c2-7b1e-7c4d-9a52-3f6e8d1b2c4a"

var team = uuid.MustParse(id)

func TestEveryTypeSurvivesARoundTrip(t *testing.T) {
	bodies := []Body{
		Status{Team: team},
		Status{Team: team, Session: &Session{Repository: "payments"}},
		Question{Team: team, Thread: uuid.MustParse(id), Teammate: "bob", Parts: []Part{{Text: "Why?"}, {Text: "Since when?"}}},
		Update{Question: uuid.MustParse(id), State: StateWorking},
		Update{Question: uuid.MustParse(id), State: StateWorking, Parts: []Part{{Text: "Reading the code"}}},
		Update{Question: uuid.MustParse(id), State: StateCanceled},
		Error{Code: "a_code_from_the_future", Message: "é <b> \u2028 🚀 \"quoted\"\n"},
	}
	for _, definition := range Definitions() {
		bodies = append(bodies, definition.Example)
	}
	for _, body := range bodies {
		t.Run(string(body.Type()), func(t *testing.T) {
			sent := New(body)
			data, err := Encode(sent)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, sent) {
				t.Errorf("got %+v, want %+v", got, sent)
			}
		})
	}
}

func TestDecodeRefusesInvalidMessages(t *testing.T) {
	hello := func(fields string) string { return `{` + fields + `,"body":{"build":"1.2.3"}}` }
	message := func(kind, body string) string {
		return `{"version":3,"type":"` + kind + `","id":"` + id + `","body":` + body + `}`
	}
	question := func(body string) string { return message("question", body) }
	parts := func(parts string) string {
		return question(`{"team":"` + id + `","thread":"` + id + `","teammate":"bob","parts":` + parts + `}`)
	}
	update := func(fields string) string { return message("update", `{"question":"`+id+`",`+fields+`}`) }

	tests := map[string]struct {
		data    string
		code    Code
		replies bool
	}{
		"empty":                  {``, CodeInvalid, false},
		"not JSON":               {`hello`, CodeInvalid, false},
		"null":                   {`null`, CodeInvalid, false},
		"cut":                    {`{"version":3,"type":"hello"`, CodeInvalid, false},
		"two messages":           {hello(`"version":3,"type":"hello","id":"`+id+`"`) + `{}`, CodeInvalid, false},
		"field given twice":      {hello(`"version":3,"version":3,"type":"hello","id":"` + id + `"`), CodeInvalid, false},
		"invalid UTF-8":          {question("{\"teammate\":\"\xff\"}"), CodeInvalid, false},
		"too large":              {strings.Repeat(" ", MaxSize+1), CodeTooLarge, false},
		"no ID":                  {hello(`"version":3,"type":"hello"`), CodeInvalid, false},
		"ID of zeros":            {hello(`"version":3,"type":"hello","id":"00000000-0000-0000-0000-000000000000"`), CodeInvalid, false},
		"ID that is not a UUID":  {hello(`"version":3,"type":"hello","id":"42"`), CodeInvalid, false},
		"no version":             {hello(`"type":"hello","id":"` + id + `"`), CodeInvalid, true},
		"older version":          {hello(`"version":1,"type":"hello","id":"` + id + `"`), CodeUnsupportedVersion, true},
		"newer version":          {hello(`"version":4,"type":"hello","id":"` + id + `"`), CodeUnsupportedVersion, true},
		"newer version and type": {hello(`"version":4,"type":"dance","id":"` + id + `"`), CodeUnsupportedVersion, true},
		"no type":                {hello(`"version":3,"id":"` + id + `"`), CodeUnknownType, true},
		"unknown type":           {hello(`"version":3,"type":"dance","id":"` + id + `"`), CodeUnknownType, true},
		"type in capitals":       {hello(`"version":3,"type":"Hello","id":"` + id + `"`), CodeUnknownType, true},
		"no body":                {`{"version":3,"type":"status","id":"` + id + `"}`, CodeInvalid, true},
		"null body":              {`{"version":3,"type":"status","id":"` + id + `","body":null}`, CodeInvalid, true},
		"list as body":           {question(`[]`), CodeInvalid, true},
		"question of no team":    {question(`{"thread":"` + id + `","teammate":"bob","parts":[{"text":"a"}]}`), CodeInvalid, true},
		"status of no team":      {message("status", `{}`), CodeInvalid, true},
		"text instead of parts":  {parts(`{"text":"a"}`), CodeInvalid, true},
		"null parts":             {parts(`null`), CodeInvalid, true},
		"no part":                {parts(`[]`), CodeInvalid, true},
		"text as a part":         {parts(`["a"]`), CodeInvalid, true},
		"number as text":         {parts(`[{"text":7}]`), CodeInvalid, true},
		"blank text":             {parts(`[{"text":"a"},{"text":" \n"}]`), CodeInvalid, true},
		"null character":         {parts(`[{"text":"a\u0000b"}]`), CodeInvalid, true},
		"empty part":             {parts(`[{}]`), CodeUnsupportedPart, true},
		"null part":              {parts(`[null]`), CodeUnsupportedPart, true},
		"null text":              {parts(`[{"text":null}]`), CodeUnsupportedPart, true},
		"file":                   {parts(`[{"text":"a"},{"raw":"aGk=","filename":"a.txt"}]`), CodeUnsupportedPart, true},
		"link":                   {parts(`[{"url":"https://example.com"}]`), CodeUnsupportedPart, true},
		"huge number":            {parts(`[{"data":1e999}]`), CodeUnsupportedPart, true},
		"text in capitals":       {parts(`[{"Text":"a"}]`), CodeUnsupportedPart, true},
		"text given twice":       {parts(`[{"text":"a","text":"b"}]`), CodeInvalid, false},
		"answer of version 1":    {`{"version":1,"type":"answer","id":"` + id + `","body":{"replyTo":"` + id + `","text":"a"}}`, CodeUnsupportedVersion, true},
		"data":                   {parts(`[{"data":{"a":1}}]`), CodeUnsupportedPart, true},
		"kind from the future":   {parts(`[{"video":"a"}]`), CodeUnsupportedPart, true},
		"text and file":          {parts(`[{"text":"a","raw":"aGk="}]`), CodeUnsupportedPart, true},
		"detail of no question":  {message("detail", `{"parts":[{"text":"a"}]}`), CodeInvalid, true},
		"detail without parts":   {message("detail", `{"question":"`+id+`"}`), CodeInvalid, true},
		"update of no question":  {message("update", `{"state":"working"}`), CodeInvalid, true},
		"update without a state": {update(`"parts":[{"text":"a"}]`), CodeInvalid, true},
		"unknown state":          {update(`"state":"dancing","parts":[{"text":"a"}]`), CodeInvalid, true},
		"state in capitals":      {update(`"state":"TASK_STATE_WORKING"`), CodeInvalid, true},
		"update to submitted":    {update(`"state":"submitted","parts":[{"text":"a"}]`), CodeInvalid, true},
		"blank progress":         {update(`"state":"working","parts":[{"text":""}]`), CodeInvalid, true},
		"cancel with a file":     {update(`"state":"canceled","parts":[{"raw":"aGk="}]`), CodeUnsupportedPart, true},
		"null character in an optional field": {
			`{"version":3,"type":"status","id":"` + id + `","body":{"team":"` + id + `","session":{"repository":"a","task":"\u0000"}}}`, CodeInvalid, true,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Decode([]byte(test.data))
			var refusal Error
			if !errors.As(err, &refusal) {
				t.Fatalf("Decode() = %v, want an Error", err)
			}
			if refusal.Code != test.code {
				t.Errorf("code = %q, want %q (%s)", refusal.Code, test.code, refusal.Message)
			}
			if replies := refusal.ReplyTo == uuid.MustParse(id); replies != test.replies {
				t.Errorf("replyTo = %s, want the ID of the message: %t", refusal.ReplyTo, test.replies)
			}
			if _, err := Encode(New(refusal)); err != nil {
				t.Errorf("the refusal cannot be sent back: %v", err)
			}
		})
	}
}

// The docs say which fields are required by reading their tags. This checks that
// the validation agrees.
func TestRequiredFieldsMatchTheirTags(t *testing.T) {
	for _, definition := range Definitions() {
		data, err := json.Marshal(definition.Example)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		if err := json.Unmarshal(data, &body); err != nil {
			t.Fatal(err)
		}
		checkFields(t, definition, reflect.TypeOf(definition.Example), body, body)
	}
}

func checkFields(t *testing.T, definition Definition, fields reflect.Type, object, body map[string]any) {
	t.Helper()
	for i := range fields.NumField() {
		field := fields.Field(i)
		name, options, _ := strings.Cut(field.Tag.Get("json"), ",")
		if field.Tag.Get("doc") == "" {
			t.Errorf("%s: %s has no doc tag", definition.Type, name)
		}
		value, ok := object[name]
		if !ok {
			t.Fatalf("%s: the example has no %s", definition.Type, name)
		}
		if nested, ok := value.(map[string]any); ok {
			checkFields(t, definition, field.Type.Elem(), nested, body)
		}
		if list, ok := value.([]any); ok {
			checkFields(t, definition, field.Type.Elem(), list[0].(map[string]any), body)
		}
		if definition.Type == TypeUpdate && name == "parts" {
			continue // It depends on the state. TestAnUpdateSaysWhy checks it.
		}

		delete(object, name)
		data, err := json.Marshal(map[string]any{"version": Version, "type": definition.Type, "id": id, "body": body})
		if err != nil {
			t.Fatal(err)
		}
		object[name] = value

		_, err = Decode(data)
		if optional := options == "omitzero"; optional != (err == nil) {
			t.Errorf("%s without %s: Decode() = %v, but optional is %t", definition.Type, name, err, optional)
		}
	}
}

// Only these two states speak for themselves.
func TestAnUpdateSaysWhy(t *testing.T) {
	for _, description := range States() {
		if description.State == StateSubmitted {
			continue // No update can say it.
		}
		update := Update{Question: uuid.MustParse(id), State: description.State}
		alone := description.State == StateWorking || description.State == StateCanceled
		if _, err := Encode(New(update)); alone != (err == nil) {
			t.Errorf("%s without parts: Encode() = %v, want success: %t", update.State, err, alone)
		}
		update.Parts = []Part{{Text: "a"}}
		if _, err := Encode(New(update)); err != nil {
			t.Errorf("%s with parts: %v", update.State, err)
		}
	}
}

func TestATextPartCanCarryMoreFields(t *testing.T) {
	data := `{"version":3,"type":"detail","id":"` + id + `","body":{"question":"` + id + `",` +
		`"parts":[{"text":"a","mediaType":"text/plain","metadata":{"b":1},"raw":null}]}}`
	got, err := Decode([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Detail{Question: uuid.MustParse(id), Parts: []Part{{Text: "a"}}}); !reflect.DeepEqual(got.Body, want) {
		t.Errorf("got %+v, want %+v", got.Body, want)
	}
}

func TestDecodeIgnoresUnknownFields(t *testing.T) {
	data := `{"version":3,"type":"hello","id":"` + id + `","later":true,"body":{"build":"1.2.3","later":[1]}}`
	got, err := Decode([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Hello{Build: "1.2.3"}); got.Body != want {
		t.Errorf("got %+v, want %+v", got.Body, want)
	}
}

func TestDecodeReadsAnErrorOfAnyVersion(t *testing.T) {
	data := `{"version":9,"type":"error","id":"` + id + `","body":{"code":"unsupported_version","message":"expected version 9, got 1"}}`
	got, err := Decode([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if refusal, ok := got.Body.(Error); !ok || refusal.Code != CodeUnsupportedVersion {
		t.Errorf("got %+v, want the error", got.Body)
	}
}

func TestDecodeNeverAnswersAnError(t *testing.T) {
	for _, data := range []string{
		`{"version":3,"type":"error"}`,
		`{"version":3,"type":"error","id":"` + id + `"}`,
		`{"version":9,"type":"error","id":"` + id + `","body":{"code":7}}`,
	} {
		if _, err := Decode([]byte(data)); !errors.Is(err, ErrUnreadableError) {
			t.Errorf("Decode(%s) = %v, want ErrUnreadableError", data, err)
		}
	}
}

func TestEncodeRefusesWhatDecodeWouldRefuse(t *testing.T) {
	thread := uuid.NewV7()
	tests := map[string]Message{
		"no ID":          {Body: Hello{Build: "1.2.3"}},
		"missing field":  New(Question{Team: team, Thread: thread, Teammate: "bob"}),
		"null character": New(Question{Team: team, Thread: thread, Teammate: "bob", Parts: []Part{{Text: "a\x00b"}}}),
		"invalid UTF-8":  New(Question{Team: team, Thread: thread, Teammate: "bob", Parts: []Part{{Text: "\xff"}}}),
		"too large":      New(Question{Team: team, Thread: thread, Teammate: "bob", Parts: []Part{{Text: strings.Repeat("a", MaxSize)}}}),
	}
	for name, message := range tests {
		t.Run(name, func(t *testing.T) {
			if data, err := Encode(message); err == nil {
				t.Errorf("Encode() = %.80s, want an error", data)
			}
		})
	}
}

// What one side refuses to send, the other refuses to read, and the opposite.
func TestEncodeAndDecodeAgree(t *testing.T) {
	question := uuid.MustParse(id)
	states := []State{"", "Working", "input-required", "auth_required", "TASK_STATE_COMPLETED"}
	for _, description := range States() {
		states = append(states, description.State)
	}
	for _, parts := range [][]Part{nil, {}, {{}}, {{Text: "a"}}, {{Text: "a"}, {Text: "\x00"}}, {{Text: "a"}, {Text: "\u00a0\u2003"}}} {
		bodies := []Body{
			Question{Team: team, Thread: question, Teammate: "bob", Parts: parts},
			Detail{Question: question, Parts: parts},
			Detail{Parts: parts},
		}
		for _, state := range states {
			bodies = append(bodies, Update{Question: question, State: state, Parts: parts})
		}
		for _, body := range bodies {
			data, err := json.Marshal(map[string]any{"version": Version, "type": body.Type(), "id": id, "body": body})
			if err != nil {
				t.Fatal(err)
			}
			_, encodeErr := Encode(New(body))
			got, decodeErr := Decode(data)
			if (encodeErr == nil) != (decodeErr == nil) {
				t.Errorf("%s: Encode() = %v, Decode() = %v, want both or none", data, encodeErr, decodeErr)
			}
			if decodeErr == nil && !reflect.DeepEqual(got.Body, body) {
				t.Errorf("got %+v, want %+v", got.Body, body)
			}
		}
	}
}

func TestMaxSizeIsAccepted(t *testing.T) {
	question := Question{Team: team, Thread: uuid.NewV7(), Teammate: "bob", Parts: []Part{{Text: "a"}}}
	data, err := Encode(New(question))
	if err != nil {
		t.Fatal(err)
	}
	question.Parts[0].Text = strings.Repeat("a", MaxSize-len(data)+1)
	if data, err = Encode(New(question)); err != nil {
		t.Fatal(err)
	}
	if len(data) != MaxSize {
		t.Fatalf("the message has %d bytes, want %d", len(data), MaxSize)
	}
	if _, err := Decode(data); err != nil {
		t.Error(err)
	}
}

func FuzzDecode(f *testing.F) {
	for _, definition := range Definitions() {
		data, err := Encode(New(definition.Example))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Add([]byte(`{"version":4,"type":"hello"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		message, err := Decode(data)
		if errors.Is(err, ErrUnreadableError) {
			return
		}
		if err != nil {
			var refusal Error
			if !errors.As(err, &refusal) {
				t.Fatalf("Decode() = %v, want an Error", err)
			}
			if _, err := Encode(New(refusal)); err != nil {
				t.Fatalf("the refusal cannot be sent back: %v", err)
			}
			return
		}
		again, err := Encode(message)
		if err != nil {
			t.Fatalf("a decoded message cannot be encoded: %v", err)
		}
		got, err := Decode(again)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, message) {
			t.Errorf("got %+v, want %+v", got, message)
		}
	})
}
