package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func RevParse(ref string) (string, error) {
	out, err := exec.Command("git", "rev-parse", ref).Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("'git rev-parse %s' failed: %v\nstdout=\n%s\nstderr=\n%s",
				ref, ee, string(out), string(ee.Stderr))
		}
		return "", fmt.Errorf("'git rev-parse %s' failed: %v\nstdout=\n%s", ref, err, string(out))
	}
	return strings.TrimSpace(string(out)), nil
}

func HasCommit(hash string) bool {
	args := []string{"cat-file", "-e", hash}
	cmd := exec.CommandContext(context.Background(), "git", args...)
	if err := cmd.Run(); err == nil {
		return true
	}
	return false
}
