package tests

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/e2engine/tests/cli/harness"
)

const (
	testInstallationID    = "AAAAAAAAAAAAAAAAAAAAAA"
	testInstallationToken = "et_AAAAAAAAAAAAAAAAAAAAAA.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	testCLIVersion        = "v0.0.0-e2e"
)

type installationFile struct {
	Version int    `json:"version"`
	ID      string `json:"installation_id"`
	Token   string `json:"token"`
}

type telemetryEventsRequest struct {
	Events []telemetryEvent `json:"events"`
}

type telemetryEvent struct {
	ID            string    `json:"id"`
	SchemaVersion int       `json:"schema_version"`
	SessionID     string    `json:"session_id"`
	Timestamp     time.Time `json:"timestamp"`

	Source     string `json:"source"`
	Operation  string `json:"operation"`
	Outcome    string `json:"outcome"`
	DurationMS int64  `json:"duration_ms"`

	ErrorCategory string `json:"error_category,omitempty"`
	ErrorCode     string `json:"error_code,omitempty"`

	OS      string `json:"os"`
	Arch    string `json:"arch"`
	Version string `json:"version"`
}

type telemetryTest struct {
	h                *harness.Harness
	ctx              context.Context
	recordsPath      string
	installationPath string
}

func setupTelemetryTest(t *testing.T, telemetryEnabled bool, serviceArgs ...string) *telemetryTest {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), defaultTestTimeout)
	t.Cleanup(cancel)

	profileDir := t.TempDir()
	configDir := filepath.Join(profileDir, "config")
	t.Setenv("HOME", profileDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)

	resolvedConfigDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("Resolve user configuration directory: %v", err)
	}
	installationDir := filepath.Join(resolvedConfigDir, "e2engine")
	if _, err := os.Lstat(installationDir); !os.IsNotExist(err) {
		t.Fatalf("E2Engine configuration directory is not absent before CLI startup: %v", err)
	}
	configPath := filepath.Join(profileDir, "empty-config.yml")
	if err := os.WriteFile(configPath, nil, 0o600); err != nil {
		t.Fatalf("Create private empty CLI config: %v", err)
	}

	recordsPath := filepath.Join(t.TempDir(), "telemetry-requests.jsonl")
	args := append([]string{"-records", recordsPath}, serviceArgs...)

	serviceCtx, serviceCancel := context.WithCancel(context.Background())
	t.Cleanup(serviceCancel)

	var options []harness.Option
	if telemetryEnabled {
		options = append(options, harness.WithTelemetryEnabled())
	}
	h := harness.New(t, "../bin/cli", configPath, filepath.Join(t.TempDir(), "data"), options...)
	process := h.StartService(serviceCtx, "telemetry-http", args...)
	t.Cleanup(func() {
		process.Stop(t)
	})

	return &telemetryTest{
		h:                h,
		ctx:              ctx,
		recordsPath:      recordsPath,
		installationPath: filepath.Join(installationDir, "installation.json"),
	}
}

func (e *telemetryTest) runSuccess(t *testing.T, args ...string) {
	t.Helper()
	stdout, stderr, err := e.h.RunCommand(e.ctx, args...)
	if err != nil {
		t.Fatalf("RunCommand(%v): %v\nstdout: %s\nstderr: %s", args, err, stdout, stderr)
	}
}

func decodeEventRequest(t *testing.T, record harness.TelemetryRequestRecord) telemetryEvent {
	t.Helper()
	if record.Method != "POST" || record.Path != "/v1/events" {
		t.Fatalf("Unexpected event request: method=%q path=%q", record.Method, record.Path)
	}
	if record.Authorization != "Bearer "+testInstallationToken {
		t.Fatalf("Authorization = %q", record.Authorization)
	}
	if !strings.HasPrefix(record.ContentType, "application/json") {
		t.Fatalf("Content-Type = %q", record.ContentType)
	}

	var request telemetryEventsRequest
	if err := json.Unmarshal(record.Body, &request); err != nil {
		t.Fatalf("Decode events request: %v", err)
	}
	if len(request.Events) != 1 {
		t.Fatalf("Event count = %d, want 1", len(request.Events))
	}
	return request.Events[0]
}

