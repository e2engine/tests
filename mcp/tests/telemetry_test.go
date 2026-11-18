package tests

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/e2engine/tests/mcp/harness"
)

const (
	telemetryAddress = "127.0.0.1:39093"
	telemetryToken   = "et_AAAAAAAAAAAAAAAAAAAAAA.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

type telemetryRecord struct {
	Method        string          `json:"method"`
	Path          string          `json:"path"`
	ContentType   string          `json:"content_type"`
	Authorization string          `json:"authorization"`
	Body          json.RawMessage `json:"body"`
}

type telemetryEvent struct {
	ID            string    `json:"id"`
	SessionID     string    `json:"session_id"`
	SchemaVersion int       `json:"schema_version"`
	Timestamp     time.Time `json:"timestamp"`
	Source        string    `json:"source"`
	Operation     string    `json:"operation"`
	Outcome       string    `json:"outcome"`
	ErrorCategory string    `json:"error_category"`
	ErrorCode     string    `json:"error_code"`
	OS            string    `json:"os"`
	Arch          string    `json:"arch"`
	Version       string    `json:"version"`
}

type telemetryFixture struct {
	options          harness.Options
	recordsPath      string
	installationPath string
}

func startTelemetryFixture(t *testing.T, enabled bool, mockArgs ...string) telemetryFixture {
	t.Helper()
	profileDir := t.TempDir()
	configDir := filepath.Join(profileDir, "config")
	t.Setenv("HOME", profileDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("resolve isolated user config directory: %v", err)
	}
	installationPath := filepath.Join(userConfigDir, "e2engine", "installation.json")
	recordsPath := filepath.Join(t.TempDir(), "requests.jsonl")
	args := append([]string{"-address", telemetryAddress, "-records", recordsPath}, mockArgs...)
	mockCtx, cancelMock := context.WithCancel(context.Background())
	cmd := exec.CommandContext(mockCtx, "../../services/bin/telemetry-http", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		cancelMock()
		t.Fatalf("start telemetry HTTP mock: %v", err)
	}
	t.Cleanup(func() {
		defer cancelMock()
		if cmd.Process == nil {
			return
		}
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			_ = cmd.Process.Kill()
		}
		if err := cmd.Wait(); err != nil {
			t.Errorf("telemetry HTTP mock exited: %v\nstderr: %s", err, stderr.String())
		}
	})
	client := &http.Client{Timeout: 100 * time.Millisecond}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+telemetryAddress+"/health", nil)
	if err != nil {
		t.Fatalf("create telemetry health request: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		response, err := client.Do(request)
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("telemetry HTTP mock did not become ready: %v\nstderr: %s", err, stderr.String())
		}
		time.Sleep(25 * time.Millisecond)
	}
	return telemetryFixture{
		options: harness.Options{
			DataDir: t.TempDir(), ProfileDir: profileDir, TelemetryEnabled: enabled,
		},
		recordsPath: recordsPath, installationPath: installationPath,
	}
}

func (f telemetryFixture) records(t *testing.T) []telemetryRecord {
	t.Helper()
	file, err := os.Open(f.recordsPath)
	if err != nil {
		t.Fatalf("open telemetry request records: %v", err)
	}
	defer file.Close()
	var records []telemetryRecord
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var record telemetryRecord
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("decode telemetry request record: %v", err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("read telemetry request records: %v", err)
	}
	return records
}

func eventFromRecord(t *testing.T, record telemetryRecord) telemetryEvent {
	t.Helper()
	if record.Method != "POST" || record.Path != "/v1/events" {
		t.Fatalf("event request = %s %s", record.Method, record.Path)
	}
	if record.Authorization != "Bearer "+telemetryToken || !strings.HasPrefix(record.ContentType, "application/json") {
		t.Fatalf("event request has unexpected authentication or content type: %#v", record)
	}
	var request struct {
		Events []telemetryEvent `json:"events"`
	}
	if err := json.Unmarshal(record.Body, &request); err != nil {
		t.Fatalf("decode telemetry events: %v", err)
	}
	if len(request.Events) != 1 {
		t.Fatalf("events per request = %d, want 1", len(request.Events))
	}
	return request.Events[0]
}

