package main

import (
	"os"
	"path/filepath"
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
