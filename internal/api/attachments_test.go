package api

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"a3s/orchestrator/internal/model"
)

func TestSessionAttachments(t *testing.T) {
	api := newTestAPI(t, nil)
	agent := api.createAgent(map[string]any{"name": "Adam", "image": "example/adam:latest"})
	session := api.createSession(agent.ID, map[string]any{"title": "Attachments"})

	content := "hello attachment"
	b64 := base64.StdEncoding.EncodeToString([]byte(content))
	var updated model.Session
	api.requestJSON(http.MethodPost, "/api/v1/sessions/"+session.ID+"/messages", map[string]any{
		"message": "Inspect this file",
		"attachments": []map[string]any{
			{"name": "sample.txt", "mimeType": "text/plain", "dataBase64": b64},
		},
	}, nil, http.StatusCreated, &updated)
	if len(updated.Messages) != 1 || len(updated.Messages[0].Attachments) != 1 {
		t.Fatalf("message attachments = %+v", updated.Messages)
	}
	msg := updated.Messages[0]
	att := msg.Attachments[0]
	wantPath := "/workspace/.a3s/attachments/" + msg.ID + "/sample.txt"
	if att.Name != "sample.txt" || att.Path != wantPath || att.Size != int64(len(content)) || att.MimeType != "text/plain" {
		t.Fatalf("attachment metadata = %+v, want path %s", att, wantPath)
	}
	if len(updated.Events) != 1 || len(updated.Events[0].Attachments) != 1 || updated.Events[0].Attachments[0].Name != "sample.txt" {
		t.Fatalf("user event attachments = %+v", updated.Events)
	}
	serverFile := filepath.Join(filepath.Dir(api.cfg.StatePath), "attachments", session.ID, msg.ID, "sample.txt")
	if data, err := os.ReadFile(serverFile); err != nil || string(data) != content {
		t.Fatalf("stored attachment = %q, err=%v", data, err)
	}

	resp, raw := api.do(http.MethodGet, "/api/v1/sessions/"+session.ID+"/attachments/"+msg.ID+"/sample.txt", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download status = %d, body=%s", resp.StatusCode, raw)
	}
	if string(raw) != content {
		t.Fatalf("download body = %q, want %q", raw, content)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/plain" {
		t.Errorf("download content-type = %q", ct)
	}
	if disp := resp.Header.Get("Content-Disposition"); !strings.Contains(disp, "sample.txt") {
		t.Errorf("download disposition = %q", disp)
	}
	api.expectError(http.MethodGet, "/api/v1/sessions/"+session.ID+"/attachments/"+msg.ID+"/missing.txt", nil, nil, http.StatusNotFound, "ATTACHMENT_NOT_FOUND", "Attachment not found")
	api.expectError(http.MethodGet, "/api/v1/sessions/missing/attachments/"+msg.ID+"/sample.txt", nil, nil, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")

	// Duplicate attachment names are deduplicated.
	var dup model.Session
	api.requestJSON(http.MethodPost, "/api/v1/sessions/"+session.ID+"/messages", map[string]any{
		"message": "Two files with the same name",
		"attachments": []map[string]any{
			{"name": "dup.txt", "dataBase64": b64},
			{"name": "dup.txt", "dataBase64": b64},
		},
	}, nil, http.StatusCreated, &dup)
	atts := dup.Messages[len(dup.Messages)-1].Attachments
	if len(atts) != 2 || atts[0].Name != "dup.txt" || atts[1].Name != "dup-2.txt" {
		t.Fatalf("duplicate names = %+v", atts)
	}
	if atts[1].MimeType != "application/octet-stream" {
		t.Errorf("default mime = %q", atts[1].MimeType)
	}

	// Validation errors.
	tooMany := make([]map[string]any, 6)
	for i := range tooMany {
		tooMany[i] = map[string]any{"name": "f.txt", "dataBase64": b64}
	}
	api.expectError(http.MethodPost, "/api/v1/sessions/"+session.ID+"/messages", map[string]any{"message": "x", "attachments": tooMany}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "at most 5 attachments")
	api.expectError(http.MethodPost, "/api/v1/sessions/"+session.ID+"/messages", map[string]any{"message": "x", "attachments": []map[string]any{{"name": "../escape.txt", "dataBase64": b64}}}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "path separators")
	api.expectError(http.MethodPost, "/api/v1/sessions/"+session.ID+"/messages", map[string]any{"message": "x", "attachments": []map[string]any{{"name": "bad.txt", "dataBase64": "!!!"}}}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "invalid base64")
	api.expectError(http.MethodPost, "/api/v1/sessions/"+session.ID+"/messages", map[string]any{"message": "x", "attachments": []map[string]any{{"name": "bad.txt"}}}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "dataBase64 is required")
	api.expectError(http.MethodPost, "/api/v1/sessions/"+session.ID+"/messages", map[string]any{"message": "x", "attachments": []map[string]any{{"name": "  ", "dataBase64": b64}}}, nil, http.StatusBadRequest, "VALIDATION_ERROR", "attachment name is required")

	// Deleting a session removes its stored attachments.
	sessionDir := filepath.Join(filepath.Dir(api.cfg.StatePath), "attachments", session.ID)
	if _, err := os.Stat(sessionDir); err != nil {
		t.Fatalf("attachment dir missing before delete: %v", err)
	}
	var deleted map[string]any
	api.requestJSON(http.MethodDelete, "/api/v1/sessions/"+session.ID, nil, nil, http.StatusOK, &deleted)
	if _, err := os.Stat(sessionDir); !os.IsNotExist(err) {
		t.Fatalf("attachment dir still exists after delete: err=%v", err)
	}
}
