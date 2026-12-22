package measure

import (
	"fmt"
	"testing"
	"time"
)

// TestDiscoveryComesFromSessionLinesOnly keeps the proxy honest in both
// directions: a session nobody harvested is not a session that looked nothing
// up, and an injection line is not a measurement of a session.
func TestDiscoveryComesFromSessionLinesOnly(t *testing.T) {
	at := time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)
	var entries []Entry

	// Four sessions per arm, so both clear minArmSessions.
	for i := 0; i < 4; i++ {
		entries = append(entries,
			Entry{Time: at, Session: fmt.Sprintf("t%d", i), Group: GroupTreatment,
				Event: EventSession, Calls: 100, Discovery: 10},
			Entry{Time: at, Session: fmt.Sprintf("c%d", i), Group: GroupControl,
				Event: EventSession, Calls: 100, Discovery: 40},
		)
	}
	// Noise that must not become a data point: an injection in a session
	// with no session line, and a harvested session with no calls.
	entries = append(entries,
		Entry{Time: at, Session: "x", Group: GroupTreatment, Event: EventInject, Bytes: 40},
		Entry{Time: at, Session: "y", Group: GroupControl, Event: EventSession, Calls: 0, Discovery: 0},
	)

	r := Build(&Ledger{Entries: entries}, at.Add(-time.Hour), at.Add(time.Hour))
	if r.Discovery == nil {
		t.Fatal("no discovery comparison was built")
	}
	if n := r.Discovery.Treatment.Sessions; n != 4 {
		t.Errorf("treatment sessions = %d, want 4", n)
	}
	if n := r.Discovery.Control.Sessions; n != 4 {
		t.Errorf("control sessions = %d, want 4 (the one with no calls is not a measurement)", n)
	}
	// Control looked four times as much, so the difference is positive:
	// control minus treatment, the direction Forgelore claims.
	if r.Discovery.Difference <= 0 {
		t.Errorf("difference = %v, want control higher", r.Discovery.Difference)
	}
}

// TestHookLatencyLeavesDistillationOut: a distill line carries the model's
// running time, which nobody waited on in a hook. Counted as hook latency it
// turned a few milliseconds into seconds.
func TestHookLatencyLeavesDistillationOut(t *testing.T) {
	at := time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)
	entries := []Entry{
		{Time: at, Event: EventMiss, HookMS: 4},
		{Time: at, Event: EventInject, HookMS: 6},
		{Time: at, Event: EventDistill, HookMS: 41000},
	}
	r := Build(&Ledger{Entries: entries}, at.Add(-time.Hour), at.Add(time.Hour))
	if r.Hook == nil {
		t.Fatal("no latency was reported")
	}
	if r.Hook.Samples != 2 || r.Hook.Max != 6 {
		t.Errorf("latency = %+v, want two samples and a worst of 6 ms", *r.Hook)
	}
}

// TestLinesThatAreNotErrorsAreNotLoops: an output-size line, a session line
// and a prompt line carry no fingerprint, so every one of them in a session
// shares the empty key. Counted, three hundred commands that succeeded read as
// two hundred and ninety-nine repeated errors, which is what this repository's
// own report said for a week.
func TestLinesThatAreNotErrorsAreNotLoops(t *testing.T) {
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	var entries []Entry

	for i := 0; i < 3; i++ {
		for _, arm := range []string{GroupTreatment, GroupControl} {
			session := fmt.Sprintf("%s%d", arm, i)
			for j := 0; j < 50; j++ {
				entries = append(entries, Entry{Time: at, Session: session, Group: arm,
					Event: EventOutput, Tool: "Bash", OutputChars: 120})
			}
			entries = append(entries,
				Entry{Time: at, Session: session, Group: arm, Event: EventSession, Calls: 60, Discovery: 5},
				Entry{Time: at, Session: session, Group: arm, Event: EventSession, Calls: 90, Discovery: 9},
				Entry{Time: at, Session: session, Group: arm, Event: EventPrompt, Bytes: 40},
				Entry{Time: at, Session: session, Group: arm, Event: EventPrompt, Bytes: 40},
				Entry{Time: at, Session: session, Group: arm, Event: EventMiss, Fingerprint: "aaaa"},
			)
		}
	}
	// One real loop, so the test also fails if the fix stops counting
	// errors altogether.
	entries = append(entries,
		Entry{Time: at, Session: "control0", Group: GroupControl, Event: EventControl, Fingerprint: "bbbb"},
		Entry{Time: at, Session: "control0", Group: GroupControl, Event: EventControl, Fingerprint: "bbbb"},
	)

	r := Build(&Ledger{Entries: entries}, at.Add(-time.Hour), at.Add(time.Hour))
	if r.Loops == nil {
		t.Fatal("no loop comparison was built")
	}
	if got := r.Loops.Treatment.Total; got != 0 {
		t.Errorf("treatment loops = %v, want 0: no error repeated there", got)
	}
	if got := r.Loops.Control.Total; got != 1 {
		t.Errorf("control loops = %v, want 1: the one fingerprint met twice", got)
	}
	// A session that ran commands and met no repeated error is still a
	// session, and its zero is a measurement.
	if n := r.Loops.Treatment.Sessions; n != 3 {
		t.Errorf("treatment sessions = %d, want 3", n)
	}
}
