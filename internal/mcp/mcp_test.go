package mcp

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/forgeprint/forgelore/internal/measure"
	"github.com/forgeprint/forgelore/internal/record"
	"github.com/forgeprint/forgelore/internal/store"
)

const modernMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`

// session drives a server over a scripted set of lines and returns the
// replies, the way a client would.
func session(t *testing.T, s *Server, lines ...string) []map[string]any {
	t.Helper()
	var out strings.Builder
	if err := s.Serve(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatalf("serve: %v", err)
	}
	var replies []map[string]any
	scanner := bufio.NewScanner(strings.NewReader(out.String()))
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &m); err != nil {
			t.Fatalf("the server wrote a line that is not JSON: %v\n%s", err, scanner.Text())
		}
		replies = append(replies, m)
	}
	return replies
}

// newServer returns a server over a store holding one fix.
func newServer(t *testing.T) (*Server, *record.Record) {
	t.Helper()
	root := filepath.Join(t.TempDir(), ".forgelore")
	st := store.New(root)
	if err := st.Init(); err != nil {
		t.Fatal(err)
	}
	id, err := record.NewULID()
	if err != nil {
		t.Fatal(err)
	}
	r := &record.Record{
		Schema: record.CurrentSchema, ID: id, Type: record.TypeFix,
		Scope: record.ScopeTeam, Title: "greet lives in internal/greeter; import it",
		Created: time.Now().UTC().Truncate(time.Second), Source: record.SourceUser,
		Fingerprint: "cd023fb609411574", Body: "the body",
	}
	if _, err := st.Put(r); err != nil {
		t.Fatal(err)
	}
	return New(st, "test"), r
}

func result(t *testing.T, reply map[string]any) map[string]any {
	t.Helper()
	if e, ok := reply["error"]; ok {
		t.Fatalf("expected a result, got error %v", e)
	}
	res, ok := reply["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result in %v", reply)
	}
	return res
}

func rpcErrorOf(t *testing.T, reply map[string]any) (int, map[string]any) {
	t.Helper()
	e, ok := reply["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected an error, got %v", reply)
	}
	code, _ := e["code"].(float64)
	return int(code), e
}

func TestModernDiscover(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s, `{"jsonrpc":"2.0","id":"d1","method":"server/discover","params":{`+modernMeta+`}}`)
	if len(replies) != 1 {
		t.Fatalf("got %d replies", len(replies))
	}
	res := result(t, replies[0])

	if res["resultType"] != "complete" {
		t.Errorf("resultType = %v", res["resultType"])
	}
	versions, _ := res["supportedVersions"].([]any)
	if len(versions) != 2 || versions[0] != Modern {
		t.Errorf("supportedVersions = %v", versions)
	}
	meta, _ := res["_meta"].(map[string]any)
	if _, ok := meta[metaServerInfo]; !ok {
		t.Errorf("no server info in _meta: %v", res["_meta"])
	}

	// DiscoverResult is a CacheableResult, and both hints are required.
	// Codex CLI 0.174.0 asked twice for a result without them and then
	// dropped the server without a word (2026-12-06).
	if ttl, ok := res["ttlMs"].(float64); !ok || ttl < 0 {
		t.Errorf("ttlMs = %v, want a number of milliseconds", res["ttlMs"])
	}
	if scope := res["cacheScope"]; scope != "public" && scope != "private" {
		t.Errorf("cacheScope = %v, want public or private", scope)
	}
}

// TestIDsSurviveUnchanged: Claude Code sends a string id. A server that
// assumed numbers would answer requests nobody asked.
func TestIDsSurviveUnchanged(t *testing.T) {
	s, _ := newServer(t)
	for _, id := range []string{`"server-discover-probe-1"`, `7`} {
		replies := session(t, s, `{"jsonrpc":"2.0","id":`+id+`,"method":"server/discover","params":{`+modernMeta+`}}`)
		got, _ := json.Marshal(replies[0]["id"])
		if string(got) != id {
			t.Errorf("id %s came back as %s", id, got)
		}
	}
}

func TestModernToolsListAndCall(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+modernMeta+`}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{`+modernMeta+`,"name":"search","arguments":{"query":"greet"}}}`)

	list := result(t, replies[0])
	tools, _ := list["tools"].([]any)
	var names []string
	for _, tool := range tools {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	want := []string{"search", "get", "recall_error", "propose"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Errorf("tools = %v, want %v", names, want)
	}

	// A cache hint is only valid with a lifetime beside it; the real client
	// refuses the list otherwise.
	if _, ok := list["ttlMs"].(float64); !ok || list["cacheScope"] == nil {
		t.Errorf("tools/list is a CacheableResult; ttlMs = %v, cacheScope = %v",
			list["ttlMs"], list["cacheScope"])
	}

	call := result(t, replies[1])
	if call["isError"] != false {
		t.Errorf("isError = %v", call["isError"])
	}
	content, _ := call["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "greet lives in internal/greeter") {
		t.Errorf("search did not find the record: %s", text)
	}
}

// TestLegacySessionNeedsNoMeta: a handshake client sends no _meta on
// anything after initialize, and must still be served.
func TestLegacySession(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"probe","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)

	if len(replies) != 2 {
		t.Fatalf("got %d replies, want 2 (a notification is not answered)", len(replies))
	}
	init := result(t, replies[0])
	if init["protocolVersion"] != Legacy {
		t.Errorf("protocolVersion = %v", init["protocolVersion"])
	}
	// A legacy client predates both of these and should not meet them.
	if _, ok := init["resultType"]; ok {
		t.Error("resultType was sent to a legacy client")
	}
	if _, ok := result(t, replies[1])["_meta"]; ok {
		t.Error("_meta was sent to a legacy client")
	}
}

func TestLegacyClientIsOfferedAVersionItCanUse(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2024-01-01"}}`)
	if got := result(t, replies[0])["protocolVersion"]; got != Legacy {
		t.Errorf("protocolVersion = %v, want the newest legacy revision", got)
	}
}

