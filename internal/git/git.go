package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Wrapper executes a git command and returns output/error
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
	return runGit("log", fmt.Sprintf("-n %d", n), "--pretty=format:%h - %s%n%b" )
}

// GetModifiedFiles returns a list of modified (but not staged) and untracked files
func GetModifiedFiles() ([]string, error) {
	// --porcelain gives a stable, easy-to-parse output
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
		// line format: "XY filename"
		// X = status of index, Y = status of work tree
		// We care about files that are NOT fully staged (so we can ask user)
		// Or untracked.
		// Actually, for the menu, we want everything that *could* be staged.
		
		parts := strings.Fields(line)
		if len(parts) >= 2 {
            // The filename is the last part(s), but let's handle spaces if needed (simple approach for now)
            // porcelain v1 might quote filenames with spaces.
			filename := strings.Trim(line[3:], "\"") 
			files = append(files, filename)
		}
	}
	return files, nil
}
