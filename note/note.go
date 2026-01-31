package note

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/aphilas/periodicnotes/format"
)

func Open(vaultPath, pathPattern, editor string, t time.Time) error {
	if vaultPath == "" {
		return errors.New("vaultPath not configured")
	}
	if pathPattern == "" {
		return errors.New("path pattern not configured")
	}

	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		return errors.New("editor not configured and $EDITOR not set")
	}

	relativePath := format.Format(pathPattern, t)
	fullPath := filepath.Join(vaultPath, relativePath)

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		f, err := os.Create(fullPath)
		if err != nil {
			return err
		}
		f.Close()
	}

	cmd := exec.Command(editor, fullPath)
	return cmd.Run()
}
