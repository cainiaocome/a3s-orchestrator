package backend

import (
	"path/filepath"
	"strings"
	"testing"

	"a3s/orchestrator/internal/config"
	"a3s/orchestrator/internal/hub"
	"a3s/orchestrator/internal/model"
	"a3s/orchestrator/internal/store"
)

func TestRuntimeLineBuffer(t *testing.T) {
	var buf runtimeLineBuffer
	var got []string
	buf.feed("first\nsec", func(line string) { got = append(got, line) })
	buf.feed("ond\r\n\nthird", func(line string) { got = append(got, line) })
	buf.feed(" tail\n", func(line string) { got = append(got, line) })
	buf.feed("partial", func(line string) { got = append(got, line) })
	buf.flush(func(line string) { got = append(got, line) })
	want := []string{"first", "second", "third tail", "partial"}
	if len(got) != len(want) {
		t.Fatalf("lines = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}

	if got := runtimeResultText(map[string]any{"content": []any{map[string]any{"type": "text", "text": "hello"}}}); got != "hello" {
		t.Errorf("runtimeResultText content = %q", got)
	}
	if got := runtimeResultText("plain"); got != "plain" {
		t.Errorf("runtimeResultText string = %q", got)
	}
}

func TestApplyRuntimeEvent(t *testing.T) {
	dir := t.TempDir()
	st, err := store.NewStore(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	cfg := config.Config{StatePath: filepath.Join(dir, "state.json"), SandboxDomain: "127.0.0.1:1", SandboxEndpointHost: "host.docker.internal"}
	o := NewOrchestrator(cfg, st, hub.NewHub())
	defer o.Shutdown()

	agent := &model.Agent{ID: "agt_test", Name: "Adam", Image: "example/adam:latest"}
	if _, err := st.AddAgent(agent); err != nil {
		t.Fatalf("add agent: %v", err)
	}
	session := &model.Session{ID: "ses_test", AgentID: agent.ID, AgentName: agent.Name}
	session.AddMessage("msg_test", "hello", "")
	if _, err := st.AddSession(session); err != nil {
		t.Fatalf("add session: %v", err)
	}

	run := &runtimeRunState{}
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "delta", Kind: "text", Text: "Hel"})
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "assistant", Text: "Hello"})
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "thinking", Text: "thinking"})
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "tool_start", ToolName: "bash", ToolCallID: "call_1", Args: map[string]any{"command": "echo hi"}})
	duration := int64(12)
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "tool_result", ToolName: "bash", ToolCallID: "call_1", Result: "hi\n", DurationMs: &duration})
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "status", Text: "working"})
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "log", Text: "trace"})
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "usage", Usage: &model.Usage{Input: 10, Output: 5, CacheRead: 2, TotalTokens: 17, Cost: 0.01}})
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "unknown", Text: "ignored"})

	if run.finalText != "Hello" {
		t.Errorf("finalText = %q", run.finalText)
	}
	if run.usage.TotalTokens != 17 || run.usage.Input != 10 || run.usage.Cost != 0.01 {
		t.Errorf("usage = %+v", run.usage)
	}

	got, ok := st.GetSession("ses_test")
	if !ok {
		t.Fatal("session missing")
	}
	// user + assistant + thinking + tool_start + tool_result + status + log = 7 events
	if len(got.Events) != 7 {
		t.Fatalf("events = %d: %#v", len(got.Events), got.Events)
	}
	types := []string{"user", "assistant", "thinking", "tool_start", "tool_result", "status", "log"}
	for i, typ := range types {
		if got.Events[i].Type != typ {
			t.Errorf("event %d type = %q, want %q", i, got.Events[i].Type, typ)
		}
		if got.Events[i].MessageID != "msg_test" {
			t.Errorf("event %d messageId = %q", i, got.Events[i].MessageID)
		}
	}
	if got.Events[3].ToolName != "bash" || got.Events[4].Result != "hi\n" || *got.Events[4].DurationMs != 12 {
		t.Errorf("tool events = %#v / %#v", got.Events[3], got.Events[4])
	}

	before := len(got.Events)
	o.applyRuntimeEvent("ses_test", "msg_test", run, runtimeEvent{Type: "error", Text: strings.Repeat("e", 9000)})
	got, _ = st.GetSession("ses_test")
	if len(got.Events) != before+1 || got.Events[before].Type != "error" || len(got.Events[before].Text) > 8000 {
		t.Errorf("error event not persisted/truncated: %#v", got.Events[before])
	}
	if !run.hadError || run.lastError == "" {
		t.Errorf("run state did not record error: %+v", run)
	}
}

func TestRuntimeCommandAndBaseEnv(t *testing.T) {
	agent := model.Agent{ID: "agt_1", Name: "Adam", Image: "img"}
	cmd := RuntimeCommand(agent)
	if len(cmd) != 1 || cmd[0] != DefaultRuntimeCommand {
		t.Fatalf("default runtime = %#v", cmd)
	}
	agent.Runtime = []string{"node", "/opt/a3s/custom.js"}
	cmd = RuntimeCommand(agent)
	if len(cmd) != 2 || cmd[0] != "node" || cmd[1] != "/opt/a3s/custom.js" {
		t.Fatalf("custom runtime = %#v", cmd)
	}
	agent.Env = map[string]string{"CUSTOM": "1", "A3S_AGENT_ID": "override"}
	env := AgentBaseEnv(agent)
	if env["A3S_AGENT_ID"] != "override" || env["CUSTOM"] != "1" || env["A3S_WORKSPACE"] != "/workspace" {
		t.Errorf("base env = %#v", env)
	}
}
