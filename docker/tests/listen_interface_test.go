package tests

import (
	"context"
	"testing"

	"github.com/e2engine/core/model"

	"github.com/e2engine/tests/docker/harness"
)

func TestListenInterfaceAll(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTestTimeout)
	defer cancel()

	h := harness.New(t, "", "e2engine-network", harness.WithHostname("e2engine"))
	environmentID := h.CreateEnvironment(ctx, "direct-mocked-http", "../data/direct/direct-mocked-http.env.yml")
	testID := h.CreateTest(ctx, "listen-all-http", "../data/direct/listen-all-http.test.yml")

	executionID := h.RunTest(ctx, testID, environmentID, "--listen-interface", "0.0.0.0")
	execution := h.GetTestExecution(ctx, executionID)
	if execution.Status != model.ExecutionStatusPassed {
		t.Fatalf("mocked service was not reachable through the container network address: status=%s, summary=%+v", execution.Status, execution.Summary)
	}
}
