package tests

import (
	"context"
	"path"
	"testing"

	"github.com/e2engine/tests/cli/harness"
)

// Routing tests intentionally invoke E2Engine's proxy directly to verify
// hostname resolution and upstream forwarding without requiring a SUT.

func TestRouting(t *testing.T) {
	dataDir := "../data/routing"

	tests := []struct {
		name            string
		specName        string
		services        []string
		env             map[string]string
		checkParams     func(id string) *checkTestExecutionParams
		listenInterface string
	}{
		{
			name:     "real-http-target",
			specName: "real-http-target",
			services: []string{
				"ok-http",
			},
			checkParams: func(id string) *checkTestExecutionParams {
				return &checkTestExecutionParams{
					useHTTPRequestHeaders: map[string]string{
						"E2engine-Test-Execution-Id": id,
					},
				}
			},
		},
		{
			name:     "real-grpc-target",
			specName: "real-grpc-target",
			services: []string{
				"ok-grpc",
			},
			checkParams: func(id string) *checkTestExecutionParams {
				return &checkTestExecutionParams{
					useGRPCRequestMetadata: map[string]string{
						"e2engine-test-execution-id": id,
					},
				}
			},
		},
		{
			name:     "real-http-target-socket",
			specName: "real-http-target",
			services: []string{
				"ok-http",
			},
			env: map[string]string{
				"E2ENGINE_TRANSPORT_KIND":    "socket",
				"E2ENGINE_TRANSPORT_ADDRESS": "127.0.0.1:19001",
			},
			checkParams: func(id string) *checkTestExecutionParams {
				return &checkTestExecutionParams{
					useHTTPRequestHeaders: map[string]string{
						"E2engine-Test-Execution-Id": id,
					},
				}
			},
		},
		{
			name:     "real-grpc-target-socket",
			specName: "real-grpc-target",
			services: []string{
				"ok-grpc",
			},
			env: map[string]string{
				"E2ENGINE_TRANSPORT_KIND":    "socket",
				"E2ENGINE_TRANSPORT_ADDRESS": "127.0.0.1:19002",
			},
			checkParams: func(id string) *checkTestExecutionParams {
				return &checkTestExecutionParams{
					useGRPCRequestMetadata: map[string]string{
						"e2engine-test-execution-id": id,
					},
				}
			},
		},
		{
			name:            "real-http-listen-loopback",
			specName:        "real-http-target",
			services:        []string{"ok-http"},
			listenInterface: "127.0.0.1",
			checkParams: func(id string) *checkTestExecutionParams {
				return &checkTestExecutionParams{
					useHTTPRequestHeaders: map[string]string{
						"E2engine-Test-Execution-Id": id,
					},
				}
			},
		},
		{
			name:            "real-http-listen-all",
			specName:        "real-http-target",
			services:        []string{"ok-http"},
			listenInterface: "0.0.0.0",
			checkParams: func(id string) *checkTestExecutionParams {
				return &checkTestExecutionParams{
					useHTTPRequestHeaders: map[string]string{
						"E2engine-Test-Execution-Id": id,
					},
				}
			},
		},
		{
			name:            "real-http-listen-all-socket",
			specName:        "real-http-target",
			services:        []string{"ok-http"},
			listenInterface: "0.0.0.0",
			env: map[string]string{
				"E2ENGINE_TRANSPORT_KIND":    "socket",
				"E2ENGINE_TRANSPORT_ADDRESS": "127.0.0.1:19002",
			},
			checkParams: func(id string) *checkTestExecutionParams {
				return &checkTestExecutionParams{
					useHTTPRequestHeaders: map[string]string{
						"E2engine-Test-Execution-Id": id,
					},
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(
				context.Background(),
				defaultTestTimeout,
			)
			defer cancel()

			serviceCtx, serviceCancel := context.WithCancel(
				context.Background(),
			)
			t.Cleanup(serviceCancel)

			for key, value := range test.env {
				t.Setenv(key, value)
			}

			h := harness.New(
				t,
				"../bin/cli",
				"",
				path.Join(t.TempDir(), "data"),
			)

			for _, service := range test.services {
				s := h.StartService(serviceCtx, service)
				t.Cleanup(func() {
					s.Stop(t)
				})
			}

			environmentID := h.CreateEnvironment(
				ctx,
				test.specName,
				path.Join(
					dataDir,
					test.specName+".env.yml",
				),
			)

			testID := h.CreateTest(
				ctx,
				test.specName,
				path.Join(
					dataDir,
					test.specName+".test.yml",
				),
			)

			t.Setenv("E2ENGINE_RUNNER_WORKER_REPORTER_DUMP_PAYLOAD", "true")

			args := []string{
				"--host",
				"gateway-host=127.0.0.1",
			}

			if test.listenInterface != "" {
				args = append(
					args,
					"--listen-interface",
					test.listenInterface,
				)
			}

			testExecutionID := h.RunTest(
				ctx,
				testID,
				environmentID,
				args...,
			)

			actualTestExecution := h.GetTestExecution(
				ctx,
				testExecutionID,
			)

			var checkParams *checkTestExecutionParams

			if test.checkParams != nil {
				checkParams = test.checkParams(testExecutionID)
			}

			checkTestExecution(
				t,
				testExecutionID,
				environmentID,
				testID,
				path.Join(dataDir, test.specName+".yml"),
				&actualTestExecution,
				checkParams,
			)
		})
	}
}

func TestRouting_InvalidListenInterface(t *testing.T) {
	dataDir := "../data/routing"

	ctx, cancel := context.WithTimeout(
		context.Background(),
		defaultTestTimeout,
	)
	defer cancel()

	serviceCtx, serviceCancel := context.WithCancel(
		context.Background(),
	)
	t.Cleanup(serviceCancel)

	h := harness.New(
		t,
		"../bin/cli",
		"",
		path.Join(t.TempDir(), "data"),
	)

	s := h.StartService(serviceCtx, "ok-http")
	t.Cleanup(func() {
		s.Stop(t)
	})

	environmentID := h.CreateEnvironment(
		ctx,
		"real-http-target",
		path.Join(
			dataDir,
			"real-http-target.env.yml",
		),
	)

	testID := h.CreateTest(
		ctx,
		"real-http-target",
		path.Join(
			dataDir,
			"real-http-target.test.yml",
		),
	)

	stdout, stderr, err := h.RunCommand(
		ctx,
		"run",
		"test",
		"--listen-interface",
		"not-an-ip-address",
		testID,
		environmentID,
	)
	if err == nil {
		t.Fatalf("expected error due to invalid listen interface, but got none. stdout: %s, stderr: %s", stdout, stderr)
	}

	expectedStderr := "cannot initialize service, cause: cannot load config, " +
		"cause: - Field \"Runtime.E2EngineListenInterface\": " +
		"rule \"ip\": invalid E2Engine listen interface IP address\n"
	if stderr != expectedStderr {
		t.Fatalf("incorrect stderr, got: %s, want: %s", stderr, expectedStderr)
	}

	if stdout != "" {
		t.Fatalf("expected no stdout output, got: %s", stdout)
	}
}