func TestErrorPaths(t *testing.T) {
	cases := []struct {
		why  string
		line string
		code int
	}{
		{"not JSON", `{`, codeParse},
		{"not JSON-RPC", `{"id":1,"method":"tools/list"}`, codeInvalidRequest},
		{"unknown method", `{"jsonrpc":"2.0","id":1,"method":"nope","params":{` + modernMeta + `}}`, codeMethodNotFound},
		{"no protocol version and no handshake", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`, codeInvalidParams},
		{
			"no client capabilities",
			`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`,
			codeInvalidParams,
		},
		{
			"a version nobody speaks",
			`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"1900-01-01","io.modelcontextprotocol/clientCapabilities":{}}}}`,
			codeUnsupportedProtocolVersion,
		},
		{"unknown tool", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{` + modernMeta + `,"name":"nope"}}`, codeInvalidParams},
	}
	for _, c := range cases {
		s, _ := newServer(t)
		replies := session(t, s, c.line)
		if len(replies) != 1 {
			t.Errorf("%s: got %d replies", c.why, len(replies))
			continue
		}
		code, _ := rpcErrorOf(t, replies[0])
		if code != c.code {
			t.Errorf("%s: code = %d, want %d", c.why, code, c.code)
		}
	}
}

// TestUnsupportedVersionAdvertisesWhatIsSupported: a client has no way to
// retry without the list.
func TestUnsupportedVersionAdvertisesTheAlternatives(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"1900-01-01","io.modelcontextprotocol/clientCapabilities":{}}}}`)
	_, e := rpcErrorOf(t, replies[0])
	data, _ := e["data"].(map[string]any)
	supported, _ := data["supported"].([]any)
	if len(supported) != 2 {
		t.Errorf("supported = %v", data["supported"])
	}
	if data["requested"] != "1900-01-01" {
		t.Errorf("requested = %v", data["requested"])
	}
}

// TestNotificationsAreNeverAnswered: a reply to a notification is a protocol
// violation and confuses a client's id bookkeeping.
func TestNotificationsAreNeverAnswered(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`,
		`{"jsonrpc":"2.0","id":null,"method":"notifications/whatever"}`)
	if len(replies) != 0 {
		t.Errorf("got %d replies to notifications: %v", len(replies), replies)
	}
}