func TestMCPTelemetryRegistrationAndReuse(t *testing.T) {
	fixture := startTelemetryFixture(t, true)
	first := harness.New(t, fixture.options)
	callSuccess(t, first, "environment_list", nil)
	callError(t, first, "environment_get", map[string]any{"ref": "missing-environment"}, "not found")
	if err := first.Close(); err != nil {
		t.Fatalf("close first MCP process: %v", err)
	}
	second := harness.New(t, fixture.options)
	callSuccess(t, second, "environment_list", nil)

	records := fixture.records(t)
	if len(records) != 4 {
		t.Fatalf("telemetry requests = %d, want registration and three events: %#v", len(records), records)
	}
	if records[0].Method != "POST" || records[0].Path != "/v1/installations" || records[0].Authorization != "" {
		t.Fatalf("registration request = %#v", records[0])
	}
	data, err := os.ReadFile(fixture.installationPath)
	if err != nil {
		t.Fatalf("read shared installation credentials: %v", err)
	}
	var installation struct {
		Version int    `json:"version"`
		ID      string `json:"installation_id"`
		Token   string `json:"token"`
	}
	if err := json.Unmarshal(data, &installation); err != nil {
		t.Fatalf("decode installation credentials: %v", err)
	}
	if installation.Version != 1 || installation.ID == "" || installation.Token != telemetryToken {
		t.Fatalf("unexpected installation credentials: version=%d id=%q token matches=%v", installation.Version, installation.ID, installation.Token == telemetryToken)
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(fixture.installationPath); err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("installation file permissions: info=%v err=%v", info, err)
		}
	}
	events := make([]telemetryEvent, 0, len(records)-1)
	for _, record := range records[1:] {
		events = append(events, eventFromRecord(t, record))
	}
	for i, event := range events {
		if event.ID == "" || event.SessionID == "" || event.Timestamp.IsZero() || event.SchemaVersion != 1 ||
			event.Source != "mcp" || event.OS != runtime.GOOS || event.Arch != runtime.GOARCH || event.Version != "v0.0.0-e2e" {
			t.Errorf("event %d has unexpected identity or runtime fields: %#v", i, event)
		}
	}
	if events[0].Operation != "environment.list" || events[0].Outcome != "success" ||
		events[1].Operation != "environment.get" || events[1].Outcome != "error" ||
		events[1].ErrorCategory != "not_found" || events[1].ErrorCode != "resource_not_found" ||
		events[2].Operation != "environment.list" || events[2].Outcome != "success" {
		t.Fatalf("unexpected telemetry outcomes: %#v", events)
	}
	if events[0].ID == events[1].ID || events[0].SessionID != events[1].SessionID || events[0].SessionID == events[2].SessionID {
		t.Fatalf("MCP event/session identity mismatch: %#v", events)
	}
	if strings.Contains(string(records[2].Body), "missing-environment") {
		t.Fatal("event payload contains requested resource reference")
	}
}

func TestMCPTelemetryDisabled(t *testing.T) {
	fixture := startTelemetryFixture(t, false)
	h := harness.New(t, fixture.options)
	callSuccess(t, h, "environment_list", nil)
	if records := fixture.records(t); len(records) != 0 {
		t.Fatalf("disabled telemetry sent requests: %#v", records)
	}
	if _, err := os.Stat(fixture.installationPath); !os.IsNotExist(err) {
		t.Fatalf("disabled telemetry created credentials: %v", err)
	}
}

func TestMCPTelemetryRegistrationFailureIsBestEffort(t *testing.T) {
	fixture := startTelemetryFixture(t, true, "-registration-status", "500")
	h := harness.New(t, fixture.options)
	callSuccess(t, h, "environment_list", nil)
	records := fixture.records(t)
	if len(records) != 1 || records[0].Path != "/v1/installations" {
		t.Fatalf("requests after failed registration = %#v", records)
	}
	if _, err := os.Stat(fixture.installationPath); !os.IsNotExist(err) {
		t.Fatalf("failed registration created credentials: %v", err)
	}
}

func TestMCPTelemetrySubmissionFailureIsBestEffort(t *testing.T) {
	fixture := startTelemetryFixture(t, true, "-events-status", "500")
	h := harness.New(t, fixture.options)
	for range 2 {
		callSuccess(t, h, "environment_list", nil)
	}
	records := fixture.records(t)
	if len(records) != 3 || records[0].Path != "/v1/installations" ||
		records[1].Path != "/v1/events" || records[2].Path != "/v1/events" {
		t.Fatalf("requests after failed event sends = %#v", records)
	}
	if _, err := os.Stat(fixture.installationPath); err != nil {
		t.Fatalf("failed event send lost credentials: %v", err)
	}
}
