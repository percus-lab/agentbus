package chatcompletions

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/staysup/agentbus/event"
)

// Not every vendor numbers the calls of a streamed reply as OpenAI does (see
// streamedCalls). The record and the replayed message hold every call the reply
// made. The deltas are written, not captured from a vendor.
func TestStreamedCallsStayApart(t *testing.T) {
	const (
		ls  = `{"id":"call_1","type":"function","function":{"name":"bash","arguments":"{\"command\":\"ls\"}"}}`
		cat = `{"id":"call_2","type":"function","function":{"name":"read","arguments":"{\"path\":\"a.txt\"}"}}`
	)
	at := func(index int, call string) string {
		return fmt.Sprintf(`{"index":%d,%s`, index, call[1:])
	}
	noID := func(call string) string { return `{"id":"",` + call[len(`{"id":"call_1",`):] }
	two := []string{ls, cat}
	for _, tc := range []struct {
		name   string
		chunks []string // each a delta's tool_calls list
		want   []string // the calls, as a whole reply holds them
	}{
		{"numbered, in one chunk", []string{at(0, ls) + "," + at(1, cat)}, two},
		{"numbered, the second first", []string{at(1, cat), at(0, ls)}, two},
		{"no index, a chunk each", []string{ls, cat}, two},
		{"no index, in one chunk", []string{ls + "," + cat}, two},
		{"every index 0", []string{at(0, ls), at(0, cat)}, two},
		{"no index and no id", []string{noID(ls), noID(cat)}, []string{noID(ls), noID(cat)}},
		{"no index, arguments in pieces", []string{
			`{"id":"call_1","type":"function","function":{"name":"bash","arguments":"{\"command\":"}}`,
			`{"function":{"arguments":"\"ls\"}"}}`,
			`{"id":"call_2","type":"function","function":{"name":"read","arguments":""}}`,
			`{"id":"call_2","function":{"arguments":"{\"path\":\"a.txt\"}"}}`,
		}, two},
		{"every index 0, pieces of two calls in turn", []string{
			`{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":"{\"command\":"}}`,
			at(0, cat),
			`{"index":0,"id":"call_1","function":{"arguments":"\"ls\"}"}}`,
		}, two},
		{"numbered, pieces of two calls in turn", []string{
			`{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":"{\"command\":"}}`,
			`{"index":1,"id":"call_2","type":"function","function":{"name":"read","arguments":"{\"path\":"}}`,
			`{"index":0,"function":{"arguments":"\"ls\"}"}}`,
			`{"index":1,"function":{"arguments":"\"a.txt\"}"}}`,
		}, two},
		{"the same function twice, no index and no id", []string{noID(ls), noID(ls)}, []string{noID(ls), noID(ls)}},
		{"the same function twice at index 0", []string{at(0, ls), at(0, `{"id":"call_2",`+ls[len(`{"id":"call_1",`):])},
			[]string{ls, `{"id":"call_2",` + ls[len(`{"id":"call_1",`):]}},
		{"the same function twice, no arguments yet", []string{
			`{"id":"call_1","type":"function","function":{"name":"bash","arguments":""}}`,
			`{"id":"call_2","type":"function","function":{"name":"bash","arguments":""}}`,
		}, []string{
			`{"id":"call_1","type":"function","function":{"name":"bash","arguments":""}}`,
			`{"id":"call_2","type":"function","function":{"name":"bash","arguments":""}}`,
		}},
		{"the same function twice at index 0, no arguments yet", []string{
			`{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":""}}`,
			`{"index":0,"id":"call_2","type":"function","function":{"name":"bash","arguments":""}}`,
		}, []string{
			`{"id":"call_1","type":"function","function":{"name":"bash","arguments":""}}`,
			`{"id":"call_2","type":"function","function":{"name":"bash","arguments":""}}`,
		}},
		{"at index 0, a call with no arguments yet and one under another id", []string{
			`{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":""}}`,
			`{"index":0,"id":"call_2","type":"function","function":{"name":"bash","arguments":"{\"command\":\"ls\"}"}}`,
		}, []string{
			`{"id":"call_1","type":"function","function":{"name":"bash","arguments":""}}`,
			`{"id":"call_2","type":"function","function":{"name":"bash","arguments":"{\"command\":\"ls\"}"}}`,
		}},
		// One call, though its id changes: only a delta that names a function
		// starts a call.
		{"a new id on each piece", []string{
			`{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":"{\"command\":"}}`,
			`{"index":0,"id":"call_9","function":{"arguments":"\"ls\"}"}}`,
		}, []string{ls}},
		{"a new id and the name again before the call is whole", []string{
			`{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":"{\"command\":"}}`,
			`{"index":0,"id":"call_9","type":"function","function":{"name":"bash","arguments":"\"ls\"}"}}`,
		}, []string{ls}},
		{"the id and the name on each piece", []string{
			`{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":"{\"command\":"}}`,
			`{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":"\"ls\"}"}}`,
		}, []string{ls}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stream strings.Builder
			for _, c := range tc.chunks {
				fmt.Fprintf(&stream, "data: {\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[%s]}}]}\n\n", c)
			}
			stream.WriteString("data: {\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n")

			var got []string
			for _, e := range reply(t, 200, "text/event-stream", []byte(stream.String())) {
				if e.Kind == event.ToolRequested {
					got = append(got, strings.TrimSpace(fmt.Sprintf("%s %s %s %s", e.ToolID, e.ToolName, e.ToolInput, e.Error)))
				}
			}
			var want []string
			for _, w := range tc.want {
				var c toolCall
				if err := json.Unmarshal([]byte(w), &c); err != nil {
					t.Fatal(err)
				}
				input := c.Function.Arguments
				if input == "" {
					input = "null" // a call with no arguments is recorded with none
				}
				want = append(want, strings.TrimSpace(fmt.Sprintf("%s %s %s", c.ID, c.Function.Name, input)))
			}
			if g, w := strings.Join(got, "\n"), strings.Join(want, "\n"); g != w {
				t.Errorf("recorded calls:\n%s\nwant:\n%s", g, w)
			}

			msg, _, err := Adapter{}.Build(200, "text/event-stream", []byte(stream.String()))
			if err != nil {
				t.Fatal(err)
			}
			if w := `{"role":"assistant","content":"","tool_calls":[` + strings.Join(tc.want, ",") + `]}`; string(msg) != w {
				t.Errorf("replayed message:\n%s\nwant:\n%s", msg, w)
			}
		})
	}
}
