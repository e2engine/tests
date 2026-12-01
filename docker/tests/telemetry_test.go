package tests

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/e2engine/tests/docker/harness"
)

const dockerTelemetryToken = "et_AAAAAAAAAAAAAAAAAAAAAA.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

type telemetryRecord struct {
	Method        string          `json:"method"`
	Path          string          `json:"path"`
	Authorization string          `json:"authorization"`
	ContentType   string          `json:"content_type"`
	Body          json.RawMessage `json:"body"`
}

type telemetryEvent struct {
	ID            string    `json:"id"`
	SchemaVersion int       `json:"schema_version"`
	SessionID     string    `json:"session_id"`
	Timestamp     time.Time `json:"timestamp"`
	Source        string    `json:"source"`
	Operation     string    `json:"operation"`
	Outcome       string    `json:"outcome"`
	Version       string    `json:"version"`
}

func TestTelemetryRegistrationSubmissionAndReuse(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTestTimeout)
	defer cancel()

	h := harness.New(t, "", "e2engine-telemetry-network", harness.WithTelemetryEnabled())
	service := h.StartService(ctx, "telemetry-http", "-address", ":9000", "-records", "/requests.jsonl")
	t.Cleanup(func() { service.Stop(t) })

	for range 2 {
		stdout, stderr, err := h.RunCommand(ctx, "get", "environments", "-o", "yaml")
		if err != nil {
			t.Fatalf("list environments: %v\nstdout: %s\nstderr: %s", err, stdout, stderr)
		}
	}

	recordsPath := filepath.Join(t.TempDir(), "requests.jsonl")
	if output, err := exec.CommandContext(ctx, "docker", "cp", "telemetry-http:/requests.jsonl", recordsPath).CombinedOutput(); err != nil {
		t.Fatalf("copy telemetry requests from mock container: %v\noutput: %s", err, output)
	}
	file, err := os.Open(recordsPath)
	if err != nil {
		t.Fatal(err)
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
	if len(records) != 3 {
		t.Fatalf("telemetry request count = %d, want one registration and two events", len(records))
	}
	if records[0].Method != "POST" || records[0].Path != "/v1/installations" || records[0].Authorization != "" {
		t.Fatalf("registration request = %#v", records[0])
	}

	events := make([]telemetryEvent, 0, len(records)-1)
	for _, record := range records[1:] {
		if record.Method != "POST" || record.Path != "/v1/events" ||
			record.Authorization != "Bearer "+dockerTelemetryToken ||
			!strings.HasPrefix(record.ContentType, "application/json") {
			t.Fatalf("event request has unexpected method, path, authorization or content type: %#v", record)
		}
		var request struct {
			Events []telemetryEvent `json:"events"`
		}
		if err := json.Unmarshal(record.Body, &request); err != nil {
			t.Fatalf("decode event request: %v", err)
		}
		if len(request.Events) != 1 {
			t.Fatalf("events in request = %d, want 1", len(request.Events))
		}
		event := request.Events[0]
		if event.ID == "" || event.SessionID == "" || event.Timestamp.IsZero() ||
			event.SchemaVersion != 1 || event.Source != "cli" ||
			event.Operation != "environment.list" || event.Outcome != "success" ||
			event.Version != "v0.0.0-e2e" {
			t.Fatalf("unexpected telemetry event: %#v", event)
		}
		events = append(events, event)
	}
	if events[0].ID == events[1].ID || events[0].SessionID == events[1].SessionID {
		t.Fatalf("separate CLI invocations reused event or session ID: %#v", events)
	}
}
