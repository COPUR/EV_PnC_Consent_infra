package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsentInfraValid(t *testing.T) {
	root := filepath.Join("..", "..")
	if errs := validate(root); len(errs) != 0 {
		t.Fatalf("expected 0 validation errors, got: %v", errs)
	}
}

func TestRejectsMissingProjectTagAndWildcard(t *testing.T) {
	tmp := t.TempDir()
	for _, env := range envs {
		dir := filepath.Join(tmp, "envs", env)
		_ = os.MkdirAll(dir, 0o755)
		_ = os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`project = "consent"`), 0o644)
	}
	_ = os.WriteFile(filepath.Join(tmp, "envs", "dev", "main.tf"), []byte(`cidr = "0.0.0.0/0"`), 0o644)
	errs := validate(tmp)
	if len(errs) < 2 {
		t.Fatalf("expected errors for missing project tag and 0.0.0.0/0, got %v", errs)
	}
}

func TestWalkingSkeletonCliSmokeAndReadmeDora(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	binPath := filepath.Join(t.TempDir(), "consent-infra-check")
	buildCmd := exec.Command("go", "build", "-o", binPath, "./cmd/consent-infra-check")
	buildCmd.Dir = root
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("build consent-infra-check CLI: %v\n%s", err, string(out))
	}

	runCmd := exec.Command(binPath)
	runCmd.Dir = root
	out, err := runCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run consent-infra-check CLI smoke test: %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), "consent-infra-check: OK") {
		t.Fatalf("expected CLI smoke output to contain 'consent-infra-check: OK', got %q", string(out))
	}

	readmeBytes, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	readme := string(readmeBytes)
	for _, want := range []string{
		"CON Consent",
		"## How to Run",
		"## How to Test",
		"## DORA Baseline",
		"2026-10-28T11:30:43Z",
	} {
		if !strings.Contains(readme, want) {
			t.Fatalf("README.md missing required walking-skeleton marker %q", want)
		}
	}
}
