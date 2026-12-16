package deploy_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeStubDocker(t *testing.T, binDir, logFile string) {
	t.Helper()
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"" + logFile + "\"\n"
	stubPath := filepath.Join(binDir, "docker")
	if err := os.WriteFile(stubPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write stub docker: %v", err)
	}
}

func runStopScript(t *testing.T, scriptPath, binDir, logFile string, args []string, extraEnv ...string) string {
	t.Helper()
	cmdArgs := append([]string{scriptPath}, args...)
	cmd := exec.Command("sh", cmdArgs...)
	env := []string{
		"PATH=" + binDir + ":/usr/bin:/bin",
	}
	env = append(env, extraEnv...)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("run %s failed: %v\noutput: %s", scriptPath, err, string(out))
	}
	logged, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read docker stub log: %v", err)
	}
	return strings.TrimSpace(string(logged))
}

func TestStopScriptWithoutOverride(t *testing.T) {
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(tmp, "docker.log")
	writeStubDocker(t, binDir, logFile)

	scriptPath := filepath.Join("..", "deploy", "stop-con-mvp.sh")
	missingOverride := filepath.Join(tmp, "missing-override.yml")
	got := runStopScript(t, scriptPath, binDir, logFile, nil, "COMPOSE_OVERRIDE_FILE="+missingOverride)
	want := "compose -p con-mvp -f compose.con-mvp.yml stop"
	if got != want {
		t.Fatalf("docker args mismatch without override:\n got: %q\nwant: %q", got, want)
	}
}

func TestStopScriptWithEnvOverride(t *testing.T) {
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(tmp, "docker.log")
	writeStubDocker(t, binDir, logFile)

	overrideFile := filepath.Join(tmp, "custom-override.yml")
	if err := os.WriteFile(overrideFile, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	scriptPath := filepath.Join("..", "deploy", "stop-con-mvp.sh")
	got := runStopScript(t, scriptPath, binDir, logFile, nil, "COMPOSE_OVERRIDE_FILE="+overrideFile)
	want := "compose -p con-mvp -f compose.con-mvp.yml -f " + overrideFile + " stop"
	if got != want {
		t.Fatalf("docker args mismatch with COMPOSE_OVERRIDE_FILE:\n got: %q\nwant: %q", got, want)
	}
}

func TestStopScriptWithCliFlagOverride(t *testing.T) {
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(tmp, "docker.log")
	writeStubDocker(t, binDir, logFile)

	missingOverride := filepath.Join(tmp, "missing-override.yml")
	cliOverride := filepath.Join(tmp, "cli-override.yml")
	if err := os.WriteFile(cliOverride, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	scriptPath := filepath.Join("..", "deploy", "stop-con-mvp.sh")
	got := runStopScript(t, scriptPath, binDir, logFile, []string{"-f", cliOverride}, "COMPOSE_OVERRIDE_FILE="+missingOverride)
	want := "compose -p con-mvp -f compose.con-mvp.yml -f " + cliOverride + " stop"
	if got != want {
		t.Fatalf("docker args mismatch with -f override:\n got: %q\nwant: %q", got, want)
	}
}

func TestStopScriptWithDefaultLocalOverride(t *testing.T) {
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	deployDir := filepath.Join(tmp, "deploy")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(deployDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(tmp, "docker.log")
	writeStubDocker(t, binDir, logFile)

	srcBytes, err := os.ReadFile(filepath.Join("..", "deploy", "stop-con-mvp.sh"))
	if err != nil {
		t.Fatal(err)
	}
	dstScript := filepath.Join(deployDir, "stop-con-mvp.sh")
	if err := os.WriteFile(dstScript, srcBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	localOverride := filepath.Join(tmp, "compose.con-mvp.local.yml")
	if err := os.WriteFile(localOverride, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := runStopScript(t, dstScript, binDir, logFile, nil)
	want := "compose -p con-mvp -f compose.con-mvp.yml -f " + localOverride + " stop"
	if got != want {
		t.Fatalf("docker args mismatch with default compose.con-mvp.local.yml:\n got: %q\nwant: %q", got, want)
	}
}

func TestComposeMvpPinsExactDigests(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "compose.con-mvp.yml"))
	if err != nil {
		t.Fatalf("read compose.con-mvp.yml: %v", err)
	}
	content := string(raw)
	required := []string{
		"postgres:17.11-alpine@sha256:e5d2edd28b1f8d40a0a6c0c9cdc545b19b56a0d5d88f94bc11a97d970d4700d0",
		"redis:8.6.9-alpine@sha256:3e3576123ca0856a7060fae01421178e45f9965ebff00b012a934b2f34995e00",
	}
	for _, img := range required {
		if !strings.Contains(content, img) {
			t.Fatalf("compose.con-mvp.yml missing expected digest-pinned image %q", img)
		}
	}
}
