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

func TestEveryTypeSurvivesARoundTrip(t *testing.T) {
	bodies := []Body{
		Status{},
		Status{Session: &Session{Repository: "payments"}},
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
	question := func(body string) string {
		return `{"version":1,"type":"question","id":"` + id + `","body":` + body + `}`
	}

	tests := map[string]struct {
		data    string
		code    Code
		replies bool
	}{
		"empty":                  {``, CodeInvalid, false},
		"not JSON":               {`hello`, CodeInvalid, false},
		"null":                   {`null`, CodeInvalid, false},
		"cut":                    {`{"version":1,"type":"hello"`, CodeInvalid, false},
		"two messages":           {hello(`"version":1,"type":"hello","id":"`+id+`"`) + `{}`, CodeInvalid, false},
		"field given twice":      {hello(`"version":1,"version":1,"type":"hello","id":"` + id + `"`), CodeInvalid, false},
		"invalid UTF-8":          {question("{\"text\":\"\xff\"}"), CodeInvalid, false},
		"too large":              {strings.Repeat(" ", MaxSize+1), CodeTooLarge, false},
		"no ID":                  {hello(`"version":1,"type":"hello"`), CodeInvalid, false},
		"ID of zeros":            {hello(`"version":1,"type":"hello","id":"00000000-0000-0000-0000-000000000000"`), CodeInvalid, false},
		"ID that is not a UUID":  {hello(`"version":1,"type":"hello","id":"42"`), CodeInvalid, false},
		"no version":             {hello(`"type":"hello","id":"` + id + `"`), CodeInvalid, true},
		"newer version":          {hello(`"version":2,"type":"hello","id":"` + id + `"`), CodeUnsupportedVersion, true},
		"newer version and type": {hello(`"version":2,"type":"dance","id":"` + id + `"`), CodeUnsupportedVersion, true},
		"no type":                {hello(`"version":1,"id":"` + id + `"`), CodeUnknownType, true},
		"unknown type":           {hello(`"version":1,"type":"dance","id":"` + id + `"`), CodeUnknownType, true},
		"type in capitals":       {hello(`"version":1,"type":"Hello","id":"` + id + `"`), CodeUnknownType, true},
		"no body":                {`{"version":1,"type":"status","id":"` + id + `"}`, CodeInvalid, true},
		"null body":              {`{"version":1,"type":"status","id":"` + id + `","body":null}`, CodeInvalid, true},
		"list as body":           {question(`[]`), CodeInvalid, true},
		"number as text":         {question(`{"thread":"` + id + `","teammate":"bob","text":7}`), CodeInvalid, true},
		"blank text":             {question(`{"thread":"` + id + `","teammate":"bob","text":" \n"}`), CodeInvalid, true},
		"null character":         {question(`{"thread":"` + id + `","teammate":"bob","text":"a\u0000b"}`), CodeInvalid, true},
		"null character in an optional field": {
			`{"version":1,"type":"status","id":"` + id + `","body":{"session":{"repository":"a","task":"\u0000"}}}`, CodeInvalid, true,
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

func TestDecodeIgnoresUnknownFields(t *testing.T) {
	data := `{"version":1,"type":"hello","id":"` + id + `","later":true,"body":{"build":"1.2.3","later":[1]}}`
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
		`{"version":1,"type":"error"}`,
		`{"version":1,"type":"error","id":"` + id + `"}`,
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
		"missing field":  New(Question{Thread: thread, Teammate: "bob"}),
		"null character": New(Question{Thread: thread, Teammate: "bob", Text: "a\x00b"}),
		"invalid UTF-8":  New(Question{Thread: thread, Teammate: "bob", Text: "\xff"}),
		"too large":      New(Question{Thread: thread, Teammate: "bob", Text: strings.Repeat("a", MaxSize)}),
	}
	for name, message := range tests {
		t.Run(name, func(t *testing.T) {
			if data, err := Encode(message); err == nil {
				t.Errorf("Encode() = %.80s, want an error", data)
			}
		})
	}
}

func TestMaxSizeIsAccepted(t *testing.T) {
	question := Question{Thread: uuid.NewV7(), Teammate: "bob", Text: "a"}
	data, err := Encode(New(question))
	if err != nil {
		t.Fatal(err)
	}
	question.Text = strings.Repeat("a", MaxSize-len(data)+1)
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
	f.Add([]byte(`{"version":2,"type":"hello"}`))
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
