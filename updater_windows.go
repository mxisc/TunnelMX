//go:build windows

package main

import (
	"os"
	"os/exec"
)

func checkFreeSpace(string, int64) error {
	return nil
}

func replaceExecutable(newPath, exePath string) error {
	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)
	if err := os.Rename(exePath, oldPath); err != nil {
		return err
	}
	if err := os.Rename(newPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		return err
	}
	return nil
}

func isSupervisedProcess() bool {
	return false
}

func restartProcess(exePath string, args []string) error {
	var childArgs []string
	if len(args) > 1 {
		childArgs = args[1:]
	}
	cmd := exec.Command(exePath, childArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		oldPath := exePath + ".old"
		if _, statErr := os.Stat(oldPath); statErr == nil {
			_ = os.Remove(exePath)
			_ = os.Rename(oldPath, exePath)
		}
		return err
	}
	return nil
}
