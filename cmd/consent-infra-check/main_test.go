package main

import (
	"os"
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

func TestWorkflowsUseSelfHostedRunner(t *testing.T) {
	const pinnedSHA = "5baa08ba66b1017f1e4d086caf7b1e92ce8fb44a"
	const runnerExpr = "runner: ${{ vars.CI_RUNNER || 'copur-free' }}"
	root := filepath.Join("..", "..")

	ciBytes, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("read ci.yml: %v", err)
	}
	ci := string(ciBytes)
	if strings.Contains(ci, "runs-on: ubuntu-latest") {
		t.Errorf("ci.yml must not hardcode runs-on: ubuntu-latest")
	}
	if !strings.Contains(ci, "runs-on: ${{ vars.CI_RUNNER || 'copur-free' }}") {
		t.Errorf("ci.yml must use runs-on: ${{ vars.CI_RUNNER || 'copur-free' }}")
	}
	if !strings.Contains(ci, "concurrency:") {
		t.Errorf("ci.yml must define concurrency:")
	}

	auditorBytes, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "auditor.yml"))
	if err != nil {
		t.Fatalf("read auditor.yml: %v", err)
	}
	auditor := string(auditorBytes)
	for _, want := range []string{
		"concurrency:",
		"ci-auditor.yml@" + pinnedSHA,
		"ci-approver.yml@" + pinnedSHA,
		"auditor-ref: " + pinnedSHA,
		"approver-ref: " + pinnedSHA,
	} {
		if !strings.Contains(auditor, want) {
			t.Errorf("auditor.yml missing %q", want)
		}
	}
	if strings.Count(auditor, runnerExpr) != 2 {
		t.Errorf("auditor.yml must pass %q on both audit and approve jobs, found %d", runnerExpr, strings.Count(auditor, runnerExpr))
	}

	reviewBytes, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "review.yml"))
	if err != nil {
		t.Fatalf("read review.yml: %v", err)
	}
	review := string(reviewBytes)
	for _, want := range []string{
		"actions: write",
		"ci-reviewer.yml@" + pinnedSHA,
		"reviewer-ref: " + pinnedSHA,
		runnerExpr,
	} {
		if !strings.Contains(review, want) {
			t.Errorf("review.yml missing %q", want)
		}
	}
}
