package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("git error: %s - %v", stderr.String(), err)
	}
	return strings.TrimSpace(out.String()), nil
}

func IsRepo() bool {
	_, err := runGit("rev-parse", "--is-inside-work-tree")
	return err == nil
}

func GetStagedDiff() (string, error) {
	return runGit("diff", "--cached")
}

func GetStagedFiles() ([]string, error) {
	out, err := runGit("diff", "--cached", "--name-only")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}

func StageAll() error {
	_, err := runGit("add", ".")
	return err
}

func StageFiles(files []string) error {
	if len(files) == 0 {
		return nil
	}
	args := append([]string{"add"}, files...)
	_, err := runGit(args...)
	return err
}

func Commit(msg string) error {
	_, err := runGit("commit", "-m", msg)
	return err
}

func GetLastCommits(n int) (string, error) {
	return runGit("log", fmt.Sprintf("-n %d", n), "--pretty=format:%h - %s%n%b")
}

func GetModifiedFiles() ([]string, error) {
	out, err := runGit("status", "--porcelain")
	if err != nil {
		return nil, err
	}

	var files []string
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 2 {
			filename := strings.Trim(line[3:], "\"")
			files = append(files, filename)
		}
	}
	return files, nil
}
