//go:build !windows

package cli

import (
	"errors"
	"fmt"
	"os"
)

func removeExecutable(path string) (bool, error) {
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrPermission) {
			return false, fmt.Errorf("remove %s: %w (try running with sudo)", path, err)
		}
		return false, fmt.Errorf("remove %s: %w", path, err)
	}
	return false, nil
}
