package git

import (
	"bytes"
	"os/exec"
	"strings"
)

func ListFiles(repo, revision string) ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", revision)
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(bytes.TrimSpace(out)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil, nil
	}
	return lines, nil
}

func Blame(repo, revision, file string) ([]byte, error) {
	cmd := exec.Command("git", "blame", "--porcelain", revision, "--", file)
	cmd.Dir = repo
	return cmd.Output()
}

func GetLastCommitAuthor(repo, revision, file string, useCommitter bool) (string, string, error) {
	format := "%an"
	if useCommitter {
		format = "%cn"
	}
	cmd := exec.Command("git", "log", "-1", "--format="+format+"%n%H", revision, "--", file)
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return "", "", err
	}
	parts := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(parts) < 2 {
		return "Unknown", "unknown", nil
	}
	return parts[0], parts[1], nil
}