// TestStagedAccess: get only works with an id, and an id only comes from a
// search. There is no call that returns the store.
func TestGetNeedsAnID(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{`+modernMeta+`,"name":"get","arguments":{"id":"everything"}}}`)
	res := result(t, replies[0])
	if res["isError"] != true {
		t.Errorf("a bogus id was accepted: %v", res)
	}
}

func TestRecallErrorFindsAFixByFingerprint(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{`+modernMeta+`,"name":"recall_error","arguments":{"command":"go build ./...","output":"./main.go:5:14: undefined: greet"}}}`)
	res := result(t, replies[0])
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "greet lives in internal/greeter") {
		t.Errorf("the fix was not recalled:\n%s", text)
	}
}

// TestRecallErrorFindsAFixBehindAChain: the same widening the hook has
// (ADR-0034), because an agent that calls the tool passes the command it
// ran, and that command is as likely to be a chain here as there.
func TestRecallErrorFindsAFixBehindAChain(t *testing.T) {
	s, r := newServer(t)
	res := recallWith(t, s, `"command":"go build ./... 2>&1 | head -40; git status --short","output":"./main.go:5:14: undefined: greet"`)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "greet lives in internal/greeter") {
		t.Errorf("the fix was not recalled:\n%s", text)
	}
	l := ledgerOf(t, s)
	if len(l.Entries) != 1 || l.Entries[0].Event != "inject" || l.Entries[0].Fingerprint != r.Fingerprint {
		t.Errorf("entries = %+v, want one inject under the record's %s", l.Entries, r.Fingerprint)
	}
}

func TestRecallErrorOnNonsenseSaysSo(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{`+modernMeta+`,"name":"recall_error","arguments":{"output":"everything is fine"}}}`)
	res := result(t, replies[0])
	if res["isError"] != false {
		t.Errorf("unrecognised output was reported as a tool error: %v", res)
	}
}

// TestProposeRecordsNothing is the whole point of propose: it leaves a
// request for a person, not a memory.
func TestProposeRecordsNothing(t *testing.T) {
	s, _ := newServer(t)
	before, _, err := s.store.All()
	if err != nil {
		t.Fatal(err)
	}
	session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{`+modernMeta+`,"name":"propose","arguments":{"title":"Do the thing","fingerprint":"aaaabbbbccccdddd"}}}`)

	after, _, err := s.store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Errorf("propose wrote a record: %d then %d", len(before), len(after))
	}
}

