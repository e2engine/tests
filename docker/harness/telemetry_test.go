package harness

import (
	"strings"
	"testing"
)

func TestTelemetryOption(t *testing.T) {
	tests := []struct {
		name    string
		option  Option
		wantEnv string
	}{
		{name: "disabled by default", wantEnv: "E2ENGINE_TELEMETRY_DISABLED=1"},
		{name: "explicitly enabled", option: WithTelemetryEnabled(), wantEnv: "E2ENGINE_TELEMETRY_DISABLED=0"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := &Harness{
				configPath: "/tmp/config.yml",
				dataDir:    "/tmp/data",
				dataVolume: "e2engine-test-data",
				network:    "e2engine-test-network",
			}
			if test.option != nil {
				test.option(h)
			}
			args := h.commandArgs("version")
			var telemetrySettings []string
			for i := 0; i+1 < len(args); i++ {
				if args[i] == "-e" && strings.HasPrefix(args[i+1], "E2ENGINE_TELEMETRY_DISABLED=") {
					telemetrySettings = append(telemetrySettings, args[i+1])
				}
			}
			if len(telemetrySettings) != 1 || telemetrySettings[0] != test.wantEnv {
				t.Fatalf("container telemetry settings = %v, want [%s]", telemetrySettings, test.wantEnv)
			}
		})
	}
}
