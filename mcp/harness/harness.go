package harness

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const testTimeout = 60 * time.Second

type Options struct {
	DataDir          string
	ProfileDir       string
	TelemetryEnabled bool
}

type Harness struct {
	Session    *mcp.ClientSession
	Context    context.Context
	DataDir    string
	ProfileDir string
	stderr     lockedBuffer
	cancel     context.CancelFunc
}

type lockedBuffer struct {
	mu sync.Mutex
	bytes.Buffer
}

func (b *lockedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Buffer.Write(data)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Buffer.String()
}

func New(t *testing.T, options Options) *Harness {
	t.Helper()

	if options.DataDir == "" {
		options.DataDir = t.TempDir()
	}
	if options.ProfileDir == "" {
		options.ProfileDir = t.TempDir()
	}
	for _, dir := range []string{options.DataDir, options.ProfileDir} {
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Fatalf("make MCP test directory private %q: %v", dir, err)
		}
	}
	configPath := filepath.Join(options.ProfileDir, "mcp-config.yml")
	if err := os.WriteFile(configPath, []byte("{}\n"), 0o600); err != nil {
		t.Fatalf("create private MCP config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	path, err := filepath.Abs("../bin/mcp")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	h := &Harness{
		Context:    ctx,
		DataDir:    options.DataDir,
		ProfileDir: options.ProfileDir,
		cancel:     cancel,
	}
	cmd := exec.CommandContext(ctx, path)
	disabled := "1"
	if options.TelemetryEnabled {
		disabled = "0"
	}
	configDir := filepath.Join(options.ProfileDir, "config")
	cmd.Env = append(os.Environ(),
		"HOME="+options.ProfileDir,
		"XDG_CONFIG_HOME="+configDir,
		"APPDATA="+configDir,
		"E2ENGINE_DATA_DIR="+options.DataDir,
		"E2ENGINE_MCP_CONFIG_PATH="+configPath,
		"E2ENGINE_MCP_TELEMETRY_DISABLED="+disabled,
		"E2ENGINE_TELEMETRY_DISABLED="+disabled,
	)
	cmd.Stderr = &h.stderr
	client := mcp.NewClient(&mcp.Implementation{Name: "e2engine-tests", Version: "v0.0.0-e2e"}, nil)
	h.Session, err = client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		cancel()
		t.Fatalf("connect to MCP binary: %v\nstderr: %s", err, h.stderr.String())
	}
	t.Cleanup(func() {
		if err := h.Close(); err != nil {
			t.Errorf("close MCP session: %v\nstderr: %s", err, h.stderr.String())
		}
	})
	return h
}

func (h *Harness) Close() error {
	err := h.Session.Close()
	h.cancel()
	return err
}

func (h *Harness) CallTool(name string, arguments map[string]any) (*mcp.CallToolResult, error) {
	return h.Session.CallTool(h.Context, &mcp.CallToolParams{Name: name, Arguments: arguments})
}

func (h *Harness) ListTools() (*mcp.ListToolsResult, error) {
	return h.Session.ListTools(h.Context, &mcp.ListToolsParams{})
}

func (h *Harness) Stderr() string { return h.stderr.String() }
