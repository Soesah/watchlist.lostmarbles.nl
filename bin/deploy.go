package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// PackageJSON maps the fields you want to extract from package.json
type PackageJSON struct {
	Name           string `json:"name"`
	Version        string `json:"version"`
	PackageManager string `json:"packageManager"`
}

type Version struct {
	Major int `json:"major"`
	Minor int `json:"minor"`
	Patch int `json:"patch"`
}

func getCurrentBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func gitOutput(args ...string) (string, error) {
	return commandOutput("git", args...)
}

func commandOutput(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", fmt.Errorf("%s %s: %w\nstderr: %s", name, strings.Join(args, " "), err, exitErr.Stderr)
		}
		return "", fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

func checkRepository() (string, error) {
	branch, err := getCurrentBranch()
	if err != nil {
		return "", fmt.Errorf("failed to get git branch: %w", err)
	}
	if branch != "develop" {
		return "", fmt.Errorf("only deploy from 'develop', currently on %q", branch)
	}
	status, err := gitOutput("status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return "", fmt.Errorf("failed to check worktree: %w", err)
	}
	if status != "" {
		return "", fmt.Errorf("worktree must be clean before deployment")
	}
	if err := runCommand("git", "fetch", "origin", "--tags",
		"refs/heads/develop:refs/remotes/origin/develop",
		"refs/heads/master:refs/remotes/origin/master"); err != nil {
		return "", fmt.Errorf("failed to fetch origin: %w", err)
	}
	for _, name := range []string{"develop", "master"} {
		local, err := gitOutput("rev-parse", "--verify", "refs/heads/"+name)
		if err != nil {
			return "", fmt.Errorf("failed to resolve local %s: %w", name, err)
		}
		remote, err := gitOutput("rev-parse", "--verify", "refs/remotes/origin/"+name)
		if err != nil {
			return "", fmt.Errorf("failed to resolve origin/%s: %w", name, err)
		}
		if local != remote {
			return "", fmt.Errorf("local %s must match origin/%s before deployment", name, name)
		}
	}
	if err := runCommand("git", "merge-base", "--is-ancestor", "refs/heads/master", "refs/heads/develop"); err != nil {
		return "", fmt.Errorf("master must be an ancestor of develop before deployment: %w", err)
	}
	return branch, nil
}

// nextSemver calculates the next semantic version based on bumpType ("major", "minor", or "patch").
func nextSemver(current, bumpType string) (string, error) {
	// Strip optional leading "v" (e.g., "v0.1.0" -> "0.1.0")
	clean := strings.TrimPrefix(current, "v")

	// Strip any pre-release or build metadata (e.g., "0.1.0-beta.1" -> "0.1.0")
	if idx := strings.IndexAny(clean, "-+"); idx != -1 {
		clean = clean[:idx]
	}

	parts := strings.Split(clean, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid semver format %q: expected MAJOR.MINOR.PATCH", current)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", fmt.Errorf("invalid major version %q: %w", parts[0], err)
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid minor version %q: %w", parts[1], err)
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return "", fmt.Errorf("invalid patch version %q: %w", parts[2], err)
	}

	switch strings.ToLower(bumpType) {
	case "major":
		major++
		minor = 0
		patch = 0
	case "minor":
		minor++
		patch = 0
	case "patch":
		patch++
	default:
		return "", fmt.Errorf("invalid bump type %q: must be 'major', 'minor', or 'patch'", bumpType)
	}

	return fmt.Sprintf("%d.%d.%d", major, minor, patch), nil
}

