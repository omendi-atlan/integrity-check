package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func buildBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "integrity-check")
	cmd := exec.Command("go", "build", "-o", bin, "../cmd/integrity-check")
	cmd.Dir = ".." // run from project root relative to tests/
	// Actually tests/ is under project; adjust
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Try from module root
		cmd = exec.Command("go", "build", "-o", bin, "./cmd/integrity-check")
		cmd.Dir = filepath.Join("..")
		out, err = cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("build failed: %v\n%s", err, out)
		}
	}
	return bin
}

func TestEndToEnd(t *testing.T) {
	// Build
	bin := buildBinary(t)

	work := t.TempDir()
	logDir := filepath.Join(work, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(logDir, "app.log")
	if err := os.WriteFile(logFile, []byte("line1\nline2\n"), 0644); err != nil {
		t.Fatal(err)
	}

	baseline := filepath.Join(work, "baseline.json")

	// init
	cmd := exec.Command(bin, "init", "-baseline", baseline, logDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Baseline created") {
		t.Errorf("unexpected init output: %s", out)
	}

	// check – should be unmodified
	cmd = exec.Command(bin, "check", "-baseline", baseline, logDir)
	out, err = cmd.CombinedOutput()
	if err != nil {
		// exit code 0 expected
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() != 0 {
			t.Fatalf("check should succeed on clean state: %v\n%s", err, out)
		}
	}
	if !strings.Contains(string(out), "Status: Unmodified") {
		t.Errorf("expected Unmodified, got: %s", out)
	}

	// Tamper
	if err := os.WriteFile(logFile, []byte("line1\nTAMPERED\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// check – should detect modification
	cmd = exec.Command(bin, "check", "-baseline", baseline, logDir)
	out, err = cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if exitCode != 1 {
		t.Errorf("expected exit code 1 on modification, got %d\n%s", exitCode, out)
	}
	if !strings.Contains(string(out), "Status: Modified") {
		t.Errorf("expected Modified status, got: %s", out)
	}
	if !strings.Contains(string(out), "app.log") {
		t.Errorf("expected app.log in modified list: %s", out)
	}

	// update
	cmd = exec.Command(bin, "update", "-baseline", baseline, logDir)
	out, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("update failed: %v\n%s", err, out)
	}

	// check again – clean
	cmd = exec.Command(bin, "check", "-baseline", baseline, logDir)
	out, err = cmd.CombinedOutput()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() != 0 {
			t.Fatalf("check after update should be clean: %v\n%s", err, out)
		}
	}
	if !strings.Contains(string(out), "Status: Unmodified") {
		t.Errorf("expected Unmodified after update: %s", out)
	}
}
