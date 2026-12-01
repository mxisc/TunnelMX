//go:build !windows

package main

import (
	"fmt"
	"io"
	"os"
	"syscall"
)

func checkFreeSpace(dir string, artifactSize int64) error {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return nil
	}
	avail := uint64(st.Bavail) * uint64(st.Bsize)
	needed := uint64(12 << 20)
	if artifactSize > 0 {
		needed = uint64(artifactSize)*2 + uint64(2<<20)
	}
	if avail < needed {
		return fmt.Errorf("insufficient disk space in %s: %d bytes free, need %d", dir, avail, needed)
	}
	return nil
}

func copyBackupFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(dst)
	}
	return err
}

func replaceExecutable(newPath, exePath string) error {
	bakPath := exePath + ".bak"
	_ = os.Remove(bakPath)
	// Best-effort backup; ignore errors on tight flash filesystems.
	_ = copyBackupFile(exePath, bakPath)
	return os.Rename(newPath, exePath)
}

func isSupervisedProcess() bool {
	if os.Getenv("INVOCATION_ID") != "" {
		return true
	}
	if svc := os.Getenv("XPC_SERVICE_NAME"); svc != "" && svc != "0" {
		return true
	}
	if os.Getppid() == 1 {
		if _, err := os.Stat("/etc/openwrt_release"); err == nil {
			return true
		}
	}
	return false
}

func restartProcess(exePath string, args []string) error {
	if isSupervisedProcess() {
		return nil
	}
	err := syscall.Exec(exePath, args, os.Environ())
	if err != nil {
		bakPath := exePath + ".bak"
		if _, statErr := os.Stat(bakPath); statErr == nil {
			_ = os.Rename(bakPath, exePath)
		}
	}
	return err
}