func parseSemver(v string) (Version, error) {
	// Strip optional leading "v" (e.g., "v1.2.3" -> "1.2.3")
	clean := strings.TrimPrefix(v, "v")

	// Strip any pre-release or build metadata (e.g., "1.2.3-alpha+001" -> "1.2.3")
	if idx := strings.IndexAny(clean, "-+"); idx != -1 {
		clean = clean[:idx]
	}

	parts := strings.Split(clean, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("invalid semver %q: expected MAJOR.MINOR.PATCH", v)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil || major < 0 {
		return Version{}, fmt.Errorf("invalid major version %q", parts[0])
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil || minor < 0 {
		return Version{}, fmt.Errorf("invalid minor version %q", parts[1])
	}

	patch, err := strconv.Atoi(parts[2])
	if err != nil || patch < 0 {
		return Version{}, fmt.Errorf("invalid patch version %q", parts[2])
	}

	return Version{
		Major: major,
		Minor: minor,
		Patch: patch,
	}, nil
}

func updateVersion(newVersion string) error {

	version, err := parseSemver(newVersion)
	if err != nil {
		return fmt.Errorf("invalid new version %q: %w", newVersion, err)
	}

	path := filepath.Join("./", "src/version.json")

	updatedData, err := json.MarshalIndent(version, "", "  ")

	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(path, updatedData, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	if err := runCommand("yarn", "version", newVersion, "--immediate"); err != nil {
		return fmt.Errorf("failed to update version: %w", err)
	}

	data, err := os.ReadFile("package.json")
	if err != nil {
		return fmt.Errorf("failed to read updated package.json: %w", err)
	}
	var pkg PackageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return fmt.Errorf("failed to parse updated package.json: %w", err)
	}
	if pkg.Version != newVersion {
		return fmt.Errorf("package.json version is %q, expected %q", pkg.Version, newVersion)
	}

	if err := runCommand("git", "add", "package.json", "src/version.json"); err != nil {
		return fmt.Errorf("failed to stage version files: %w", err)
	}
	commitMessage := "Release " + newVersion
	if err := runCommand("git", "commit", "-m", commitMessage, "--", "package.json", "src/version.json"); err != nil {
		return fmt.Errorf("failed to commit version files: %w", err)
	}
	tag := "v" + newVersion
	if err := runCommand("git", "tag", "-a", tag, "-m", tag); err != nil {
		return fmt.Errorf("failed to create release tag: %w", err)
	}
	return nil
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)

	// Runs the command, waits for it to finish, and captures stdout
	_, err := cmd.Output()
	if err != nil {
		// Extract stderr if the command exited with a non-zero status
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return fmt.Errorf("command %q failed: %w\nstderr: %s", name, err, string(exitErr.Stderr))
		}
		return fmt.Errorf("command %q failed: %w", name, err)
	}

	return nil
}

