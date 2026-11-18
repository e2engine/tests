package harness

import (
	"context"
	"fmt"
	"os"
	"testing"
)

func TestTelemetryOption(t *testing.T) {
	tests := []struct {
		name      string
		inherited string
		option    Option
		want      string
	}{
		{name: "disabled by default", inherited: "0", want: "1"},
		{name: "explicitly enabled", inherited: "1", option: WithTelemetryEnabled(), want: "0"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("E2ENGINE_HARNESS_CHILD", "1")
			t.Setenv("E2ENGINE_TELEMETRY_DISABLED", test.inherited)
			var options []Option
			if test.option != nil {
				options = append(options, test.option)
			}
			h := New(t, os.Args[0], "", "", options...)
			stdout, stderr, err := h.RunCommand(context.Background(), "-test.run=TestTelemetryOptionChild")
			if err != nil {
				t.Fatalf("run helper process: %v\nstderr: %s", err, stderr)
			}
			if stdout != test.want {
				t.Fatalf("child telemetry disabled = %q, want %q", stdout, test.want)
			}
		})
	}
}

func TestTelemetryOptionChild(t *testing.T) {
	if os.Getenv("E2ENGINE_HARNESS_CHILD") != "1" {
		return
	}
	_, _ = fmt.Fprint(os.Stdout, os.Getenv("E2ENGINE_TELEMETRY_DISABLED"))
	os.Exit(0)
}
