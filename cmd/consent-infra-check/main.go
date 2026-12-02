// Command consent-infra-check validates Consent Authority Terraform environment baselines.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var envs = []string{"dev", "test", "preprod", "prod"}

func validate(root string) []string {
	var errs []string
	for _, env := range envs {
		p := filepath.Join(root, "envs", env, "main.tf")
		data, err := os.ReadFile(p)
		if err != nil {
			errs = append(errs, fmt.Sprintf("missing or unreadable %s: %v", p, err))
			continue
		}
		text := string(data)
		if !strings.Contains(text, `project = "consent"`) {
			errs = append(errs, fmt.Sprintf("envs/%s/main.tf: missing project = \"consent\"", env))
		}
		if strings.Contains(text, "0.0.0.0/0") {
			errs = append(errs, fmt.Sprintf("envs/%s/main.tf: contains forbidden wildcard 0.0.0.0/0", env))
		}
	}
	return errs
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "getwd: %v\n", err)
		os.Exit(1)
	}
	errs := validate(root)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", e)
		}
		os.Exit(1)
	}
	fmt.Println("consent-infra-check: OK (envs dev/test/preprod/prod validated)")
}
