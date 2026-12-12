package agent

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/forgeprint/forgelore/internal/fingerprint"
)

// MappingVersion is the format this package understands. A mapping file
// carries its own number so that a file written for a later Forgelore is
// refused with a sentence rather than misread (K5, ADR-0011).
//
// Version 2 added output_has_diagnostic, which is the first failure test
// this package answers itself instead of reading out of the payload
// (ADR-0022).
const MappingVersion = 2

// diagnosticVersion is the first format version whose failure tests may ask
// the fingerprinter. A mapping that declares an earlier version and uses one
// anyway is refused: the number is what tells an older binary to stop, and a
// mapping that lies about it would be read with the test quietly ignored.
const diagnosticVersion = 2

// Mapping is one agent's hook format, as data.
//
// It is JSON and not the restricted YAML of ADR-0017: that dialect has no
// nested maps on purpose, and a mapping is nested by nature — an event holds
// field paths, which hold alternatives.
type Mapping struct {
	MappingVersion int    `json:"mapping_version"`
	Agent          string `json:"agent"`

	// VerifiedAgainst names the agent version whose real captured payloads
	// this mapping was tested against. Empty means nobody has checked it
	// against anything but documentation, and `doctor` says so.
	VerifiedAgainst string `json:"verified_against"`

	Common Common `json:"common"`

	// Distill is how to run this agent's own CLI to have it write a line
	// (ADR-0027). Absent for an agent with no non-interactive mode, and
	// then distillation simply does not happen.
	Distill  *Distill `json:"distill,omitempty"`
	Events   []Match  `json:"events"`
	Response Response `json:"response"`
}

// Response is how this agent wants context handed back.
//
// The shape differs more than the input does. Claude Code reads
// `hookSpecificOutput.additionalContext`; Copilot CLI reads
// `additionalContext` at the top level. Hard-coding either one would have
// meant a code change per agent, which is what K5 exists to prevent.
type Response struct {
	// ContextPath is where the text goes, as dotted keys. The object is
	// built from it.
	ContextPath string `json:"context_path"`

	// EventNamePath, when set, is where the agent's own event name is
	// echoed back. Claude Code requires it; nothing else seen so far does.
	EventNamePath string `json:"event_name_path,omitempty"`

	// NoticePath is where a message meant for the person goes, as opposed
	// to one meant for the model.
	//
	// Not every event can speak to the model. Claude Code documents
	// SessionEnd as observational: it "cannot add additionalContext", and
	// its only channel to the person is `systemMessage`. Text put in the
	// context path on such an event reaches nobody at all, which is what
	// used to happen to the line saying candidates were waiting.
	NoticePath string `json:"notice_path,omitempty"`
}

// Distill names the command that asks the agent for a sentence.
//
// It is data for the same reason every other agent detail is: a flag moves,
// and a flag moving must not need a new binary (K5). Forgelore holds no API
// key and starts nothing but the CLI the user already installed.
type Distill struct {
	// Command is the binary, found on PATH.
	Command string `json:"command"`

	// Args are its arguments. The string "{{instruction}}" is replaced by
	// what Forgelore is asking for.
	Args []string `json:"args"`

	// Material is where the text to work on goes: "stdin" (the documented
	// shape for Claude Code: `cat file | claude -p "query"`) or "arg",
	// appended after the arguments.
	Material string `json:"material,omitempty"`

	// TimeoutMS bounds the child. It is generous compared with a hook's
	// deadline because nothing waits for this one.
	TimeoutMS int `json:"timeout_ms,omitempty"`
}

