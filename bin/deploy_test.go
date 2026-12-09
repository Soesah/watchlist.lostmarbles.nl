package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeployProcess(t *testing.T) {
	if os.Getenv("DEPLOY_TEST_PROCESS") != "1" {
		return
	}
	if err := deploy([]string{"patch"}); err != nil {
		_, _ = os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
	os.Exit(0)
}

func TestDeployStopsOnFailure(t *testing.T) {
	steps := []struct {
		failed string
		next   string
	}{
		{"git checkout master", "git rebase develop"},
		{"git rebase develop", "git add src/version.json"},
		{"git add src/version.json", "yarn version"},
		{"yarn version --new-version 1.2.4", "git push --tags -q"},
		{"git push --tags -q", "git push -q"},
		{"git push -q", "yarn deploy"},
		{"yarn deploy", "git checkout develop -q"},
		{"git checkout develop -q", "git rebase master"},
		{"git rebase master", "git push -q"},
	}
	for _, step := range steps {
		t.Run(step.failed, func(t *testing.T) {
			output, commands, err := runDeployTest(t, step.failed)
			if err == nil {
				t.Fatalf("expected failure, got output %q", output)
			}
			lines := strings.Split(strings.TrimSpace(commands), "\n")
			if lines[len(lines)-1] != step.failed {
				t.Fatalf("commands continued after failure, expected no %s: %s", step.next, commands)
			}
			if strings.Contains(output, "Application test deployed successfully") {
				t.Fatalf("reported success after failure: %s", output)
			}
		})
	}
}

func TestDeploySuccess(t *testing.T) {
	output, _, err := runDeployTest(t, "")
	if err != nil || !strings.Contains(output, "Application test deployed successfully") {
		t.Fatalf("expected success, got error %v and output %q", err, output)
	}
}

func runDeployTest(t *testing.T, failCommand string) (string, string, error) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	for _, path := range []string{bin, filepath.Join(dir, "src")} {
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"test","version":"1.2.3"}`), 0644); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
command="$(basename "$0") $*"
printf '%s\n' "$command" >> "$COMMAND_LOG"
if [ "$command" = "$FAIL_COMMAND" ]; then
  echo "injected failure" >&2
  exit 1
fi
if [ "$command" = "git rev-parse --abbrev-ref HEAD" ]; then
  echo develop
fi
`
	for _, name := range []string{"git", "yarn"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	logPath := filepath.Join(dir, "commands")
	cmd := exec.Command(os.Args[0], "-test.run=^TestDeployProcess$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"DEPLOY_TEST_PROCESS=1",
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"COMMAND_LOG="+logPath,
		"FAIL_COMMAND="+failCommand,
	)
	output, err := cmd.CombinedOutput()
	commands, readErr := os.ReadFile(logPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(output), string(commands), err
}
