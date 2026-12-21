package source

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/delightroom/ctx/internal/preview"
)

func TestAntigravityExplicitSelection(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	for _, app := range []string{"antigravity", "antigravity-ide", "antigravity-cli"} {
		dir := filepath.Join(home, ".gemini", app, "brain", "example-id", ".system_generated", "logs")
		writeSessionFile(t, filepath.Join(dir, "transcript.jsonl"),
			`{"step_index":0,"source":"MODEL","type":"PLANNER_RESPONSE","content":"Checking tests"}`)
		writeSessionFile(t, filepath.Join(dir, "transcript_full.jsonl"), "private")
	}
	if _, err := Discover(home); err == nil {
		t.Fatal("automatic hosting selected an unscoped session")
	}
	sessions, err := ListAll()
	if err != nil || len(sessions) != 3 {
		t.Fatalf("sessions = %+v, err = %v", sessions, err)
	}
	for _, s := range sessions {
		if s.SourceAgent != "antigravity" || s.SessionID != "example-id" || s.CWD != "" ||
			filepath.Base(s.Path) != "transcript.jsonl" {
			t.Fatalf("incorrect session metadata: %+v", s)
		}
		file, err := Open(s.Path)
		if err != nil {
			t.Fatal(err)
		}
		d, err := file.Snapshot()
		if err != nil || d.Manifest.SessionID != s.SessionID || d.Manifest.Project != s.Project ||
			d.Manifest.SourceAgent != s.SourceAgent || d.Manifest.Project == "" || d.Manifest.HostCWD != "" {
			t.Fatalf("manifest = %+v, err = %v", d.Manifest, err)
		}
	}
}

func TestAntigravityLiveSnapshotAndPreview(t *testing.T) {
	path := writeFixture(t, "example.jsonl", strings.Join([]string{
		`{"step_index":0,"source":"SYSTEM","type":"SYSTEM_MESSAGE","content":"private instructions"}`,
		`{"step_index":1,"source":"USER_EXPLICIT","type":"USER_INPUT","content":"<USER_REQUEST>Check tests</USER_REQUEST>\\n<ADDITIONAL_METADATA>private metadata</ADDITIONAL_METADATA>"}`,
		`{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE","created_at":"2026-01-02T03:04:05Z","content":"Testing api_key=private","thinking":"private reasoning","tool_calls":[{"name":"run_command","args":{"CommandLine":"private command"}},{"name":"view_file"}]}`,
		`{"step_index":3,"source":"MODEL","type":"GENERIC","status":"ERROR","content":"private output"}`,
		`{"step_index":4,"source":"SYSTEM","type":"CHECKPOINT","content":"private checkpoint"}`,
		`{"step_index":5,"source":"USER_EXPLICIT","type":"USER_INPUT","content":"<USER_REQUEST>private incomplete"}`,
	}, "\n"))
	file, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	first, err := file.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	events := first.Events
	if len(events) != 5 || events[0].Text != "Check tests" || events[1].Role != "assistant" ||
		events[1].Timestamp.IsZero() || events[2].ToolName != "run_command" ||
		events[3].ToolName != "view_file" || events[4].Text != "ERROR" {
		t.Fatalf("unexpected events: %+v", events)
	}
	encoded, err := json.Marshal(first)
	if err != nil || strings.Contains(string(encoded), "private") {
		t.Fatalf("unexpected digest: %s (%v)", encoded, err)
	}
	appendRow := func(row string) {
		t.Helper()
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.WriteString(row); err != nil {
			t.Fatal(err)
		}
	}
	appendRow(`{"step_index":6,"type":"PLANNER_RESPONSE",`)
	partial, err := file.Snapshot()
	if err != nil || partial.Manifest.Revision != first.Manifest.Revision {
		t.Fatal("partial write changed the feed")
	}
	appendRow(`"source":"MODEL","content":"Finished"}` + "\n")
	next, err := file.Snapshot()
	if err != nil || next.Manifest.Revision == first.Manifest.Revision || len(next.Events) != 6 {
		t.Fatalf("appended event missing: %+v (%v)", next, err)
	}
	local, err := file.PreviewContext(context.Background())
	if err != nil || local.ToolCalls != 2 || local.CurrentRequest != "Check tests" || local.AgentTurns != 2 {
		t.Fatalf("preview = %+v, err = %v", local, err)
	}
	encoded, err = json.Marshal(local)
	if err != nil || strings.Contains(string(encoded), "private") {
		t.Fatal("private content in preview")
	}
	if got := preview.Build(next); got.EventCount != local.EventCount || got.CurrentRequest != local.CurrentRequest {
		t.Fatal("local and shared previews disagree")
	}
}
