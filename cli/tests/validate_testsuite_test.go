package tests

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/e2engine/tests/cli/harness"
)

func TestValidateTestSuite(t *testing.T) {
	tests := []struct {
		name        string
		stdout      string
		stderr      string
		expectError bool
	}{
		{
			name:   "invalid-resource-kind",
			stdout: "",
			stderr: "invalid spec, spec.kind: " +
				"testsuite, fields: Kind, validation: invalid kind",
			expectError: true,
		},
		{
			name:        "no-selectors",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.IDs, Spec.Selectors.Names, Spec.Selectors.Tags, " +
				"validation: test selectors spec must contain at least one of ids, names, or tags",
			expectError: true,
		},
		{
			name:        "empty-id",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.IDs[0], " +
				"validation: value must contain exactly 64 lowercase alphanumeric characters",
			expectError: true,
		},
		{
			name:        "id-too-long",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.IDs[0], " +
				"validation: value must contain exactly 64 lowercase alphanumeric characters",
			expectError: true,
		},
		{
			name:        "empty-name",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.Names[0], " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "name-too-long",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.Names[0], " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: length, rule.param.value: 200",
			expectError: true,
		},
		{
			name:        "empty-tag",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.Tags[0], " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 1",
			expectError: true,
		},
		{
			name:        "tag-too-long",
			stdout:      "",
			stderr:      "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.Tags[0], " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: length, rule.param.value: 200",
			expectError: true,
		},
		{
			name:        "id-valid-length",
			stdout:      "Testsuite spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "name-min-length",
			stdout:      "Testsuite spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "name-max-length",
			stdout:      "Testsuite spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "tag-min-length",
			stdout:      "Testsuite spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "tag-max-length",
			stdout:      "Testsuite spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "ids-and-names",
			stdout:      "Testsuite spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "names-and-tags",
			stdout:      "Testsuite spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:        "all-selectors",
			stdout:      "Testsuite spec is valid",
			stderr:      "",
			expectError: false,
		},
		{
			name:   "duplicate-id",
			stdout: "",
			stderr: "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.IDs[1], " +
				"validation: test selectors must be unique, " +
				"testsuite.selector: ids, " +
				"value: 7398ab887149ec5aa583c564a659a0b0a933ef27bacb675b081a2a752d8a3896",
			expectError: true,
		},
		{
			name:   "duplicate-name",
			stdout: "",
			stderr: "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.Names[1], " +
				"validation: test selectors must be unique, testsuite.selector: names, value: test",
			expectError: true,
		},
		{
			name:   "duplicate-tag",
			stdout: "",
			stderr: "invalid spec, spec.kind: testsuite, " +
				"fields: Spec.Selectors.Tags[1], " +
				"validation: test selectors must be unique, testsuite.selector: tags, value: tag",
			expectError: true,
		},
		{
			name:   "invalid-resource-id",
			stdout: "",
			stderr: "invalid spec, spec.kind: testsuite, " +
				"fields: ID, " +
				"validation: value must contain exactly 64 lowercase alphanumeric characters",
			expectError: true,
		},
		{
			name:   "resource-name-too-short",
			stdout: "",
			stderr: "invalid spec, spec.kind: testsuite, " +
				"fields: Name, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 3",
			expectError: true,
		},
		{
			name:   "resource-name-too-long",
			stdout: "",
			stderr: "invalid spec, spec.kind: testsuite, " +
				"fields: Name, " +
				"validation: rule constraint violated, " +
				"rule.name: max, rule.param.name: length, rule.param.value: 200",
			expectError: true,
		},
		{
			name:   "invalid-resource-version",
			stdout: "",
			stderr: "invalid spec, spec.kind: testsuite, " +
				"fields: Version, " +
				"validation: rule constraint violated, rule.name: semver",
			expectError: true,
		},
		{
			name:   "resource-description-too-short",
			stdout: "",
			stderr: "invalid spec, spec.kind: testsuite, " +
				"fields: Description, " +
				"validation: rule constraint violated, " +
				"rule.name: min, rule.param.name: length, rule.param.value: 3",
			expectError: true,
		},
		{
			name:        "same-value-across-selectors",
			stdout:      "Testsuite spec is valid",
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
				"testsuite",
				filepath.Join("../data/validate-testsuite/", tt.name+".yml"),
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
