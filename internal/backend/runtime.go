package backend

import (
	"encoding/json"
	"strings"

	"a3s/orchestrator/internal/model"
)

// runtimeEvent is the normalized JSONL record emitted by an agent runtime on
// stdout. Agent images can implement this protocol with any language or SDK.
type runtimeEvent struct {
	Type       string       `json:"type"`
	Kind       string       `json:"kind,omitempty"`
	Text       string       `json:"text,omitempty"`
	ToolName   string       `json:"toolName,omitempty"`
	ToolCallID string       `json:"toolCallId,omitempty"`
	Args       any          `json:"args,omitempty"`
	Result     any          `json:"result,omitempty"`
	IsError    bool         `json:"isError,omitempty"`
	DurationMs *int64       `json:"durationMs,omitempty"`
	Usage      *model.Usage `json:"usage,omitempty"`
}

type runtimeRunState struct {
	finalText string
	usage     model.Usage
	hadError  bool
	lastError string
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

func addUsage(a *model.Usage, b model.Usage) {
	if b.TotalTokens == 0 {
		b.TotalTokens = b.Input + b.Output + b.CacheRead + b.CacheWrite
	}
	a.Input += b.Input
	a.Output += b.Output
	a.CacheRead += b.CacheRead
	a.CacheWrite += b.CacheWrite
	a.TotalTokens += b.TotalTokens
	a.Cost += b.Cost
}

func extractMessageContent(content any) (text string, thinking string) {
	switch c := content.(type) {
	case string:
		return c, ""
	case []any:
		var texts []string
		var thoughts []string
		for _, raw := range c {
			block, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			typ, _ := block["type"].(string)
			switch typ {
			case "text", "output_text":
				if s, _ := block["text"].(string); s != "" {
					texts = append(texts, s)
				}
			case "thinking", "reasoning":
				s, _ := block["thinking"].(string)
				if s == "" {
					s, _ = block["text"].(string)
				}
				if s != "" {
					thoughts = append(thoughts, s)
				}
			}
		}
		return strings.Join(texts, "\n"), strings.Join(thoughts, "\n")
	}
	return "", ""
}

func runtimeResultText(v any) string {
	switch r := v.(type) {
	case nil:
		return ""
	case string:
		return truncateString(r, 12000)
	case map[string]any:
		if content, ok := r["content"]; ok {
			if text, _ := extractMessageContent(content); text != "" {
				return truncateString(text, 12000)
			}
		}
		if text, ok := r["text"].(string); ok {
			return truncateString(text, 12000)
		}
		if out, ok := r["output"].(string); ok {
			return truncateString(out, 12000)
		}
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return truncateString(string(b), 12000)
}

func cleanToolArgs(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	if len(b) > 16000 {
		return truncateString(string(b), 16000)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		return string(b)
	}
	return out
}

// applyRuntimeEvent persists or streams one normalized runtime event.
func (o *Orchestrator) applyRuntimeEvent(sessionID, messageID string, st *runtimeRunState, ev runtimeEvent) {
	switch ev.Type {
	case "delta":
		if ev.Text == "" {
			return
		}
		kind := ev.Kind
		if kind == "" {
			kind = "text"
		}
		o.hub.Broadcast("session.delta", map[string]any{
			"sessionId": sessionID,
			"messageId": messageID,
			"kind":      kind,
			"text":      ev.Text,
		})
	case "assistant":
		if ev.Text == "" {
			return
		}
		text := truncateString(ev.Text, 30000)
		st.finalText = ev.Text
		o.appendSessionEvent(sessionID, model.Event{
			MessageID: messageID,
			Type:      "assistant",
			Text:      text,
		})
	case "thinking":
		if ev.Text == "" {
			return
		}
		o.appendSessionEvent(sessionID, model.Event{
			MessageID: messageID,
			Type:      "thinking",
			Text:      truncateString(ev.Text, 12000),
		})
	case "tool_start":
		o.appendSessionEvent(sessionID, model.Event{
			MessageID: messageID,
			Type:      "tool_start",
			ToolName:  ev.ToolName,
			ToolID:    ev.ToolCallID,
			Args:      cleanToolArgs(ev.Args),
		})
	case "tool_result":
		duration := ev.DurationMs
		if duration == nil {
			zero := int64(0)
			duration = &zero
		}
		o.appendSessionEvent(sessionID, model.Event{
			MessageID:  messageID,
			Type:       "tool_result",
			ToolName:   ev.ToolName,
			ToolID:     ev.ToolCallID,
			Result:     runtimeResultText(ev.Result),
			IsError:    ev.IsError,
			DurationMs: duration,
		})
	case "status":
		if ev.Text == "" {
			return
		}
		o.appendSessionEvent(sessionID, model.Event{
			MessageID: messageID,
			Type:      "status",
			Text:      truncateString(ev.Text, 4000),
		})
	case "log":
		if ev.Text == "" {
			return
		}
		o.appendSessionEvent(sessionID, model.Event{
			MessageID: messageID,
			Type:      "log",
			Text:      truncateString(ev.Text, 4000),
		})
	case "error":
		msg := strings.TrimSpace(ev.Text)
		if msg == "" {
			msg = "agent runtime reported an error"
		}
		msg = truncateString(msg, 8000)
		st.hadError = true
		st.lastError = msg
		o.appendSessionEvent(sessionID, model.Event{
			MessageID: messageID,
			Type:      "error",
			Text:      msg,
		})
	case "usage":
		if ev.Usage != nil {
			addUsage(&st.usage, *ev.Usage)
		}
	default:
		// Ignore unknown event types so newer runtimes can add metadata records.
	}
}

// runtimeLineBuffer collects stdout chunks and yields complete LF-delimited lines.
type runtimeLineBuffer struct {
	partial string
}

func (b *runtimeLineBuffer) feed(chunk string, fn func(string)) {
	data := b.partial + chunk
	for {
		idx := strings.IndexByte(data, '\n')
		if idx < 0 {
			break
		}
		line := strings.TrimSuffix(data[:idx], "\r")
		data = data[idx+1:]
		if strings.TrimSpace(line) != "" {
			fn(line)
		}
	}
	b.partial = data
}

func (b *runtimeLineBuffer) flush(fn func(string)) {
	line := strings.TrimSpace(strings.TrimSuffix(b.partial, "\r"))
	b.partial = ""
	if line != "" {
		fn(line)
	}
}
