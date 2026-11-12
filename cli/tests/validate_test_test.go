package tests

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/e2engine/tests/cli/harness"
)

func TestValidateTest(t *testing.T) {
	tests := []struct {
		name        string
		stdout      string
		stderr      string
		expectError bool
	}{
		{
			name:   "invalid-resource-kind",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Kind, " +
				"validation: invalid kind",
			expectError: true,
		},
		{
			name:        "request-missing",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP, Spec.Request.GRPC, " +
				"validation: request must contain exactly one of http or grpc",
			expectError: true,
		},
		{
			name:        "request-http-and-grpc",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP, Spec.Request.GRPC, " +
				"validation: request must contain exactly one of http or grpc",
			expectError: true,
		},
		{
			name:        "expect-missing",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.HTTP, Spec.Expect.GRPC, " +
				"validation: expect must contain exactly one of http or grpc",
			expectError: true,
		},
		{
			name:        "expect-http-and-grpc",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.HTTP, Spec.Expect.GRPC, " +
				"validation: expect must contain exactly one of http or grpc",
			expectError: true,
		},
		{
			name:        "request-expect-protocol-mismatch",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP, Spec.Expect.HTTP, " +
				"validation: request and expect protocols must match",
			expectError: true,
		},
		{
			name:        "empty-tag",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Tags[0], " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "tag-too-long",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Tags[0], " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: length, rule.param.value: 200",
			expectError: true,
		},
		{
			name:        "http-request-invalid-method",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.Method, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, " +
				"rule.param.value: GET,POST,PUT,DELETE,PATCH,OPTIONS,HEAD",
			expectError: true,
		},
		{
			name:        "http-request-empty-url",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.URL, " +
				"validation: target must be a valid HTTP URL",
			expectError: true,
		},
		{
			name:        "http-request-invalid-url",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.URL, " +
				"validation: target must be a valid HTTP URL",
			expectError: true,
		},
		{
			name:        "http-request-invalid-scheme",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.URL, " +
				"validation: target URL scheme must be http or https",
			expectError: true,
		},
		{
			name:        "http-request-no-host",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.URL, " +
				"validation: target URL host must not be empty",
			expectError: true,
		},
		{
			name:        "http-request-invalid-json",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.BodyJSON, " +
				"validation: value must contain valid JSON",
			expectError: true,
		},
		{
			name:        "http-expect-status-too-low",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.HTTP.StatusCode, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: value, rule.param.value: 100",
			expectError: true,
		},
		{
			name:        "http-expect-status-too-high",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.HTTP.StatusCode, " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: value, rule.param.value: 599",
			expectError: true,
		},
		{
			name:        "http-expect-invalid-json",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.HTTP.BodyJSON, " +
				"validation: value must contain valid JSON",
			expectError: true,
		},
		{
			name:        "grpc-request-invalid-target",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.GRPC.Target, " +
				"validation: network address must be in host:port form",
			expectError: true,
		},
		{
			name:        "grpc-request-empty-service",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.GRPC.Service, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "grpc-request-empty-method",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.GRPC.Method, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "grpc-expect-empty-status",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.GRPC.Status, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, " +
				"rule.param.value: OK,Canceled,Unknown,InvalidArgument,DeadlineExceeded,NotFound," +
				"AlreadyExists,PermissionDenied,ResourceExhausted,FailedPrecondition,Aborted," +
				"OutOfRange,Unimplemented,Internal,Unavailable,DataLoss,Unauthenticated",
			expectError: true,
		},
		{
			name:        "call-no-protocol",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0], " +
				"validation: call expectation must contain exactly one of http or grpc",
			expectError: true,
		},
		{
			name:        "call-http-and-grpc",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0], " +
				"validation: call expectation must contain exactly one of http or grpc",
			expectError: true,
		},
		{
			name:        "call-service-id-too-short",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0].ServiceID, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 3",
			expectError: true,
		},
		{
			name:        "call-service-id-too-long",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0].ServiceID, " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: length, rule.param.value: 200",
			expectError: true,
		},
		{
			name:        "call-negative-count",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0].Count, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: value, rule.param.value: 0",
			expectError: true,
		},
		{
			name:        "call-http-invalid-method",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0].HTTP.Method, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, " +
				"rule.param.value: GET,POST,PUT,DELETE,PATCH,OPTIONS,HEAD",
			expectError: true,
		},
		{
			name:        "call-http-empty-path",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0].HTTP.Path, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "call-http-invalid-json",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0].HTTP.BodyJSON, " +
				"validation: value must contain valid JSON",
			expectError: true,
		},
		{
			name:        "call-grpc-empty-service",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0].GRPC.Service, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "call-grpc-empty-method",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0].GRPC.Method, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "call-count-zero",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "http-expect-status-min",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "http-expect-status-max",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "service-id-min-length",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "service-id-max-length",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name: "duplicate-tag",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Tags[1], " +
				"validation: test tags must be unique, test.tag: tag",
			expectError: true,
		},
		{
			name:        "tag-min-length",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "tag-max-length",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "http-url-http",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "http-url-https",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "http-request-valid-json-scalar",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "http-request-all-optional-fields-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "http-call-all-optional-fields-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "grpc-request-all-optional-fields-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "http-request-valid-json-array",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "grpc-expect-invalid-status",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.GRPC.Status, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, " +
				"rule.param.value: OK,Canceled,Unknown,InvalidArgument,DeadlineExceeded,NotFound," +
				"AlreadyExists,PermissionDenied,ResourceExhausted,FailedPrecondition,Aborted," +
				"OutOfRange,Unimplemented,Internal,Unavailable,DataLoss,Unauthenticated",
			expectError: true,
		},
		{
			name:        "http-expect-valid-json-null",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "grpc-minimal-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "grpc-call-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "grpc-request-message-omitted-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "grpc-call-message-omitted-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "call-count-omitted-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "grpc-expect-message-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "grpc-call-all-optional-fields-valid",
			stdout:      "Test spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:   "http-request-both-bodies",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP, " +
				"validation: HTTP request cannot have both body and body_json set",
			expectError: true,
		},
		{
			name:   "http-expect-both-bodies",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.HTTP, " +
				"validation: HTTP response pattern cannot have both body and body_json set",
			expectError: true,
		},
		{
			name:   "http-call-both-bodies",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0], " +
				"validation: HTTP request pattern cannot have both body and body_json set",
			expectError: true,
		},
		{
			name:   "http-call-invalid-path",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Expect.Calls[0], " +
				"validation: invalid HTTP request path",
			expectError: true,
		},
		{
			name:   "http-request-url-with-userinfo",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.URL, " +
				"validation: target URL must not contain user info",
			expectError: true,
		},
		{
			name:   "http-request-url-with-query",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.URL, " +
				"validation: target URL must not contain query parameters or fragment",
			expectError: true,
		},
		{
			name:   "http-request-url-invalid-port",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.HTTP.URL, " +
				"validation: target URL port must be an integer between 1 and 65535",
			expectError: true,
		},
		{
			name:   "grpc-request-invalid-port",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.GRPC.Target, " +
				"validation: network address port must be an integer between 1 and 65535",
			expectError: true,
		},
		{
			name:   "grpc-request-empty-host",
			stdout: "",
			stderr: "invalid spec, spec.kind: test, " +
				"fields: Spec.Request.GRPC.Target, " +
				"validation: network address host must not be empty",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), defaultTestTimeout)
			defer cancel()

			h := harness.New(t, "../bin/cli", "", "")

			stdout, stderr, err := h.RunCommand(
				ctx,
				"validate",
				"test",
				filepath.Join("../data/validate-test/", tt.name+".yml"),
			)

			if tt.expectError {
				if err == nil {
					t.Fatalf(
						"Expected an error but got none\nstdout: %s\nstderr: %s",
						stdout,
						stderr,
					)
				}
			} else {
				if err != nil {
					t.Fatalf(
						"RunCommand failed: %v\nstdout: %s\nstderr: %s",
						err,
						stdout,
						stderr,
					)
				}
			}

			if strings.TrimSpace(stdout) != strings.TrimSpace(tt.stdout) {
				t.Errorf("Expected stdout: %q, got: %q", tt.stdout, stdout)
			}
			if strings.TrimSpace(stderr) != strings.TrimSpace(tt.stderr) {
				t.Errorf("Expected stderr: %q, got: %q", tt.stderr, stderr)
			}
		})
	}
}
