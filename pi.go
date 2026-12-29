package main

import (
	"encoding/json"
	"strings"
)

type piRunState struct {
	finalText string
	usage     Usage
}

func apiKeyEnvForProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "openai":
		return "OPENAI_API_KEY"
	case "openai-codex":
		return "OPENAI_API_KEY"
	case "anthropic":
		return "ANTHROPIC_API_KEY"
	case "azure", "azure-openai-responses":
		return "AZURE_OPENAI_API_KEY"
	case "google", "gemini":
		return "GEMINI_API_KEY"
	case "google-vertex":
		return "GOOGLE_API_KEY"
	case "deepseek":
		return "DEEPSEEK_API_KEY"
	case "openrouter":
		return "OPENROUTER_API_KEY"
	case "vercel-ai-gateway", "vercel", "ai-gateway":
		return "AI_GATEWAY_API_KEY"
	case "ollama-cloud", "ollama":
		return "OLLAMA_API_KEY"
	case "coralbricks":
		return "CORALBRICKS_API_KEY"
	case "groq":
		return "GROQ_API_KEY"
	case "cerebras":
		return "CEREBRAS_API_KEY"
	case "xai":
		return "XAI_API_KEY"
	case "mistral":
		return "MISTRAL_API_KEY"
	case "nvidia":
		return "NVIDIA_API_KEY"
	case "moonshotai", "kimi-coding":
		return "MOONSHOT_API_KEY"
	case "minimax":
		return "MINIMAX_API_KEY"
	case "zai":
		return "ZAI_API_KEY"
	case "qwen-token-plan", "qwen-token-plan-cn", "qwen-token-plan-individual", "qwen-token-plan-individual-cn":
		return "QWEN_TOKEN_PLAN_API_KEY"
	case "xiaomi":
		return "XIAOMI_API_KEY"
	case "huggingface":
		return "HF_TOKEN"
	case "fireworks":
		return "FIREWORKS_API_KEY"
	case "together":
		return "TOGETHER_API_KEY"
	case "github-copilot":
		return "COPILOT_GITHUB_TOKEN"
	default:
		return "PI_API_KEY"
	}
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

func usageFromMap(m map[string]any) Usage {
	if m == nil {
		return Usage{}
	}
	u := Usage{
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

func addUsage(a *Usage, b Usage) {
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
		o.appendTaskEvent(taskID, Event{Type: "log", Text: truncateString(line, 4000)})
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
			o.appendTaskEvent(taskID, Event{Type: "thinking", Text: truncateString(thinking, 12000)})
		}
		if text != "" {
			o.appendTaskEvent(taskID, Event{Type: "assistant", Text: truncateString(text, 30000)})
			st.finalText = text
		}
		if usage := getMap(msg, "usage"); usage != nil {
			addUsage(&st.usage, usageFromMap(usage))
		}
		if stopReason, _ := msg["stopReason"].(string); stopReason == "error" {
			if errMsg, _ := msg["errorMessage"].(string); errMsg != "" {
				o.appendTaskEvent(taskID, Event{Type: "error", Text: errMsg})
			}
		}
	case "tool_execution_start":
		toolName, _ := ev["toolName"].(string)
		toolID, _ := ev["toolCallId"].(string)
		o.appendTaskEvent(taskID, Event{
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
		evt := Event{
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
		o.appendTaskEvent(taskID, Event{
			Type: "status",
			Text: "Retrying provider request (" + itoa(attempt) + "/" + itoa(maxAttempts) + "): " + errMsg,
		})
	case "auto_retry_end":
		if success, _ := ev["success"].(bool); !success {
			if finalErr, _ := ev["finalError"].(string); finalErr != "" {
				o.appendTaskEvent(taskID, Event{Type: "error", Text: finalErr})
			}
		}
	case "compaction_start":
		reason, _ := ev["reason"].(string)
		o.appendTaskEvent(taskID, Event{Type: "status", Text: "Compacting session context (" + reason + ")"})
	case "compaction_end":
		if errMsg, _ := ev["errorMessage"].(string); errMsg != "" {
			o.appendTaskEvent(taskID, Event{Type: "error", Text: errMsg})
		}
	case "error":
		if errMsg, _ := ev["errorMessage"].(string); errMsg != "" {
			o.appendTaskEvent(taskID, Event{Type: "error", Text: errMsg})
		}
	case "session":
		// Session header; nothing to display.
	case "agent_start", "agent_end", "agent_settled", "turn_start", "turn_end", "message_start", "queue_update":
		// Internal lifecycle events are reflected via status updates.
	default:
		// Keep unknown event types out of the transcript unless they carry an error.
		if errMsg, _ := ev["errorMessage"].(string); errMsg != "" {
			o.appendTaskEvent(taskID, Event{Type: "error", Text: errMsg})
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
