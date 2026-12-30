package api

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"a3s/orchestrator/internal/model"
)

const (
	maxMessageAttachments = 5
	maxAttachmentBytes    = 4 << 20
	maxTotalAttachBytes   = 10 << 20
)

type attachmentInput struct {
	Name       string `json:"name"`
	MimeType   string `json:"mimeType"`
	DataBase64 string `json:"dataBase64"`
}

type preparedAttachment struct {
	Name     string
	MimeType string
	Data     []byte
}

func validateAttachmentName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", fmt.Errorf("attachment name is required")
	}
	if strings.ContainsRune(name, '\x00') {
		return "", fmt.Errorf("attachment name contains a NUL byte")
	}
	if strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("attachment name must not contain path separators")
	}
	if name == "." || name == ".." {
		return "", fmt.Errorf("attachment name is invalid")
	}
	if utf8.RuneCountInString(name) > 200 {
		return "", fmt.Errorf("attachment name is too long (max 200 characters)")
	}
	return name, nil
}

func validateAndDecodeAttachments(inputs []attachmentInput) ([]preparedAttachment, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	if len(inputs) > maxMessageAttachments {
		return nil, fmt.Errorf("at most %d attachments are allowed per message", maxMessageAttachments)
	}
	out := make([]preparedAttachment, 0, len(inputs))
	seen := map[string]bool{}
	total := 0
	for i, in := range inputs {
		rawName, err := validateAttachmentName(in.Name)
		if err != nil {
			return nil, fmt.Errorf("attachments[%d]: %w", i, err)
		}
		name := rawName
		if seen[strings.ToLower(name)] {
			ext := filepath.Ext(rawName)
			base := strings.TrimSuffix(rawName, ext)
			for n := 2; ; n++ {
				candidate := fmt.Sprintf("%s-%d%s", base, n, ext)
				if !seen[strings.ToLower(candidate)] {
					name = candidate
					break
				}
			}
		}
		seen[strings.ToLower(name)] = true
		if strings.TrimSpace(in.DataBase64) == "" {
			return nil, fmt.Errorf("attachments[%d] (%s): dataBase64 is required", i, name)
		}
		data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(in.DataBase64))
		if err != nil {
			if raw, rawErr := base64.RawStdEncoding.DecodeString(strings.TrimSpace(in.DataBase64)); rawErr == nil {
				data = raw
			} else {
				return nil, fmt.Errorf("attachments[%d] (%s): invalid base64 data", i, name)
			}
		}
		if len(data) == 0 {
			return nil, fmt.Errorf("attachments[%d] (%s): file is empty", i, name)
		}
		if len(data) > maxAttachmentBytes {
			return nil, fmt.Errorf("attachments[%d] (%s): file exceeds %d MiB limit", i, name, maxAttachmentBytes>>20)
		}
		total += len(data)
		if total > maxTotalAttachBytes {
			return nil, fmt.Errorf("attachments exceed the total %d MiB limit", maxTotalAttachBytes>>20)
		}
		mime := strings.TrimSpace(in.MimeType)
		if mime == "" {
			mime = "application/octet-stream"
		}
		out = append(out, preparedAttachment{Name: name, MimeType: mime, Data: data})
	}
	return out, nil
}

func attachmentSessionDir(statePath, sessionID string) string {
	return filepath.Join(filepath.Dir(statePath), "attachments", sessionID)
}

func attachmentMessageDir(statePath, sessionID, messageID string) string {
	return filepath.Join(attachmentSessionDir(statePath, sessionID), messageID)
}

func attachmentFilePath(statePath, sessionID, messageID, name string) string {
	return filepath.Join(attachmentMessageDir(statePath, sessionID, messageID), filepath.Base(name))
}

func removeMessageAttachmentDir(statePath, sessionID, messageID string) {
	if sessionID == "" || messageID == "" {
		return
	}
	_ = os.RemoveAll(attachmentMessageDir(statePath, sessionID, messageID))
}

func writeMessageAttachments(statePath, sessionID, messageID string, prepared []preparedAttachment) ([]model.Attachment, error) {
	if len(prepared) == 0 {
		return nil, nil
	}
	dir := attachmentMessageDir(statePath, sessionID, messageID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create attachment directory: %w", err)
	}
	out := make([]model.Attachment, 0, len(prepared))
	for _, p := range prepared {
		dest := filepath.Join(dir, p.Name)
		if err := os.WriteFile(dest, p.Data, 0o600); err != nil {
			_ = os.RemoveAll(dir)
			return nil, fmt.Errorf("write attachment %s: %w", p.Name, err)
		}
		out = append(out, model.Attachment{
			Name:     p.Name,
			Path:     path.Join("/workspace/.a3s/attachments", messageID, p.Name),
			Size:     int64(len(p.Data)),
			MimeType: p.MimeType,
		})
	}
	return out, nil
}

func removeSessionAttachments(statePath, sessionID string) {
	if sessionID == "" {
		return
	}
	_ = os.RemoveAll(attachmentSessionDir(statePath, sessionID))
}

func (s *Server) handleSessionAttachment(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	messageID := r.PathValue("messageId")
	name := r.PathValue("name")
	session, ok := s.store.GetSession(sessionID)
	if !ok {
		writeError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
		return
	}
	idx := session.FindMessage(messageID)
	if idx < 0 {
		writeError(w, http.StatusNotFound, "ATTACHMENT_NOT_FOUND", "Attachment not found")
		return
	}
	var found *model.Attachment
	for i := range session.Messages[idx].Attachments {
		if session.Messages[idx].Attachments[i].Name == name {
			a := session.Messages[idx].Attachments[i]
			found = &a
			break
		}
	}
	if found == nil {
		writeError(w, http.StatusNotFound, "ATTACHMENT_NOT_FOUND", "Attachment not found")
		return
	}
	f, err := os.Open(attachmentFilePath(s.cfg.StatePath, sessionID, messageID, found.Name))
	if err != nil {
		if os.IsNotExist(err) {
			writeError(w, http.StatusNotFound, "ATTACHMENT_NOT_FOUND", "Attachment not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "ATTACHMENT_ERROR", "Could not open attachment")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ATTACHMENT_ERROR", "Could not stat attachment")
		return
	}
	mime := found.MimeType
	if strings.TrimSpace(mime) == "" {
		mime = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(found.Name))
	_, _ = io.Copy(w, f)
}