func TestProposeNeedsATitle(t *testing.T) {
	s, _ := newServer(t)
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{`+modernMeta+`,"name":"propose","arguments":{"command":"go build"}}}`)
	if result(t, replies[0])["isError"] != true {
		t.Error("propose accepted a proposal with no title")
	}
}

// TestNothingButProtocolReachesStdout: the specification is explicit, and a
// stray line corrupts the stream for the rest of the session.
func TestEveryStdoutLineIsAMessage(t *testing.T) {
	s, _ := newServer(t)
	var out strings.Builder
	in := strings.Join([]string{
		`{`,
		`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{` + modernMeta + `}}`,
		``,
		`not json at all`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
	}, "\n") + "\n"
	if err := s.Serve(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("non-message on stdout: %q", line)
			continue
		}
		if m["jsonrpc"] != "2.0" {
			t.Errorf("line is not JSON-RPC: %q", line)
		}
		if strings.Contains(line, "\n") {
			t.Errorf("a message contains a newline: %q", line)
		}
	}
}

// TestCapturedClientTraffic replays what a real client sent. A reply shape
// that would stop it connecting fails here instead of at a connection.
func TestCapturedClientTraffic(t *testing.T) {
	const corpus = "../../testdata/mcp/claude-code/2.1.289"
	files, err := os.ReadDir(corpus)
	if err != nil {
		t.Fatalf("no captured traffic: %v", err)
	}

	for _, f := range files {
		if filepath.Ext(f.Name()) != ".jsonl" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(corpus, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")

		s, _ := newServer(t)
		replies := session(t, s, lines...)

		answered := 0
		for _, line := range lines {
			var m map[string]any
			if err := json.Unmarshal([]byte(line), &m); err != nil {
				t.Fatalf("%s: %v", f.Name(), err)
			}
			if _, ok := m["id"]; ok {
				answered++
			}
		}
		if len(replies) != answered {
			t.Errorf("%s: %d replies for %d requests", f.Name(), len(replies), answered)
		}
		for i, reply := range replies {
			if _, bad := reply["error"]; bad {
				t.Errorf("%s: reply %d is an error: %v", f.Name(), i, reply["error"])
			}
		}
		t.Logf("%-14s %d request(s) replayed", f.Name(), answered)
	}
}

// TestTheCommandChangesTheFingerprint is a trap worth a test rather than a
// comment: the tool a command names is part of the fingerprint, so recalling
// the same output without the command does not find a memory recorded with
// it. The tool description says so; this keeps it true.
func TestTheCommandChangesTheFingerprint(t *testing.T) {
	s, _ := newServer(t)
	const output = "./main.go:5:14: undefined: greet"

	call := func(args string) string {
		replies := session(t, s,
			`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{`+modernMeta+`,"name":"recall_error","arguments":{`+args+`}}}`)
		return result(t, replies[0])["content"].([]any)[0].(map[string]any)["text"].(string)
	}

	withCommand := call(`"output":"` + output + `","command":"go build ./..."`)
	if !strings.Contains(withCommand, "greet lives in internal/greeter") {
		t.Errorf("the fix was not found with the command:\n%s", withCommand)
	}
	withoutCommand := call(`"output":"` + output + `"`)
	if strings.Contains(withoutCommand, "greet lives in internal/greeter") {
		t.Errorf("the fingerprint ignored the command after all:\n%s", withoutCommand)
	}
}

// recallWith calls recall_error and returns the reply text.
func recallWith(t *testing.T, s *Server, args string) map[string]any {
	t.Helper()
	replies := session(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{`+modernMeta+`,"name":"recall_error","arguments":{`+args+`}}}`)
	return result(t, replies[0])
}