// Common are the fields every payload of this agent carries.
type Common struct {
	// EventName is where the payload names its own event. It may be empty:
	// Copilot CLI sends no such field, and the event is known only from
	// which hook entry fired. The caller then supplies the name.
	EventName  Path `json:"event_name"`
	Session    Path `json:"session"`
	Cwd        Path `json:"cwd"`
	Scratchpad Path `json:"scratchpad"`

	// Transcript is where the payload names the file the agent writes about
	// the session, and TranscriptFormat names which parser understands it.
	//
	// The path is data; the parser is code. Claude Code, Cursor and Gemini
	// CLI all send a transcript path and none of the three writes the same
	// file, so an agent whose format nothing here can read leaves the
	// format empty and is left alone (ADR-0026).
	Transcript       Path   `json:"transcript,omitempty"`
	TranscriptFormat string `json:"transcript_format,omitempty"`
}

// Match turns one of the agent's events into a canonical one.
type Match struct {
	AgentEvent string `json:"agent_event"`
	Kind       Kind   `json:"kind"`

	// Tools limits the match to these tool names. Empty matches any.
	Tools []string `json:"tools,omitempty"`

	Tool    Path `json:"tool,omitempty"`
	Prompt  Path `json:"prompt,omitempty"`
	Summary Path `json:"summary,omitempty"`
	Command Path `json:"command,omitempty"`
	Output  Path `json:"output,omitempty"`

	// OutputSize is where an agent that kept a large output somewhere else
	// says how big the whole of it was. Claude Code sends the first 30,000
	// characters and the full size in tool_response.persistedOutputSize. An
	// older binary ignores the key and measures what it was sent, which is
	// less but not wrong, so this needs no new mapping_version.
	OutputSize Path `json:"output_size,omitempty"`

	// Failure decides whether a finished command failed. An agent that has
	// a dedicated failure event sets Always; one that reports the outcome
	// inside the payload needs a test.
	Failure Failure `json:"failure,omitempty"`

	// SkipWhen names a field that, when present and not false, means this
	// event is not worth acting on. Claude Code sets is_interrupt on a
	// command the user stopped; that is somebody pressing Ctrl-C, not an
	// error anyone wants remembered.
	SkipWhen Path `json:"skip_when,omitempty"`

	// Untrusted marks every event from this match as coming from outside
	// the project (ADR-0013).
	Untrusted bool `json:"untrusted,omitempty"`

	// Reply names which channel this event answers on: "notice" for the
	// person, anything else for the model. An agent decides this per event,
	// so it is data (K5).
	Reply string `json:"reply,omitempty"`
}

// Failure is how an agent says a command did not work.
type Failure struct {
	// Always: reaching this event is itself the failure.
	Always bool `json:"always,omitempty"`
	// OutputMatches: the output says so. The pattern is the uncertain part
	// of any mapping and the reason this is data.
	OutputMatches string `json:"output_matches,omitempty"`
	// FieldPresent: a field exists and is non-empty.
	FieldPresent Path `json:"field_present,omitempty"`

	// OutputHasDiagnostic: the output carries something the fingerprinter
	// recognises as an error.
	//
	// This is for an agent that reports a shell command's exit status only
	// through which event it sends, and then sends the success event for a
	// command whose status was masked — a build piped through `head` exits
	// zero. There is nothing in such a payload to read, so the question
	// becomes whether the output looks like a failure, and the only honest
	// answer to that is the one internal/fingerprint already gives.
	//
	// It costs the format its purely declarative character, and it means a
	// change to the fingerprinter changes what "failed" means for every
	// mapping that sets this. The alternative was a second copy of the
	// fingerprinter's patterns living in JSON, which would have covered
	// about half the error corpus and drifted (ADR-0022).
	OutputHasDiagnostic bool `json:"output_has_diagnostic,omitempty"`
}

// Path is where a value lives in the payload, as dotted keys.
//
// It is a list rather than one path because an agent can report the same
// thing in more than one shape — a tool result may be a plain string in one
// version and an object in the next — and a mapping that lists both keeps
// working across the change. The first path that resolves wins.
type Path []string

// UnmarshalJSON accepts a single string as well as a list, because a mapping
// with one path per field is the common case and should read like one.
func (p *Path) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*p = Path{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return fmt.Errorf("a field path must be a string or a list of strings")
	}
	*p = many
	return nil
}

