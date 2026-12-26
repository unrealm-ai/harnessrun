package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEngineCapacity(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("HARNESSRUN_BACKEND_URL", "http://localhost")
	t.Setenv("HARNESSRUN_ENGINE_TOKEN", strings.Repeat("x", 32))
	for raw, want := range map[string]int{"": 100, "2": 2} {
		t.Setenv("HARNESSRUN_ENGINE_CAPACITY", raw)
		cfg, err := Load()
		if err != nil || cfg.Capacity != want {
			t.Fatalf("capacity %q: got %d, want %d, err=%v", raw, cfg.Capacity, want, err)
		}
	}
}

func TestEnvironmentMode(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("HARNESSRUN_BACKEND_URL", "http://localhost")
	t.Setenv("HARNESSRUN_ENGINE_TOKEN", strings.Repeat("e", 32))
	t.Setenv("HARNESSRUN_SANDBOX_IMAGE", "localhost/test-runtime:v1")
	for _, mode := range []string{"", "process", "podman", "typo"} {
		t.Setenv("HARNESSRUN_SANDBOX_MODE", mode)
		c, err := Load()
		switch mode {
		case "", "process":
			if err != nil || c.SandboxMode != "process" || c.SandboxImage != "" {
				t.Fatal(c.SandboxMode, err)
			}
		case "podman":
			if err != nil || c.SandboxMode != mode || c.SandboxImage != "localhost/test-runtime:v1" {
				t.Fatal(c.SandboxMode, err)
			}
		default:
			if err == nil {
				t.Fatal("invalid mode accepted")
			}
		}
	}
}

func TestStorageRoot(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("HARNESSRUN_BACKEND_URL", "http://localhost")
	t.Setenv("HARNESSRUN_ENGINE_TOKEN", strings.Repeat("x", 32))
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	absolute := t.TempDir()
	for raw, want := range map[string]string{"": filepath.Join(home, ".harnessrun"), "~": home, "~/.harnessrun/": filepath.Join(home, ".harnessrun"), absolute: absolute} {
		t.Setenv("HARNESSRUN_STORAGE_LOCAL_ROOT", raw)
		cfg, err := Load()
		if err != nil || cfg.Root != want {
			t.Fatalf("root %q: got %q, want %q, err=%v", raw, cfg.Root, want, err)
		}
	}
}

func writeTestScript(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestResolveManagedHarnessRunCLIRequiresManagedIdentity(t *testing.T) {
	repo := t.TempDir()
	pathDir := t.TempDir()
	// Place a same-named kiko on PATH: resolveManagedHarnessRunCLI must NEVER trust PATH alone.
	writeTestScript(t, filepath.Join(pathDir, "kiko"), `echo "kiko — KIKO 平台受管业务 CLI"`)
	t.Setenv("PATH", pathDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	if _, err := resolveManagedHarnessRunCLI(t.Context(), repo, ""); err == nil {
		t.Fatal("expected error when repo backend/bin/harnessrun is missing, even if kiko exists on PATH")
	}

	// An unrelated binary at backend/bin/harnessrun must be rejected by the identity probe.
	managed := filepath.Join(repo, "backend/bin/harnessrun")
	writeTestScript(t, managed, `echo "some unrelated kiko tool"`)
	if _, err := resolveManagedHarnessRunCLI(t.Context(), repo, ""); err == nil {
		t.Fatal("expected identity probe to reject unrelated kiko binary")
	}

	// A valid managed HarnessRun CLI binary at backend/bin/harnessrun succeeds and returns its directory.
	writeTestScript(t, managed, `echo "harnessrun — HarnessRun 平台受管业务 CLI"`)
	dir, err := resolveManagedHarnessRunCLI(t.Context(), repo, "")
	if err != nil {
		t.Fatalf("expected valid managed harnessrun CLI to succeed, got %v", err)
	}
	if dir != filepath.Dir(managed) {
		t.Fatalf("got dir %q, want %q", dir, filepath.Dir(managed))
	}

	// Explicit override must be named harnessrun and pass the probe.
	badName := filepath.Join(t.TempDir(), "not-harnessrun")
	writeTestScript(t, badName, `echo "harnessrun — HarnessRun 平台受管业务 CLI"`)
	if _, err := resolveManagedHarnessRunCLI(t.Context(), repo, badName); err == nil {
		t.Fatal("expected HARNESSRUN_CLI_BIN with non-harnessrun basename to fail")
	}
	override := filepath.Join(t.TempDir(), "harnessrun")
	writeTestScript(t, override, `echo "harnessrun — HarnessRun 平台受管业务 CLI"`)
	dir, err = resolveManagedHarnessRunCLI(t.Context(), repo, override)
	if err != nil || dir != filepath.Dir(override) {
		t.Fatalf("expected valid HARNESSRUN_CLI_BIN override, got dir=%q err=%v", dir, err)
	}
}
