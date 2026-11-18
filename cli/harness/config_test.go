package harness

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNewCopiesConfigFixturePrivately(t *testing.T) {
	sourcePath := filepath.Join(t.TempDir(), "config.yml")
	contents := []byte("output:\n  list_max_size: 4\n")
	if err := os.WriteFile(sourcePath, contents, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sourcePath, 0o644); err != nil {
		t.Fatal(err)
	}

	h := New(t, "unused-cli", sourcePath, "")
	if h.configPath == sourcePath {
		t.Fatal("harness reused the checked-in config fixture")
	}
	got, err := os.ReadFile(h.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(contents) {
		t.Fatalf("private config contents = %q, want %q", got, contents)
	}
	if runtime.GOOS != "windows" {
		privateInfo, err := os.Stat(h.configPath)
		if err != nil {
			t.Fatal(err)
		}
		if privateInfo.Mode().Perm() != 0o600 {
			t.Fatalf("private config permissions = %o, want 600", privateInfo.Mode().Perm())
		}
		sourceInfo, err := os.Stat(sourcePath)
		if err != nil {
			t.Fatal(err)
		}
		if sourceInfo.Mode().Perm() != 0o644 {
			t.Fatalf("source config permissions changed to %o", sourceInfo.Mode().Perm())
		}
	}
}
