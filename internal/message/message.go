package message

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/cli/go-gh/v2"
	"github.com/kballard/go-shellquote"
)

var (
	bom = []byte{0xEF, 0xBB, 0xBF}
)

func getDefaultEditor() string {
	if e := os.Getenv("GIT_EDITOR"); e != "" {
		return e
	} else if e := os.Getenv("VISUAL"); e != "" {
		return e
	} else if e := os.Getenv("EDITOR"); e != "" {
		return e
	} else if runtime.GOOS == "windows" {
		return "notepad"
	} else {
		return "nano"
	}
}

func getEditor() (string, error) {
	stdout, _, err := gh.Exec("config", "get", "editor")
	if err != nil {
		return "", fmt.Errorf("'gh config get editor' failed: %v", err)
	}
	if editor := strings.TrimSpace(stdout.String()); len(editor) > 0 {
		return editor, nil
	}
	return getDefaultEditor(), nil
}

func ReadFile(path string) (string, error) {
	var data []byte
	var err error

	if path == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return "", fmt.Errorf("failed to read message file: %v", err)
	}

	return strings.TrimRight(string(bytes.TrimPrefix(data, bom)), "\n"), nil
}

func Edit(ioStreams *iostreams.IOStreams, message string) (string, error) {
	tmpFile, err := os.CreateTemp("", "gh-pr-revision-user-comment.*.md")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if runtime.GOOS == "windows" {
		if _, err := tmpFile.Write(bom); err != nil {
			return "", fmt.Errorf("failed to write bom: %v", err)
		}
	}

	if len(message) > 0 {
		if _, err := tmpFile.WriteString(message); err != nil {
			return "", fmt.Errorf("failed to write message: %v", err)
		}
	}

	if err := tmpFile.Close(); err != nil {
		return "", fmt.Errorf("failed to close tmp file: %v", err)
	}

	editor, err := getEditor()
	if err != nil {
		return "", fmt.Errorf("failed to determine editor: %v", err)
	}

	args, err := shellquote.Split(editor)
	if err != nil {
		return "", fmt.Errorf("shellquote.Split failed: %s", err)
	}

	args = append(args, tmpFile.Name())

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = ioStreams.In
	cmd.Stdout = ioStreams.Out
	cmd.Stderr = ioStreams.ErrOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("editor '%s' failed: %v", args[0], err)
	}

	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return "", fmt.Errorf("failed to read edited message: %v", err)
	}

	return string(bytes.TrimPrefix(data, bom)), nil
}