// ledgerOf reads what the server recorded.
func ledgerOf(t *testing.T, s *Server) *measure.Ledger {
	t.Helper()
	l, err := measure.Read(s.store.Root(),
		time.Now().UTC().AddDate(0, 0, -1), time.Now().UTC().AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// TestRecallThroughMCPIsMeasured closes the gap the trial protocol found:
// before this, a week of work through MCP produced an empty report and no
// way to tell why.
func TestRecallThroughMCPIsMeasured(t *testing.T) {
	s, _ := newServer(t)
	recallWith(t, s, `"command":"go build ./...","output":"./main.go:5:14: undefined: greet","session":"s1"`)

	l := ledgerOf(t, s)
	if len(l.Entries) != 1 {
		t.Fatalf("got %d ledger entries, want 1: %+v", len(l.Entries), l.Entries)
	}
	e := l.Entries[0]
	if e.Session != "s1" {
		t.Errorf("session = %q", e.Session)
	}
	if e.Event != measure.EventInject {
		t.Errorf("event = %q, want %q", e.Event, measure.EventInject)
	}
	if e.Bytes == 0 || e.EstTokens == 0 {
		t.Errorf("the injected hint was recorded as free: %+v", e)
	}
}

func TestRecallThroughMCPRecordsAMiss(t *testing.T) {
	s, _ := newServer(t)
	recallWith(t, s, `"output":"./main.go:1:1: undefined: nobodyKnowsThis","session":"s1"`)

	l := ledgerOf(t, s)
	if len(l.Entries) != 1 || l.Entries[0].Event != measure.EventMiss {
		t.Errorf("entries = %+v", l.Entries)
	}
	if l.Entries[0].Bytes != 0 {
		t.Errorf("a miss was charged %d bytes", l.Entries[0].Bytes)
	}
}

// TestMCPControlArmIsIndistinguishable: the arm has to be invisible on this
// path too, or a session that uses MCP contaminates the trial.
func TestMCPControlArmIsIndistinguishable(t *testing.T) {
	s, _ := newServer(t)
	if err := os.WriteFile(filepath.Join(s.store.Root(), "config.yaml"),
		[]byte("measure.ab.control_percent: 100\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := recallWith(t, s, `"command":"go build ./...","output":"./main.go:5:14: undefined: greet","session":"s1"`)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if strings.Contains(text, "greet lives in internal/greeter") {
		t.Errorf("the control arm was shown the hint:\n%s", text)
	}
	if !strings.Contains(text, "nothing recorded") {
		t.Errorf("the control arm does not look like a miss:\n%s", text)
	}

	// The ledger still has to know a match existed.
	l := ledgerOf(t, s)
	if len(l.Entries) != 1 || l.Entries[0].Event != measure.EventControl {
		t.Errorf("entries = %+v", l.Entries)
	}
}

// TestRecallWithoutASessionStillAnswers: the identifier is what makes the
// lookup countable, not what makes it work.
func TestRecallWithoutASessionStillAnswers(t *testing.T) {
	s, _ := newServer(t)
	res := recallWith(t, s, `"command":"go build ./...","output":"./main.go:5:14: undefined: greet"`)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "greet lives in internal/greeter") {
		t.Errorf("a lookup without a session returned nothing:\n%s", text)
	}

	// It is recorded, but unattributed, so the report counts the spending
	// and leaves it out of the per-session comparisons.
	l := ledgerOf(t, s)
	if len(l.Entries) != 1 || l.Entries[0].Session != "" {
		t.Errorf("entries = %+v", l.Entries)
	}
	if r := measure.Build(l, time.Now().UTC().AddDate(0, 0, -1), time.Now().UTC().AddDate(0, 0, 1)); r.Loops != nil {
		t.Errorf("an unattributed lookup produced a loop comparison: %+v", r.Loops)
	}
}

// TestTheLedgerCanBeTurnedOffForMCPToo
func TestMCPRespectsTheLedgerSwitch(t *testing.T) {
	s, _ := newServer(t)
	if err := os.WriteFile(filepath.Join(s.store.Root(), "config.yaml"),
		[]byte("measure.ledger: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	recallWith(t, s, `"output":"./main.go:5:14: undefined: greet","session":"s1"`)
	if l := ledgerOf(t, s); len(l.Entries) != 0 {
		t.Errorf("the ledger was written while switched off: %+v", l.Entries)
	}
}

// TestStructuredContentIsAnObject: the schema types CallToolResult's
// structuredContent as an object, and Cursor 2026.12.04 rejects anything
// else on the client side, so its model saw every answer as a failure
// (scripts/probe-mcp.sh cursor, 2026-12-12). Claude Code, Codex and Copilot
// had accepted the arrays search and recall_error used to return.
func TestStructuredContentIsAnObject(t *testing.T) {
	s, r := newServer(t)
	calls := map[string]string{
		"search":             `"name":"search","arguments":{"query":"greet"}`,
		"search, no match":   `"name":"search","arguments":{"query":"nothingmatchesthis"}`,
		"recall_error":       `"name":"recall_error","arguments":{"command":"go build ./...","output":"./main.go:5:14: undefined: greet"}`,
		"recall_error, none": `"name":"recall_error","arguments":{"output":"all good"}`,
		"get":                `"name":"get","arguments":{"id":"` + r.ID + `"}`,
		"propose":            `"name":"propose","arguments":{"title":"A proposal"}`,
	}
	for name, call := range calls {
		replies := session(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{`+modernMeta+`,`+call+`}}`)
		res := result(t, replies[0])
		sc, present := res["structuredContent"]
		if !present {
			continue
		}
		if _, ok := sc.(map[string]any); !ok {
			t.Errorf("%s: structuredContent is %T, want an object", name, sc)
		}
	}
}
