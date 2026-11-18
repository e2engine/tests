package tests

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/tests/mcp/harness"
)

type resourceCase struct {
	name       string
	listField  string
	createArgs map[string]any
}

func resourceCases() []resourceCase {
	return []resourceCase{
		{
			name: "environment", listField: "environments",
			createArgs: map[string]any{
				"name": "e2e-environment", "description": "MCP E2E environment",
				"services": []any{map[string]any{
					"id": "e2e-http", "kind": "http", "mode": "real",
					"e2engine_port": 8080, "target": "http://127.0.0.1:8080",
				}},
			},
		},
		{
			name: "test", listField: "tests",
			createArgs: map[string]any{
				"name": "e2e-test", "tags": []string{"e2e"},
				"request": map[string]any{"http": map[string]any{"method": "GET", "url": "http://127.0.0.1:8080/health"}},
				"expect":  map[string]any{"http": map[string]any{"status_code": 200}},
			},
		},
		{
			name: "testsuite", listField: "test_suites",
			createArgs: map[string]any{
				"name": "e2e-suite", "selectors": map[string]any{"tags": []string{"e2e"}},
			},
		},
	}
}

func callSuccess(t *testing.T, h *harness.Harness, name string, args map[string]any) map[string]any {
	t.Helper()
	result, err := h.CallTool(name, args)
	if err != nil {
		t.Fatalf("%s transport error: %v\nstderr: %s", name, err, h.Stderr())
	}
	if result.IsError {
		content, _ := json.Marshal(result.Content)
		t.Fatalf("%s returned tool error: %s\nstderr: %s", name, content, h.Stderr())
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal %s structured content: %v", name, err)
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("decode %s structured content: %v", name, err)
	}
	if value == nil {
		t.Fatalf("%s returned no structured content", name)
	}
	return value
}

func callError(t *testing.T, h *harness.Harness, name string, args map[string]any, want string) {
	t.Helper()
	result, err := h.CallTool(name, args)
	if err != nil {
		t.Fatalf("%s transport error instead of tool error: %v\nstderr: %s", name, err, h.Stderr())
	}
	if !result.IsError || len(result.Content) == 0 {
		t.Fatalf("%s result = %#v, want a tool error with content", name, result)
	}
	for _, content := range result.Content {
		if text, ok := content.(*mcp.TextContent); ok && strings.Contains(strings.ToLower(text.Text), want) {
			return
		}
	}
	content, _ := json.Marshal(result.Content)
	t.Fatalf("%s error = %s, want text containing %q", name, content, want)
}

func stringField(t *testing.T, value map[string]any, field string) string {
	t.Helper()
	got, ok := value[field].(string)
	if !ok || got == "" {
		t.Fatalf("%s = %#v, want nonempty string", field, value[field])
	}
	return got
}

func listContainsID(t *testing.T, value map[string]any, field, id string) bool {
	t.Helper()
	items, ok := value[field].([]any)
	if !ok {
		t.Fatalf("%s = %#v, want array", field, value[field])
	}
	for _, item := range items {
		object, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("%s item = %#v, want object", field, item)
		}
		if object["id"] == id {
			return true
		}
	}
	return false
}

func TestMCPTools(t *testing.T) {
	h := harness.New(t, harness.Options{})
	tools, err := h.ListTools()
	if err != nil {
		t.Fatalf("ListTools: %v\nstderr: %s", err, h.Stderr())
	}
	names := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	resources := resourceCases()
	want := make([]string, 0, len(resources)*4)
	for _, resource := range resources {
		for _, operation := range []string{"create", "delete", "get", "list"} {
			want = append(want, resource.name+"_"+operation)
		}
	}
	if !slices.Equal(names, want) {
		t.Fatalf("MCP tools = %v, want %v", names, want)
	}

	for _, resource := range resources {
		t.Run(resource.name, func(t *testing.T) {
			list := resource.name + "_list"
			create := resource.name + "_create"
			get := resource.name + "_get"
			deleteTool := resource.name + "_delete"

			t.Run("list empty", func(t *testing.T) {
				value := callSuccess(t, h, list, nil)
				if items, ok := value[resource.listField].([]any); !ok || len(items) != 0 {
					t.Fatalf("%s = %#v, want empty array", resource.listField, value[resource.listField])
				}
			})
			t.Run("list invalid page size", func(t *testing.T) {
				callError(t, h, list, map[string]any{"page_size": 101}, "invalid request parameters")
			})

			var id string
			t.Run("create", func(t *testing.T) {
				value := callSuccess(t, h, create, resource.createArgs)
				id = stringField(t, value, "id")
				if value["name"] != resource.createArgs["name"] {
					t.Fatalf("created name = %#v, want %#v", value["name"], resource.createArgs["name"])
				}
				stringField(t, value, "version")
			})
			t.Run("create duplicate", func(t *testing.T) {
				callError(t, h, create, resource.createArgs, "already exists")
			})
			t.Run("get", func(t *testing.T) {
				value := callSuccess(t, h, get, map[string]any{"ref": id})
				if value["id"] != id || value["name"] != resource.createArgs["name"] {
					t.Fatalf("get result = %#v, want id %q and name %q", value, id, resource.createArgs["name"])
				}
			})
			t.Run("get missing", func(t *testing.T) {
				callError(t, h, get, map[string]any{"ref": "missing-resource"}, "not found")
			})
			t.Run("list created", func(t *testing.T) {
				value := callSuccess(t, h, list, nil)
				if !listContainsID(t, value, resource.listField, id) {
					t.Fatalf("%s did not contain created ID %q: %#v", list, id, value)
				}
			})
			t.Run("delete", func(t *testing.T) {
				value := callSuccess(t, h, deleteTool, map[string]any{"ref": id})
				if value["id"] != id {
					t.Fatalf("deleted ID = %#v, want %q", value["id"], id)
				}
			})
			t.Run("delete missing", func(t *testing.T) {
				callError(t, h, deleteTool, map[string]any{"ref": id}, "not found")
			})
			t.Run("list after delete", func(t *testing.T) {
				value := callSuccess(t, h, list, nil)
				if listContainsID(t, value, resource.listField, id) {
					t.Fatalf("%s still contains deleted ID %q", list, id)
				}
			})
		})
	}
}

func TestMCPPersistenceAcrossProcessRestart(t *testing.T) {
	options := harness.Options{DataDir: t.TempDir(), ProfileDir: t.TempDir()}
	first := harness.New(t, options)
	name := "restart-environment"
	created := callSuccess(t, first, "environment_create", map[string]any{
		"name": name,
		"services": []any{map[string]any{
			"id": "e2e-http", "kind": "http", "mode": "real",
			"e2engine_port": 8080, "target": "http://127.0.0.1:8080",
		}},
	})
	id := stringField(t, created, "id")
	if err := first.Close(); err != nil {
		t.Fatalf("close first MCP process: %v", err)
	}
	second := harness.New(t, options)
	loaded := callSuccess(t, second, "environment_get", map[string]any{"ref": id})
	if loaded["id"] != id || loaded["name"] != name {
		t.Fatalf("loaded environment = %#v, want id %q, name %q", loaded, id, name)
	}
}
