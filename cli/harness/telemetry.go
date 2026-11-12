package harness

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
	"time"
)

type TelemetryRequestRecord struct {
	ReceivedAt    time.Time       `json:"received_at"`
	Method        string          `json:"method"`
	Path          string          `json:"path"`
	ContentType   string          `json:"content_type,omitempty"`
	Authorization string          `json:"authorization,omitempty"`
	Body          json.RawMessage `json:"body,omitempty"`
}

func ReadTelemetryRequestRecords(t *testing.T, path string) []TelemetryRequestRecord {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("Open telemetry request records: %v", err)
	}
	defer file.Close()

	var records []TelemetryRequestRecord
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var record TelemetryRequestRecord
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("Decode telemetry request record: %v", err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("Read telemetry request records: %v", err)
	}
	return records
}
