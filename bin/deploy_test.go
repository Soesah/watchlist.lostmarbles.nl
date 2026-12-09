package main

import (
	"encoding/json"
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
	if os.Getenv("TEST_PREFLIGHT_ONLY") == "1" {
		if _, err := checkRepository(); err != nil {
			_, _ = os.Stderr.WriteString(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}
	if os.Getenv("TEST_UPDATE_ONLY") == "1" {
		if err := updateVersion("1.2.4"); err != nil {
			_, _ = os.Stderr.WriteString(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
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
		{"git rebase develop", "yarn version"},
		{"yarn version 1.2.4 --immediate", "git add package.json src/version.json"},
		{"git add package.json src/version.json", "git commit"},
		{"git commit -m Release 1.2.4 -- package.json src/version.json", "git tag"},
		{"git tag -a v1.2.4 -m v1.2.4", "git push"},
		{"git push origin refs/tags/v1.2.4 -q", "git push origin master -q"},
		{"git push origin master -q", "yarn run deploy"},
		{"yarn run deploy", "git checkout develop -q"},
		{"git checkout develop -q", "git rebase master"},
		{"git rebase master", "git push origin develop -q"},
		{"git push origin develop -q", "Application test deployed successfully"},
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
	output, commands, err := runDeployTest(t, "")
	if err != nil || !strings.Contains(output, "Application test deployed successfully") {
		t.Fatalf("expected success, got error %v and output %q", err, output)
	}
	for _, command := range []string{
		"yarn version 1.2.4 --immediate",
		"git commit -m Release 1.2.4 -- package.json src/version.json",
		"git tag -a v1.2.4 -m v1.2.4",
		"git push origin refs/tags/v1.2.4 -q",
		"git push origin master -q",
		"git push origin develop -q",
	} {
		if !strings.Contains(commands, command+"\n") {
			t.Errorf("missing %q in %s", command, commands)
		}
	}
}

func TestDeployPreflight(t *testing.T) {
	tests := []struct {
		name string
		fail string
		env  string
		want string
	}{
		{"wrong branch", "", "TEST_BRANCH=feature", "only deploy from 'develop'"},
		{"dirty worktree", "", "TEST_STATUS=?? untracked", "worktree must be clean"},
		{"fetch failure", "git fetch origin --tags refs/heads/develop:refs/remotes/origin/develop refs/heads/master:refs/remotes/origin/master", "", "failed to fetch origin"},
		{"develop diverged", "", "DIFFERENT_REF=refs/remotes/origin/develop", "local develop must match origin/develop"},
		{"master diverged", "", "DIFFERENT_REF=refs/remotes/origin/master", "local master must match origin/master"},
		{"master not in develop", "git merge-base --is-ancestor refs/heads/master refs/heads/develop", "", "master must be an ancestor of develop"},
		{"missing local master", "git rev-parse --verify refs/heads/master", "", "failed to resolve local master"},
		{"missing yarn", "yarn --version", "", "failed to check Yarn version"},
		{"wrong yarn version", "", "TEST_YARN_VERSION=1.22.22", "Yarn 4.19.0 is required"},
		{"different yarn version", "", "TEST_YARN_VERSION=4.0.0", "Yarn 4.19.0 is required"},
		{"missing yarn pin", "", "TEST_PACKAGE_MANAGER=missing", "package.json must pin Yarn in packageManager"},
		{"invalid yarn pin", "", "TEST_PACKAGE_MANAGER=yarn@invalid", "invalid pinned Yarn version"},
		{"classic yarn pin", "", "TEST_PACKAGE_MANAGER=yarn@1.22.22", "Yarn 4 is required"},
		{"tag exists", "", "TEST_TAG=v1.2.4", "release tag v1.2.4 already exists"},
		{"tag lookup failure", "git tag --list v1.2.4", "", "failed to check release tag"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, commands, err := runDeployTest(t, tt.fail, tt.env)
			if err == nil || !strings.Contains(output, tt.want) {
				t.Fatalf("expected %q failure, got %v: %s", tt.want, err, output)
			}
			if strings.Contains(commands, "git checkout master") {
				t.Fatalf("checkout occurred after failed preflight: %s", commands)
			}
		})
	}
}

func TestVersionUpdateMustChangePackage(t *testing.T) {
	output, commands, err := runDeployTest(t, "", "TEST_SKIP_VERSION=1")
	if err == nil || !strings.Contains(output, `package.json version is "1.2.3", expected "1.2.4"`) {
		t.Fatalf("expected version mismatch, got %v: %s", err, output)
	}
	if strings.Contains(commands, "git commit") {
		t.Fatalf("committed an incorrect version: %s", commands)
	}
}

func TestPreflightWithLocalRemote(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "work")
	remote := filepath.Join(root, "remote.git")
	template := filepath.Join(root, "template")
	for _, path := range []string{dir, template} {
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	runGit("init", "--initial-branch=develop", "--template="+template, dir)
	runGit("-C", dir, "config", "user.name", "Test")
	runGit("-C", dir, "config", "user.email", "test@example.invalid")
	if err := os.WriteFile(filepath.Join(dir, "tracked"), []byte("initial"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit("-C", dir, "add", "tracked")
	runGit("-C", dir, "commit", "-m", "initial")
	runGit("-C", dir, "branch", "master")
	runGit("clone", "--bare", "--template="+template, dir, remote)
	runGit("-C", dir, "remote", "add", "origin", remote)
	check := func() (string, error) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestDeployProcess$")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "DEPLOY_TEST_PROCESS=1", "TEST_PREFLIGHT_ONLY=1",
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if output, err := check(); err != nil {
		t.Fatalf("preflight failed with synchronized local remote: %v: %s", err, output)
	}
	if err := os.WriteFile(filepath.Join(dir, "tracked"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	if output, err := check(); err == nil || !strings.Contains(output, "worktree must be clean") {
		t.Fatalf("expected dirty worktree failure, got %v: %s", err, output)
	}
	runGit("-C", dir, "add", "tracked")
	runGit("-C", dir, "commit", "-m", "ahead")
	if output, err := check(); err == nil || !strings.Contains(output, "local develop must match origin/develop") {
		t.Fatalf("expected divergent branch failure, got %v: %s", err, output)
	}
}

func TestReleaseCommitAndTag(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(git, append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	template := filepath.Join(dir, "template")
	for _, path := range []string{template, filepath.Join(dir, "src"), filepath.Join(dir, "bin")} {
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	runGit("init", "--template="+template)
	runGit("config", "user.name", "Test")
	runGit("config", "user.email", "test@example.invalid")
	runGit("config", "commit.gpgsign", "false")
	runGit("config", "tag.gpgsign", "false")
	yarnBin := os.Getenv("TEST_REAL_YARN_BIN")
	manifest := `{"name":"test","version":"1.2.3","packageManager":"yarn@4.19.0"}`
	var lockfile []byte
	if yarnBin != "" {
		data, err := os.ReadFile("../package.json")
		if err != nil {
			t.Fatal(err)
		}
		var pkg map[string]json.RawMessage
		if err := json.Unmarshal(data, &pkg); err != nil {
			t.Fatal(err)
		}
		pkg["version"] = json.RawMessage(`"1.2.3"`)
		data, err = json.MarshalIndent(pkg, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		manifest = string(data)
		lockfile, err = os.ReadFile("../yarn.lock")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "yarn.lock"), lockfile, 0644); err != nil {
			t.Fatal(err)
		}
	}
	for path, content := range map[string]string{
		"package.json":     manifest,
		".yarnrc.yml":      "nodeLinker: node-modules\npreferDeferredVersions: true\n",
		"src/version.json": `{"major":1,"minor":2,"patch":3}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if yarnBin == "" {
		yarnBin = filepath.Join(dir, "bin")
		script := "#!/bin/sh\nprintf '%s\\n' \"$*\" > \"$COMMAND_LOG\"\nprintf '%s' '{\"name\":\"test\",\"version\":\"1.2.4\",\"packageManager\":\"yarn@4.19.0\"}' > package.json\n"
		if err := os.WriteFile(filepath.Join(yarnBin, "yarn"), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	runGit("add", "package.json", "src/version.json")
	runGit("commit", "-m", "initial")
	logPath := filepath.Join(dir, "yarn-command")
	cmd := exec.Command(os.Args[0], "-test.run=^TestDeployProcess$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "DEPLOY_TEST_PROCESS=1", "TEST_UPDATE_ONLY=1",
		"PATH="+yarnBin+string(os.PathListSeparator)+os.Getenv("PATH"), "COMMAND_LOG="+logPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("updateVersion: %v: %s", err, out)
	}
	if got := runGit("log", "-1", "--format=%s"); got != "Release 1.2.4" {
		t.Errorf("release commit message = %q", got)
	}
	if got := runGit("show", "--format=", "--name-only", "HEAD"); got != "package.json\nsrc/version.json" {
		t.Errorf("release commit files = %q", got)
	}
	if got := runGit("show", "HEAD:src/version.json"); got != "{\n  \"major\": 1,\n  \"minor\": 2,\n  \"patch\": 4\n}" {
		t.Errorf("release version file = %q", got)
	}
	if got := runGit("cat-file", "-t", "v1.2.4"); got != "tag" {
		t.Errorf("release tag type = %q", got)
	}
	if got, head := runGit("rev-parse", "v1.2.4^{}"), runGit("rev-parse", "HEAD"); got != head {
		t.Errorf("tag points to %s, expected %s", got, head)
	}
	if lockfile != nil {
		got, err := os.ReadFile(filepath.Join(dir, "yarn.lock"))
		if err != nil || string(got) != string(lockfile) {
			t.Errorf("version update changed yarn.lock: %v", err)
		}
	}
	if os.Getenv("TEST_REAL_YARN_BIN") == "" {
		log, err := os.ReadFile(logPath)
		if err != nil || strings.TrimSpace(string(log)) != "version 1.2.4 --immediate" {
			t.Errorf("unexpected yarn invocation %q: %v", log, err)
		}
	}
}

func runDeployTest(t *testing.T, failCommand string, extraEnv ...string) (string, string, error) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	for _, path := range []string{bin, filepath.Join(dir, "src")} {
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	manager := "yarn@4.19.0"
	for _, entry := range extraEnv {
		if strings.HasPrefix(entry, "TEST_PACKAGE_MANAGER=") {
			manager = strings.TrimPrefix(entry, "TEST_PACKAGE_MANAGER=")
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"test","version":"1.2.3","packageManager":"`+manager+`"}`), 0644); err != nil {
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
  echo "${TEST_BRANCH:-develop}"
elif [ "$command" = "git status --porcelain --untracked-files=normal" ]; then
  echo "$TEST_STATUS"
elif [ "$1" = "rev-parse" ] && [ "$2" = "--verify" ]; then
  if [ "$3" = "$DIFFERENT_REF" ]; then echo different; else echo same; fi
elif [ "$command" = "yarn --version" ]; then
  echo "${TEST_YARN_VERSION:-4.19.0}"
elif [ "$1" = "tag" ] && [ "$2" = "--list" ]; then
  echo "$TEST_TAG"
elif [ "$command" = "yarn version 1.2.4 --immediate" ] && [ "$TEST_SKIP_VERSION" != "1" ]; then
  printf '%s' '{"name":"test","version":"1.2.4","packageManager":"yarn@4.19.0"}' > package.json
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
	cmd.Env = append(cmd.Env, extraEnv...)
	output, err := cmd.CombinedOutput()
	commands, readErr := os.ReadFile(logPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(output), string(commands), err
}
