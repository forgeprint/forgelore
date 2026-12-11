package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/forgeprint/forgelore/internal/redact"
)

// hookLogFile is where a hook writes what it swallowed (ADR-0007). It is in
// the local scope: an error can carry a path or a piece of a payload, and it
// belongs to this machine.
const hookLogFile = "local/hook-errors.log"

// hookLogMax bounds the file. A hook that fails on every call fails thousands
// of times a day, and a log nobody reads must not grow until somebody notices
// the disk.
const hookLogMax = 32 << 10

// logHookError records a hook's error in the project it ran in. It finds the
// project itself, because the error may be that the store could not be
// opened. With no project there is nowhere to write, and stderr is all there
// is. Every failure here is ignored: this runs on the path that has already
// failed once, and K7 says the agent must not hear about it.
func logHookError(e env, dir, adapter string, err error) {
	start := dir
	if start == "" {
		start = e.wd
	}
	root, ferr := findProject(start)
	if ferr != nil {
		return
	}
	appendHookError(root, adapter, err)
}

func appendHookError(root, adapter string, err error) {
	msg, _ := redact.Text(err.Error())
	msg = strings.Join(strings.Fields(msg), " ")
	line := time.Now().UTC().Format(time.RFC3339) + " " + adapter + " " + msg + "\n"
	if len(line) > hookLogMax/4 {
		line = line[:hookLogMax/4-1] + "\n"
	}

	path := filepath.Join(root, hookLogFile)
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
		return
	}
	if info, err := os.Stat(path); err == nil && info.Size()+int64(len(line)) > hookLogMax {
		keepNewestHalf(path)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}

// keepNewestHalf drops the older half of the log, cutting at a line break so
// no line is left half there.
func keepNewestHalf(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	rest := data[len(data)/2:]
	if i := strings.IndexByte(string(rest), '\n'); i >= 0 {
		rest = rest[i+1:]
	}
	_ = os.WriteFile(path, rest, 0o644)
}

// readHookErrors returns the logged lines, oldest first.
func readHookErrors(root string) []string {
	data, err := os.ReadFile(filepath.Join(root, hookLogFile))
	if err != nil {
		return nil
	}
	text := strings.TrimRight(string(data), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}