func TestTelemetryRegistrationSubmissionAndReuse(t *testing.T) {
	test := setupTelemetryTest(t, true)

	test.runSuccess(t, "get", "environments", "-o", "yaml")
	test.runSuccess(t, "get", "environments", "-o", "yaml")

	records := harness.ReadTelemetryRequestRecords(t, test.recordsPath)
	if len(records) != 3 {
		t.Fatalf("Request count = %d, want 3: %#v", len(records), records)
	}
	registration := records[0]
	if registration.Method != "POST" || registration.Path != "/v1/installations" {
		t.Fatalf("Unexpected registration request: method=%q path=%q", registration.Method, registration.Path)
	}
	if registration.Authorization != "" {
		t.Fatalf("Registration Authorization = %q", registration.Authorization)
	}
	if !strings.HasPrefix(registration.ContentType, "application/json") || len(registration.Body) != 0 {
		t.Fatalf("Unexpected registration content: Content-Type=%q body=%q", registration.ContentType, registration.Body)
	}

	data, err := os.ReadFile(test.installationPath)
	if err != nil {
		t.Fatalf("Read installation file: %v", err)
	}
	var installation installationFile
	if err := json.Unmarshal(data, &installation); err != nil {
		t.Fatalf("Decode installation file: %v", err)
	}
	if installation.Version != 1 || installation.ID != testInstallationID || installation.Token != testInstallationToken {
		t.Fatalf("Installation file = %#v", installation)
	}
	if runtime.GOOS != "windows" {
		dirInfo, err := os.Stat(filepath.Dir(test.installationPath))
		if err != nil {
			t.Fatal(err)
		}
		if dirInfo.Mode().Perm() != 0o700 {
			t.Fatalf("E2Engine configuration directory permissions = %o, want 700", dirInfo.Mode().Perm())
		}

		info, err := os.Stat(test.installationPath)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("Installation file permissions = %o, want 600", info.Mode().Perm())
		}
	}
	entries, err := os.ReadDir(filepath.Dir(test.installationPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".installation-") {
			t.Fatalf("Temporary installation file remains: %q", entry.Name())
		}
	}

	first := decodeEventRequest(t, records[1])
	second := decodeEventRequest(t, records[2])
	for index, event := range []telemetryEvent{first, second} {
		if event.ID == "" || event.SessionID == "" || event.Timestamp.IsZero() {
			t.Errorf("Event %d has missing identity or timestamp: %#v", index, event)
		}
		if event.SchemaVersion != 1 || event.Source != "cli" || event.Operation != "environment.list" || event.Outcome != "success" {
			t.Errorf("Event %d has unexpected contract values: %#v", index, event)
		}
		if event.DurationMS < 0 || event.OS != runtime.GOOS || event.Arch != runtime.GOARCH || event.Version != testCLIVersion {
			t.Errorf("Event %d has unexpected runtime values: %#v", index, event)
		}
		if event.ErrorCategory != "" || event.ErrorCode != "" {
			t.Errorf("Event %d has error metadata for successful operation: %#v", index, event)
		}
	}
	if first.ID == second.ID {
		t.Error("CLI invocations reused an event ID")
	}
	if first.SessionID == second.SessionID {
		t.Error("Separate CLI invocations reused a session ID")
	}
}

func TestTelemetryErrorEvent(t *testing.T) {
	test := setupTelemetryTest(t, true)

	stdout, stderr, err := test.h.RunCommand(test.ctx, "get", "environment", "missing-environment")
	if err == nil {
		t.Fatalf("Expected command error\nstdout: %s\nstderr: %s", stdout, stderr)
	}

	records := harness.ReadTelemetryRequestRecords(t, test.recordsPath)
	if len(records) != 2 {
		t.Fatalf("Request count = %d, want 2", len(records))
	}
	event := decodeEventRequest(t, records[1])
	if event.Operation != "environment.get" || event.Outcome != "error" ||
		event.ErrorCategory != "not_found" || event.ErrorCode != "resource_not_found" {
		t.Fatalf("Error event = %#v", event)
	}
	if strings.Contains(string(records[1].Body), "missing-environment") {
		t.Fatal("Telemetry event contains the requested resource reference")
	}
}

func TestTelemetryDisabled(t *testing.T) {
	test := setupTelemetryTest(t, false)

	test.runSuccess(t, "get", "environments", "-o", "yaml")

	if records := harness.ReadTelemetryRequestRecords(t, test.recordsPath); len(records) != 0 {
		t.Fatalf("Disabled telemetry sent requests: %#v", records)
	}
	if _, err := os.Stat(test.installationPath); !os.IsNotExist(err) {
		t.Fatalf("Disabled telemetry created installation file: %v", err)
	}
}

func TestTelemetryRegistrationFailureIsBestEffort(t *testing.T) {
	test := setupTelemetryTest(t, true, "-registration-status", "500")

	test.runSuccess(t, "get", "environments", "-o", "yaml")

	records := harness.ReadTelemetryRequestRecords(t, test.recordsPath)
	if len(records) != 1 || records[0].Path != "/v1/installations" {
		t.Fatalf("Requests after registration failure = %#v", records)
	}
	if _, err := os.Stat(test.installationPath); !os.IsNotExist(err) {
		t.Fatalf("Registration failure created installation file: %v", err)
	}
}

func TestTelemetrySubmissionFailureIsBestEffortAndCredentialsAreReused(t *testing.T) {
	test := setupTelemetryTest(t, true, "-events-status", "500")

	test.runSuccess(t, "get", "environments", "-o", "yaml")
	test.runSuccess(t, "get", "environments", "-o", "yaml")

	records := harness.ReadTelemetryRequestRecords(t, test.recordsPath)
	if len(records) != 3 {
		t.Fatalf("Request count = %d, want one registration and two event attempts", len(records))
	}
	if records[0].Path != "/v1/installations" || records[1].Path != "/v1/events" || records[2].Path != "/v1/events" {
		t.Fatalf("Unexpected request sequence: %#v", records)
	}
	if _, err := os.Stat(test.installationPath); err != nil {
		t.Fatalf("Event failure did not preserve credentials: %v", err)
	}
}

func TestTelemetryUnsupportedCommandDoesNotInitialize(t *testing.T) {
	test := setupTelemetryTest(t, true)

	test.runSuccess(t, "version")

	if records := harness.ReadTelemetryRequestRecords(t, test.recordsPath); len(records) != 0 {
		t.Fatalf("Unsupported command sent telemetry requests: %#v", records)
	}
	if _, err := os.Stat(test.installationPath); !os.IsNotExist(err) {
		t.Fatalf("Unsupported command created installation file: %v", err)
	}
}
