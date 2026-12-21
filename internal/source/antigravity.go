package source

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/delightroom/ctx/internal/preview"
	"github.com/delightroom/ctx/internal/protocol"
)

// The transcript has no authoritative workspace. Only offer these sessions
// for explicit selection, never for automatic hosting from the current folder.
func antigravityCandidates() ([]candidate, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	var result []candidate
	for _, app := range []string{"antigravity", "antigravity-ide", "antigravity-cli"} {
		root := filepath.Join(home, ".gemini", app, "brain")
		dirs, err := os.ReadDir(root)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, dir := range dirs {
			if !dir.IsDir() {
				continue
			}
			path := filepath.Join(root, dir.Name(), ".system_generated", "logs", "transcript.jsonl")
			if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
				result = append(result, candidate{path: path, agent: "antigravity", modified: info.ModTime()})
			}
		}
	}
	return result, nil
}

func antigravityIdentity(path string) (id, label string) {
	dir := filepath.Dir(path)
	label = "agy"
	id = strings.TrimSuffix(filepath.Base(path), ".jsonl")
	if filepath.Base(dir) == "logs" && filepath.Base(filepath.Dir(dir)) == ".system_generated" {
		session := filepath.Dir(filepath.Dir(dir))
		id = filepath.Base(session)
		switch filepath.Base(filepath.Dir(filepath.Dir(session))) {
		case "antigravity-ide":
			label = "ide"
		case "antigravity-cli":
			label = "cli"
		}
	}
	return id, label + "-" + id[:min(len(id), 8)]
}

type antigravityHeader struct {
	StepIndex *int   `json:"step_index"`
	Source    string `json:"source"`
	Type      string `json:"type"`
}

func (h antigravityHeader) recognized() bool {
	if h.StepIndex == nil {
		return false
	}
	switch h.Source {
	case "USER_EXPLICIT":
		return h.Type == "USER_INPUT"
	case "MODEL":
		return h.Type == "PLANNER_RESPONSE" || h.Type == "GENERIC"
	case "SYSTEM":
		return h.Type == "SYSTEM_MESSAGE" || h.Type == "ERROR_MESSAGE" || h.Type == "CHECKPOINT"
	}
	return false
}

// Decode only public conversation fields. Raw tool output, tool arguments,
// model thinking, system instructions and attachment data stay on the host.
func scanAntigravity(ctx context.Context, reader io.Reader, consume func(protocol.Event) bool) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for line := 1; scanner.Scan(); line++ {
		if err := contextError(ctx); err != nil {
			return err
		}
		var step struct {
			antigravityHeader
			CreatedAt time.Time `json:"created_at"`
			Content   string    `json:"content"`
			Status    string    `json:"status"`
			ToolCalls []struct {
				Name string `json:"name"`
			} `json:"tool_calls"`
		}
		if json.Unmarshal(scanner.Bytes(), &step) != nil || !step.recognized() {
			continue
		}
		// Step indexes can repeat when the app updates a running tool.
		event := protocol.Event{ID: fmt.Sprintf("%d-0", line), Timestamp: step.CreatedAt, Kind: "message"}
		switch step.Type {
		case "USER_INPUT":
			request, ok := strings.CutPrefix(strings.TrimSpace(step.Content), "<USER_REQUEST>")
			if !ok {
				continue
			}
			request, _, ok = strings.Cut(request, "</USER_REQUEST>")
			if !ok {
				continue
			}
			event.Role, event.Text = "user", strings.TrimSpace(request)
		case "PLANNER_RESPONSE":
			event.Role, event.Text = "assistant", step.Content
		case "GENERIC":
			switch step.Status {
			case "DONE", "ERROR", "CANCELED":
				event.Role, event.Kind, event.Text = "tool", "tool_result", step.Status
			}
		case "ERROR_MESSAGE":
			event.Role, event.Text = "system", "Antigravity reported an error"
		}
		if event.Text != "" && !consume(event) {
			return nil
		}
		if step.Type == "PLANNER_RESPONSE" {
			for i, call := range step.ToolCalls {
				name := preview.Sanitize(call.Name)
				if name != "" && !consume(protocol.Event{
					ID: fmt.Sprintf("%d-%d", line, i+1), Timestamp: step.CreatedAt,
					Role: "assistant", Kind: "tool_call", ToolName: name,
				}) {
					return nil
				}
			}
		}
	}
	return scanner.Err()
}
