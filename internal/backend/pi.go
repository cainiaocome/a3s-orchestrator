package backend

import (
	"encoding/json"
	"strings"

	"a3s/orchestrator/internal/model"
)

type piRunState struct {
	finalText string
	usage     model.Usage
}

func toInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	default:
		return 0
	}
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	default:
		return 0
	}
}

func getMap(m map[string]any, key string) map[string]any {
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return nil
}

func usageFromMap(m map[string]any) model.Usage {
	if m == nil {
		return model.Usage{}
	}
	u := model.Usage{
		Input:       toInt(m["input"]),
		Output:      toInt(m["output"]),
		CacheRead:   toInt(m["cacheRead"]),
		CacheWrite:  toInt(m["cacheWrite"]),
		TotalTokens: toInt(m["totalTokens"]),
	}
	if cost := getMap(m, "cost"); cost != nil {
		u.Cost = toFloat(cost["total"])
	}
	if u.TotalTokens == 0 {
		u.TotalTokens = u.Input + u.Output + u.CacheRead + u.CacheWrite
	}
	return u
}

func addUsage(a *model.Usage, b model.Usage) {
	a.Input += b.Input
	a.Output += b.Output
	a.CacheRead += b.CacheRead
	a.CacheWrite += b.CacheWrite
	a.TotalTokens += b.TotalTokens
	a.Cost += b.Cost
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

func extractResultText(v any) string {
	switch r := v.(type) {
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

func (o *Orchestrator) handlePiLine(taskID string, st *piRunState, line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	var ev map[string]any
	if err := json.Unmarshal([]byte(line), &ev); err != nil {
		o.appendTaskEvent(taskID, model.Event{Type: "log", Text: truncateString(line, 4000)})
		return
	}
	typ, _ := ev["type"].(string)
	switch typ {
	case "message_update":
		ame := getMap(ev, "assistantMessageEvent")
		if ame == nil {
			return
		}
		sub, _ := ame["type"].(string)
		switch sub {
		case "text_delta":
			if delta, _ := ame["delta"].(string); delta != "" {
				o.hub.Broadcast("task.delta", map[string]any{
					"taskId": taskID,
					"kind":   "text",
					"text":   delta,
				})
			}
		case "thinking_delta":
			if delta, _ := ame["delta"].(string); delta != "" {
				o.hub.Broadcast("task.delta", map[string]any{
					"taskId": taskID,
					"kind":   "thinking",
					"text":   delta,
				})
			}
		}
	case "message_end":
		msg := getMap(ev, "message")
		if msg == nil {
			return
		}
		role, _ := msg["role"].(string)
		if role != "assistant" {
			return
		}
		text, thinking := extractMessageContent(msg["content"])
		if thinking != "" {
			o.appendTaskEvent(taskID, model.Event{Type: "thinking", Text: truncateString(thinking, 12000)})
		}
		if text != "" {
			o.appendTaskEvent(taskID, model.Event{Type: "assistant", Text: truncateString(text, 30000)})
			st.finalText = text
		}
		if usage := getMap(msg, "usage"); usage != nil {
			addUsage(&st.usage, usageFromMap(usage))
		}
		if stopReason, _ := msg["stopReason"].(string); stopReason == "error" {
			if errMsg, _ := msg["errorMessage"].(string); errMsg != "" {
				o.appendTaskEvent(taskID, model.Event{Type: "error", Text: errMsg})
			}
		}
	case "tool_execution_start":
		toolName, _ := ev["toolName"].(string)
		toolID, _ := ev["toolCallId"].(string)
		o.appendTaskEvent(taskID, model.Event{
			Type:     "tool_start",
			ToolName: toolName,
			ToolID:   toolID,
			Args:     cleanToolArgs(ev["args"]),
		})
	case "tool_execution_end":
		toolName, _ := ev["toolName"].(string)
		toolID, _ := ev["toolCallId"].(string)
		isErr, _ := ev["isError"].(bool)
		duration := int64(toInt(ev["durationMs"]))
		evt := model.Event{
			Type:       "tool_result",
			ToolName:   toolName,
			ToolID:     toolID,
			Result:     extractResultText(ev["result"]),
			IsError:    isErr,
			DurationMs: &duration,
		}
		o.appendTaskEvent(taskID, evt)
	case "auto_retry_start":
		attempt := toInt(ev["attempt"])
		maxAttempts := toInt(ev["maxAttempts"])
		errMsg, _ := ev["errorMessage"].(string)
		o.appendTaskEvent(taskID, model.Event{
			Type: "status",
			Text: "Retrying provider request (" + itoa(attempt) + "/" + itoa(maxAttempts) + "): " + errMsg,
		})
	case "auto_retry_end":
		if success, _ := ev["success"].(bool); !success {
			if finalErr, _ := ev["finalError"].(string); finalErr != "" {
				o.appendTaskEvent(taskID, model.Event{Type: "error", Text: finalErr})
			}
		}
	case "compaction_start":
		reason, _ := ev["reason"].(string)
		o.appendTaskEvent(taskID, model.Event{Type: "status", Text: "Compacting session context (" + reason + ")"})
	case "compaction_end":
		if errMsg, _ := ev["errorMessage"].(string); errMsg != "" {
			o.appendTaskEvent(taskID, model.Event{Type: "error", Text: errMsg})
		}
	case "error":
		if errMsg, _ := ev["errorMessage"].(string); errMsg != "" {
			o.appendTaskEvent(taskID, model.Event{Type: "error", Text: errMsg})
		}
	case "session":
		// Session header; nothing to display.
	case "agent_start", "agent_end", "agent_settled", "turn_start", "turn_end", "message_start", "queue_update":
		// Internal lifecycle events are reflected via status updates.
	default:
		// Keep unknown event types out of the transcript unless they carry an error.
		if errMsg, _ := ev["errorMessage"].(string); errMsg != "" {
			o.appendTaskEvent(taskID, model.Event{Type: "error", Text: errMsg})
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
