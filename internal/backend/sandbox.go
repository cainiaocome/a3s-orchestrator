package backend

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"

	opensandbox "github.com/alibaba/OpenSandbox/sdks/sandbox/go"

	"a3s/orchestrator/internal/model"
)

// DefaultRuntimeCommand is the executable convention implemented by agent
// images when the agent config does not override runtime.
const DefaultRuntimeCommand = "/opt/a3s/agent/run"

// RuntimeCommand returns the argv prefix used to start an agent runtime.
func RuntimeCommand(agent model.Agent) []string {
	if len(agent.Runtime) > 0 {
		return model.CopyStrings(agent.Runtime)
	}
	return []string{DefaultRuntimeCommand}
}

// AgentBaseEnv returns the environment injected into every agent command.
func AgentBaseEnv(agent model.Agent) map[string]string {
	env := map[string]string{
		"A3S_AGENT_ID":   agent.ID,
		"A3S_AGENT_NAME": agent.Name,
		"A3S_WORKSPACE":  "/workspace",
		"HOME":           "/root",
	}
	for k, v := range agent.Env {
		env[k] = v
	}
	return env
}

func copyNonEmptyMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	return model.CopyStringMap(in)
}

func parseAgentFileMode(raw string) (int, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 644, nil
	}
	s = strings.TrimPrefix(s, "0o")
	s = strings.TrimPrefix(s, "0O")
	if s == "" {
		return 0, nil
	}
	for _, r := range s {
		if r < '0' || r > '7' {
			return 0, fmt.Errorf("mode %q must contain only octal permission digits (for example 0644)", raw)
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n > 7777 {
		return 0, fmt.Errorf("mode %q is not a valid file mode (for example 0644)", raw)
	}
	return n, nil
}

func resolveAgentFilePath(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", fmt.Errorf("file path is required")
	}
	if strings.ContainsRune(p, '\x00') {
		return "", fmt.Errorf("file path contains a NUL byte")
	}
	if strings.HasPrefix(p, "/") {
		return path.Clean(p), nil
	}
	clean := path.Clean(p)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("file path %q escapes /workspace; use an absolute path if you need another location", raw)
	}
	return path.Join("/workspace", clean), nil
}

// ValidateAgentFiles checks all agent file paths and permission modes.
func ValidateAgentFiles(files []model.AgentFile) error {
	for i, f := range files {
		if _, err := resolveAgentFilePath(f.Path); err != nil {
			return fmt.Errorf("files[%d]: %w", i, err)
		}
		if _, err := parseAgentFileMode(f.Mode); err != nil {
			return fmt.Errorf("files[%d]: %w", i, err)
		}
	}
	return nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func sdkPlatform(p *model.AgentPlatform) *opensandbox.PlatformSpec {
	if p == nil {
		return nil
	}
	osName := strings.TrimSpace(p.OS)
	arch := strings.TrimSpace(p.Arch)
	if osName == "" && arch == "" {
		return nil
	}
	return &opensandbox.PlatformSpec{
		OS:   opensandbox.PlatformOS(osName),
		Arch: opensandbox.PlatformArch(arch),
	}
}

func (o *Orchestrator) uploadAgentFiles(ctx context.Context, sb *opensandbox.Sandbox, agent model.Agent) error {
	if len(agent.Files) == 0 {
		return nil
	}
	if err := ValidateAgentFiles(agent.Files); err != nil {
		return err
	}

	dirs := map[string]struct{}{}
	entries := make([]opensandbox.UploadFileEntry, 0, len(agent.Files))
	for _, f := range agent.Files {
		dest, err := resolveAgentFilePath(f.Path)
		if err != nil {
			return err
		}
		mode, err := parseAgentFileMode(f.Mode)
		if err != nil {
			return err
		}
		dirs[path.Dir(dest)] = struct{}{}
		entries = append(entries, opensandbox.UploadFileEntry{
			File: strings.NewReader(f.Content),
			Options: opensandbox.UploadFileOptions{
				FileName: path.Base(dest),
				Metadata: opensandbox.FileMetadata{
					Path:  dest,
					Owner: strings.TrimSpace(f.Owner),
					Group: strings.TrimSpace(f.Group),
					Mode:  mode,
				},
			},
		})
	}

	dirList := make([]string, 0, len(dirs))
	for d := range dirs {
		if d == "/" {
			continue
		}
		dirList = append(dirList, d)
	}
	if len(dirList) > 0 {
		sort.Strings(dirList)
		quoted := make([]string, len(dirList))
		for i, d := range dirList {
			quoted[i] = shellQuote(d)
		}
		if _, err := sb.RunCommand(ctx, "mkdir -p "+strings.Join(quoted, " "), nil); err != nil {
			return fmt.Errorf("create agent file directories: %w", err)
		}
	}
	if err := sb.UploadFiles(ctx, entries); err != nil {
		return fmt.Errorf("upload agent files: %w", err)
	}
	return nil
}

func (o *Orchestrator) uploadMessageAttachments(ctx context.Context, sb *opensandbox.Sandbox, sessionID, messageID string, attachments []model.Attachment) error {
	if len(attachments) == 0 {
		return nil
	}
	dir := path.Join("/workspace/.a3s/attachments", messageID)
	if _, err := sb.RunCommand(ctx, "mkdir -p "+shellQuote(dir), nil); err != nil {
		return fmt.Errorf("create attachment directory: %w", err)
	}
	entries := make([]opensandbox.UploadFileEntry, 0, len(attachments))
	for _, a := range attachments {
		name := filepath.Base(a.Name)
		serverPath := filepath.Join(filepath.Dir(o.cfg.StatePath), "attachments", sessionID, messageID, name)
		data, err := os.ReadFile(serverPath)
		if err != nil {
			return fmt.Errorf("read attachment %s: %w", a.Name, err)
		}
		dest := path.Join(dir, name)
		entries = append(entries, opensandbox.UploadFileEntry{
			File: strings.NewReader(string(data)),
			Options: opensandbox.UploadFileOptions{
				FileName: name,
				Metadata: opensandbox.FileMetadata{
					Path: dest,
					Mode: 644,
				},
			},
		})
	}
	if err := sb.UploadFiles(ctx, entries); err != nil {
		return fmt.Errorf("upload attachments: %w", err)
	}
	return nil
}

// SandboxConfigChanged reports whether two agent configs need different sandboxes.
func SandboxConfigChanged(old, updated model.Agent) bool {
	return old.Image != updated.Image ||
		!reflect.DeepEqual(old.Entrypoint, updated.Entrypoint) ||
		!reflect.DeepEqual(old.Env, updated.Env) ||
		!reflect.DeepEqual(old.Files, updated.Files) ||
		!reflect.DeepEqual(old.ResourceLimits, updated.ResourceLimits) ||
		!reflect.DeepEqual(old.ResourceRequests, updated.ResourceRequests) ||
		!reflect.DeepEqual(old.Metadata, updated.Metadata) ||
		!reflect.DeepEqual(old.Extensions, updated.Extensions) ||
		!reflect.DeepEqual(old.Platform, updated.Platform)
}
