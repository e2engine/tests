package tests

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/e2engine/tests/cli/harness"
)

func TestValidateEnvironment(t *testing.T) {
	tests := []struct {
		name        string
		stdout      string
		stderr      string
		expectError bool
	}{
		{
			name:   "invalid-resource-kind",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Kind, " +
				"validation: invalid kind",
			expectError: true,
		},
		{
			name:        "invalid-resource-id",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: ID, " +
				"validation: value must contain exactly 64 lowercase alphanumeric characters",
			expectError: true,
		},
		{
			name:        "resource-name-too-short",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Name, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 3",
			expectError: true,
		},
		{
			name:        "resource-name-too-long",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Name, " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: length, rule.param.value: 200",
			expectError: true,
		},
		{
			name:        "invalid-resource-version",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Version, " +
				"validation: rule constraint violated, rule.name: semver",
			expectError: true,
		},
		{
			name:        "resource-description-too-short",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Description, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 3",
			expectError: true,
		},
		{
			name:   "no-services",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services, " +
				"validation: environment spec must contain at least one service",
			expectError: true,
		},
		{
			name:   "duplicate-service-id",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[1].ID, " +
				"validation: service ids must be unique",
			expectError: true,
		},
		{
			name:   "duplicate-service-address",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[1].E2EnginePort, " +
				"validation: E2Engine ports must be unique within an environment",
			expectError: true,
		},
		{
			name:        "service-id-too-short",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].ID, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 3",
			expectError: true,
		},
		{
			name:        "service-id-too-long",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].ID, " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: length, rule.param.value: 200",
			expectError: true,
		},
		{
			name:        "invalid-service-kind",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Kind, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, rule.param.value: http,grpc",
			expectError: true,
		},
		{
			name:        "invalid-service-mode",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Mode, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, rule.param.value: real,mocked",
			expectError: true,
		},
		{
			name:        "invalid-service-port",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"validation: line 10: cannot unmarshal !!str `not-a-port` into int",
			expectError: true,
		},
		{
			name:        "invalid-service-target",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Target, " +
				"validation: target must be a valid HTTP URL",
			expectError: true,
		},
		{
			name:        "invalid-grpc-target",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto, " +
				"validation: proto spec is required for GRPC service",
			expectError: true,
		},
		{
			name:   "real-grpc-without-target",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Target, " +
				"validation: target is required for real service",
			expectError: true,
		},
		{
			name:        "http-with-proto",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto, " +
				"validation: proto spec is not allowed for HTTP service",
			expectError: true,
		},
		{
			name:        "grpc-without-proto",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto, " +
				"validation: proto spec is required for GRPC service",
			expectError: true,
		},
		{
			name:        "grpc-external-empty-service",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.External.Service, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "grpc-internal-empty-package",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.Internal.Package, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "grpc-internal-empty-service",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.Internal.Service, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "grpc-internal-empty-method-name",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.Internal.Methods[0].Name, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "grpc-internal-empty-field-name",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.Internal.Methods[0].Request.Fields[0].Name, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "grpc-internal-invalid-field-type",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.Internal.Methods[0].Request.Fields[0].Type, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, " +
				"rule.param.value: string,bool,int32,int64,uint32,uint64,float,double,bytes",
			expectError: true,
		},
		{
			name:        "mocked-without-fixtures",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Mode, Spec.Services[0].Fixtures, " +
				"validation: mocked service must contain at least one fixture",
			expectError: true,
		},
		{
			name:        "mocked-with-target",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Mode, Spec.Services[0].Target, " +
				"validation: target is not allowed for mocked service",
			expectError: true,
		},
		{
			name:        "real-http-without-target",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Target, " +
				"validation: target is required for real service",
			expectError: true,
		},
		{
			name:   "real-http-with-fixtures",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Mode, Spec.Services[0].Fixtures, " +
				"validation: fixtures are not allowed for real service",
			expectError: true,
		},
		{
			name:   "http-fixture-missing-http-when",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.HTTP, Spec.Services[0].Fixtures[0].Then.HTTP, " +
				"validation: HTTP service fixture must contain HTTP when and then",
			expectError: true,
		},
		{
			name:   "http-fixture-missing-http-then",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.HTTP, Spec.Services[0].Fixtures[0].Then.HTTP, " +
				"validation: HTTP service fixture must contain HTTP when and then",
			expectError: true,
		},
		{
			name:   "grpc-fixture-on-http-service",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.GRPC, Spec.Services[0].Fixtures[0].Then.GRPC, " +
				"validation: gRPC fixture is not allowed for HTTP service",
			expectError: true,
		},
		{
			name:   "grpc-fixture-missing-grpc-when",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.GRPC, Spec.Services[0].Fixtures[0].Then.GRPC, " +
				"validation: gRPC service fixture must contain gRPC when and then",
			expectError: true,
		},
		{
			name:   "grpc-fixture-missing-grpc-then",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.GRPC, Spec.Services[0].Fixtures[0].Then.GRPC, " +
				"validation: gRPC service fixture must contain gRPC when and then",
			expectError: true,
		},
		{
			name:   "http-fixture-on-grpc-service",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.HTTP, Spec.Services[0].Fixtures[0].Then.HTTP, " +
				"validation: HTTP fixture is not allowed for gRPC service",
			expectError: true,
		},
		{
			name:        "http-fixture-invalid-method",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.HTTP.Method, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, " +
				"rule.param.value: GET,POST,PUT,DELETE,PATCH,OPTIONS,HEAD",
			expectError: true,
		},
		{
			name:        "http-fixture-empty-path",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.HTTP.Path, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "http-fixture-status-too-low",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].Then.HTTP.StatusCode, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: value, rule.param.value: 100",
			expectError: true,
		},
		{
			name:        "http-fixture-status-too-high",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].Then.HTTP.StatusCode, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: value, rule.param.value: 100",
			expectError: true,
		},
		{
			name:        "http-fixture-invalid-request-json",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.HTTP.BodyJSON, " +
				"validation: value must contain valid JSON",
			expectError: true,
		},
		{
			name:        "http-fixture-invalid-response-json",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].Then.HTTP.BodyJSON, " +
				"validation: value must contain valid JSON",
			expectError: true,
		},
		{
			name:   "grpc-proto-both-external-and-internal",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.External, Spec.Services[0].Proto.Internal, " +
				"validation: exactly one of external or internal proto spec must be provided for GRPC service",
			expectError: true,
		},
		{
			name:   "grpc-proto-neither-external-nor-internal",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.External, Spec.Services[0].Proto.Internal, " +
				"validation: exactly one of external or internal proto spec must be provided for GRPC service",
			expectError: true,
		},
		{
			name:   "grpc-external-neither-file-nor-buf-module",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.External.File, Spec.Services[0].Proto.External.BufModule, " +
				"validation: exactly one of file or buf_module must be provided for external GRPC proto spec",
			expectError: true,
		},
		{
			name:   "grpc-external-file-and-buf-module",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.External.File, Spec.Services[0].Proto.External.BufModule, " +
				"validation: exactly one of file or buf_module must be provided for external GRPC proto spec",
			expectError: true,
		},
		{
			name:   "real-grpc-with-internal-proto",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Mode, Spec.Services[0].Proto.Internal, " +
				"validation: internal proto spec is not allowed for real GRPC service",
			expectError: true,
		},
		{
			name:   "grpc-internal-without-methods",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Proto.Internal.Methods, " +
				"validation: internal proto spec must contain at least one method",
			expectError: true,
		},
		{
			name:        "grpc-fixture-empty-method",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.GRPC.Method, " +
				"validation: rule constraint violated, rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "grpc-fixture-invalid-status",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].Then.GRPC.Status, " +
				"validation: rule constraint violated, " +
				"rule.name: oneof, rule.param.name: allowed, " +
				"rule.param.value: OK,Canceled,Unknown,InvalidArgument,DeadlineExceeded,NotFound," +
				"AlreadyExists,PermissionDenied,ResourceExhausted,FailedPrecondition,Aborted,OutOfRange," +
				"Unimplemented,Internal,Unavailable,DataLoss,Unauthenticated",
			expectError: true,
		},
		{
			name:   "http-with-grpc-metadata",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].RequestDefaults.Metadata, " +
				"validation: metadata is not allowed for HTTP service",
			expectError: true,
		},
		{
			name:   "grpc-with-http-headers",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].RequestDefaults.Headers, " +
				"validation: headers are not allowed for GRPC service",
			expectError: true,
		},
		{
			name:   "service-port-too-low",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].E2EnginePort, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: value, rule.param.value: 1",
			expectError: true,
		},
		{
			name:   "service-port-too-high",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].E2EnginePort, " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: value, rule.param.value: 65535",
			expectError: true,
		},
		{
			name:   "http-target-with-userinfo",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Target, " +
				"validation: target URL must not contain user info",
			expectError: true,
		},
		{
			name:   "http-target-with-query",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Target, " +
				"validation: target URL must not contain query parameters or fragment",
			expectError: true,
		},
		{
			name:   "http-target-invalid-port",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Target, " +
				"validation: target URL port must be an integer between 1 and 65535",
			expectError: true,
		},
		{
			name:   "grpc-target-invalid-address",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Target, " +
				"validation: network address must be in host:port form",
			expectError: true,
		},
		{
			name:   "http-fixture-request-both-bodies",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].When.HTTP, " +
				"validation: HTTP request pattern cannot have both body and body_json set",
			expectError: true,
		},
		{
			name:   "http-fixture-response-both-bodies",
			stdout: "",
			stderr: "invalid spec, spec.kind: environment, " +
				"fields: Spec.Services[0].Fixtures[0].Then.HTTP, " +
				"validation: HTTP response cannot have both body and body_json set",
			expectError: true,
		},
		{
			name:        "valid-real-http",
			stdout:      "Environment spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "valid-mocked-http",
			stdout:      "Environment spec is valid",
			stderr:      "",
			expectError: false,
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
				"environment",
				filepath.Join("../data/validate-environment/", tt.name+".yml"),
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

func TestValidateEnvironment_JSON(t *testing.T) {
	tests := []struct {
		name        string
		stdout      string
		stderr      string
		expectError bool
	}{
		{
			name:        "invalid-service-port",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: environment, " +
				"fields: spec.services.0.e2engine_port, " +
				"validation: json: cannot unmarshal string into " +
				"Go struct field Environment.spec.services.0.e2engine_port of type int",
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
				"environment",
				filepath.Join("../data/validate-environment/", tt.name+".json"),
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