// ParseMapping reads a mapping file.
func ParseMapping(data []byte) (*Mapping, error) {
	var m Mapping
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("agent: reading the mapping: %w", err)
	}
	switch {
	case m.MappingVersion == 0:
		return nil, fmt.Errorf("agent: the mapping has no mapping_version")
	case m.MappingVersion > MappingVersion:
		return nil, fmt.Errorf("agent: mapping version %d is newer than this build understands (%d)",
			m.MappingVersion, MappingVersion)
	case m.Agent == "":
		return nil, fmt.Errorf("agent: the mapping does not say which agent it is for")
	case len(m.Events) == 0:
		return nil, fmt.Errorf("agent: the mapping maps no events")
	case m.Response.ContextPath == "":
		return nil, fmt.Errorf("agent: the mapping does not say where context goes")
	}
	for i, ev := range m.Events {
		if ev.AgentEvent == "" {
			return nil, fmt.Errorf("agent: event %d has no agent_event", i)
		}
		switch ev.Kind {
		case SessionStarted, CommandFailed, CommandSucceeded, SessionEnded,
			PromptSubmitted, SessionCompacted:
		case "":
			return nil, fmt.Errorf("agent: %s has no kind", ev.AgentEvent)
		default:
			return nil, fmt.Errorf("agent: %s maps to unknown kind %q", ev.AgentEvent, ev.Kind)
		}
		if ev.Failure.OutputMatches != "" {
			if _, err := regexp.Compile(ev.Failure.OutputMatches); err != nil {
				return nil, fmt.Errorf("agent: %s has an unusable failure pattern: %w", ev.AgentEvent, err)
			}
		}
		if ev.Failure.OutputHasDiagnostic && m.MappingVersion < diagnosticVersion {
			return nil, fmt.Errorf("agent: %s uses output_has_diagnostic, which needs mapping_version %d",
				ev.AgentEvent, diagnosticVersion)
		}
	}
	return &m, nil
}

// Translate turns one payload into a canonical event.
//
// A payload the mapping does not cover is not an error: an agent fires many
// more events than Forgelore acts on, and the ones it ignores are the normal
// case. ok is false and the caller does nothing.
// callerEvent is what invoked the hook, used when the payload does not name
// its own event.
func (m *Mapping) Translate(payload []byte, callerEvent string, now time.Time) (Event, bool, error) {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return Event{}, false, fmt.Errorf("agent: that is not a hook payload: %w", err)
	}

	name, _ := lookup(raw, m.Common.EventName)
	if name == "" {
		name = callerEvent
	}
	if name == "" {
		return Event{}, false, fmt.Errorf(
			"agent: the payload does not name its event, and none was given (--event)")
	}

	for _, match := range m.Events {
		if match.AgentEvent != name {
			continue
		}
		tool, _ := lookup(raw, match.Tool)
		if len(match.Tools) > 0 && !contains(match.Tools, tool) {
			continue
		}
		if v, ok := lookup(raw, match.SkipWhen); ok && v != "false" {
			return Event{}, false, nil
		}

		e := Event{Kind: match.Kind, Time: now, Tool: tool, AgentEvent: name,
			Untrusted: match.Untrusted, Reply: match.Reply}
		e.Session, _ = lookup(raw, m.Common.Session)
		e.Cwd, _ = lookup(raw, m.Common.Cwd)
		e.Scratchpad, _ = lookup(raw, m.Common.Scratchpad)
		e.Transcript, _ = lookup(raw, m.Common.Transcript)
		e.TranscriptFormat = m.Common.TranscriptFormat
		e.Command, _ = lookup(raw, match.Command)
		e.Prompt, _ = lookup(raw, match.Prompt)
		e.Summary, _ = lookup(raw, match.Summary)
		e.Output, _ = lookup(raw, match.Output)
		if size, ok := lookup(raw, match.OutputSize); ok {
			e.OutputSize, _ = strconv.Atoi(size)
		}

		// A match that maps to one outcome says so; one that has to read
		// the payload decides here.
		if match.Kind == CommandFailed || match.Kind == CommandSucceeded {
			if failed, inferred := match.failed(raw, e.Output); failed {
				e.Kind = CommandFailed
				e.Inferred = inferred
			} else {
				e.Kind = CommandSucceeded
			}
		}
		return e, true, nil
	}
	return Event{}, false, nil
}