func main() {
	if err := deploy(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func deploy(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("\033[33mPlease provide an argument. \033[0mUsage: go run ./bin/deploy.go <major|minor|patch>")
	}

	deployType := args[0]

	branch, err := checkRepository()
	if err != nil {
		return fmt.Errorf("\033[33mDeployment preflight failed:\033[0m %w", err)
	}

	path := filepath.Join("./", "package.json")

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("\033[33mFailed to read %s: \033[0m%w", path, err)
	}

	// Parse the JSON into the struct
	var pkg PackageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return fmt.Errorf("\033[33mFailed to parse JSON: \033[0m%w", err)
	}

	updated, err := nextSemver(pkg.Version, deployType)
	if err != nil {
		return fmt.Errorf("\033[33mFailed to calculate next version: \033[0m%w", err)
	}

	expectedYarnVersion, ok := strings.CutPrefix(pkg.PackageManager, "yarn@")
	if !ok {
		return fmt.Errorf("package.json must pin Yarn in packageManager")
	}
	parsedYarnVersion, err := parseSemver(expectedYarnVersion)
	if err != nil {
		return fmt.Errorf("invalid pinned Yarn version %q: %w", expectedYarnVersion, err)
	}
	if parsedYarnVersion.Major != 4 {
		return fmt.Errorf("Yarn 4 is required, package.json pins %q", expectedYarnVersion)
	}
	yarnVersion, err := commandOutput("yarn", "--version")
	if err != nil {
		return fmt.Errorf("failed to check Yarn version: %w", err)
	}
	if yarnVersion != expectedYarnVersion {
		return fmt.Errorf("Yarn %s is required, found %q", expectedYarnVersion, yarnVersion)
	}
	tag := "v" + updated
	existingTag, err := gitOutput("tag", "--list", tag)
	if err != nil {
		return fmt.Errorf("failed to check release tag: %w", err)
	}
	if existingTag != "" {
		return fmt.Errorf("release tag %s already exists", tag)
	}

	fmt.Printf("\n     \033[1;37mDeploying application %v\033[0m\n", pkg.Name)

	fmt.Printf("\n\033[90m  I. \033[31mSwitching to master\033[0m")
	if err := runCommand("git", "checkout", "master"); err != nil {
		return fmt.Errorf("\n     \033[33mFailed to switch to branch 'master', found '%v'\033[0m. \033[33mOnly deploy from 'develop'\033[0m, (%w)", branch, err)
	}
	fmt.Printf("\n     Switched to branch 'master'")

	fmt.Printf("\n\033[90m II. \033[31mUpdating with develop\033[0m")
	if err := runCommand("git", "rebase", "develop"); err != nil {
		return fmt.Errorf("\n     \033[33mFailed to rebase 'master' on 'develop', \033[0m. \033[33m(%w)", err)
	}
	fmt.Printf("\n     Rebased 'master' on branch 'develop'")

	fmt.Printf("\n\033[90mIII. \033[31mUpdating version\033[0m")
	fmt.Printf("\n     Current version is %v", pkg.Version)

	if err := updateVersion(updated); err != nil {
		return fmt.Errorf("\n     \033[33mFailed to update version.json. \033[33m(%w)", err)
	}
	fmt.Printf("\n     Updated to new %v version %v", deployType, updated)

	fmt.Printf("\n\033[90m IV. \033[31mCreating a tag for release %v\033[0m", updated)

	if err := runCommand("git", "push", "origin", "refs/tags/"+tag, "-q"); err != nil {
		return fmt.Errorf("\n     \033[33mFailed to push tags. \033[33m(%w)", err)
	}
	fmt.Printf("\n     Tagged 'master' as %v", updated)

	if err := runCommand("git", "push", "origin", "master", "-q"); err != nil {
		return fmt.Errorf("\n     \033[33mFailed to push branch 'master'. \033[33m(%w)", err)
	}
	fmt.Printf("\n     Pushed branch 'master' to 'origin/master'")

	fmt.Printf("\n\033[90m  V. \033[31mDeploying\033[0m")

	if err := runCommand("yarn", "run", "deploy"); err != nil {
		return fmt.Errorf("\n     \033[33mFailed to deploy. \033[33m(%w)", err)
	}
	fmt.Printf("\n     Deployed successfully")

	fmt.Printf("\n\033[90m VI. \033[31mSwitching back to develop\033[0m")

	if err := runCommand("git", "checkout", "develop", "-q"); err != nil {
		return fmt.Errorf("\n     \033[33mFailed to checkout develop. \033[33m(%w)", err)
	}
	fmt.Printf("\n     Switched to branch 'develop'")

	fmt.Printf("\n\033[90mVII. \033[31mFinishing, rebasing develop\033[0m")

	if err := runCommand("git", "rebase", "master"); err != nil {
		return fmt.Errorf("\n     \033[33mFailed to rebase 'develop' on 'master'. \033[33m(%w)", err)
	}
	fmt.Printf("\n     Rebased 'develop' on branch 'master'")

	if err := runCommand("git", "push", "origin", "develop", "-q"); err != nil {
		return fmt.Errorf("\n     \033[33mFailed push branch 'develop'. \033[33m(%w)", err)
	}
	fmt.Printf("\n     Pushed branch 'develop' to 'origin/develop'")

	fmt.Printf("\n\n     \033[1;37mApplication %v deployed successfully \033[0m\n", pkg.Name)

	fmt.Printf("\n")
	return nil
}