// failed reports whether this event is a failure, and whether that was
// inferred from the output rather than stated by the agent. Only
// output_has_diagnostic infers: every other test reads something the agent
// itself put in the payload.
func (match Match) failed(raw map[string]any, output string) (failed, inferred bool) {
	if match.Failure.Always {
		return true, false
	}
	if len(match.Failure.FieldPresent) > 0 {
		if v, ok := lookup(raw, match.Failure.FieldPresent); ok && v != "" {
			return true, false
		}
	}
	if match.Failure.OutputMatches != "" {
		// Already compiled once in ParseMapping.
		if re, err := regexp.Compile(match.Failure.OutputMatches); err == nil && re.MatchString(output) {
			return true, false
		}
	}
	if match.Failure.OutputHasDiagnostic && len(fingerprint.Scan("", output)) > 0 {
		return true, true
	}
	return false, false
}

// lookup walks dotted keys and returns the first path that resolves.
//
// A value that is not a string is returned as its JSON, which is what keeps a
// mapping working when an agent turns a plain string field into an object:
// the text is still there to be fingerprinted.
func lookup(raw map[string]any, paths Path) (string, bool) {
	for _, path := range paths {
		var cur any = raw
		ok := true
		for _, key := range strings.Split(path, ".") {
			switch node := cur.(type) {
			case map[string]any:
				cur, ok = node[key]
			case []any:
				// A numeric key indexes a list. Cursor moved its working
				// directory into `workspace_roots`, a list of one, and the
				// alternative to reading it was a code change for a field
				// that is nothing but a path (K5).
				i, err := strconv.Atoi(key)
				if err != nil || i < 0 || i >= len(node) {
					ok = false
					break
				}
				cur, ok = node[i], true
			default:
				ok = false
			}
			if !ok {
				break
			}
		}
		if !ok || cur == nil {
			continue
		}
		switch v := cur.(type) {
		case string:
			if v != "" {
				return v, true
			}
		default:
			if encoded, err := json.Marshal(v); err == nil {
				return string(encoded), true
			}
		}
	}
	return "", false
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// Notice builds the reply that says something to the person rather than to
// the model. An agent with no channel for it gets nothing: a notice is worth
// less than a malformed reply.
func (m *Mapping) Notice(text string) ([]byte, error) {
	if m.Response.NoticePath == "" {
		return nil, nil
	}
	reply := map[string]any{}
	setPath(reply, m.Response.NoticePath, text)
	data, err := json.Marshal(reply)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Context builds the reply that hands text back to the agent, in whatever
// shape its mapping says it reads.
func (m *Mapping) Context(agentEvent, text string) ([]byte, error) {
	reply := map[string]any{}
	setPath(reply, m.Response.ContextPath, text)
	if m.Response.EventNamePath != "" && agentEvent != "" {
		setPath(reply, m.Response.EventNamePath, agentEvent)
	}
	data, err := json.Marshal(reply)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// setPath writes a value at dotted keys, creating the objects on the way.
func setPath(root map[string]any, path string, value any) {
	keys := strings.Split(path, ".")
	node := root
	for _, key := range keys[:len(keys)-1] {
		next, ok := node[key].(map[string]any)
		if !ok {
			next = map[string]any{}
			node[key] = next
		}
		node = next
	}
	node[keys[len(keys)-1]] = value
}
