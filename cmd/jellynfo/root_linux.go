package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// nobody is the account the app works as. It exists only inside the container.
const nobody = 65532

// dropRoot gives up all special rights. The container starts as root only to
// read the .env secret, which belongs to you, and to own its data folder.
func dropRoot(dataDir string) error {
	if os.Getuid() != 0 {
		return nil // "user:" is set in the compose file
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return fmt.Errorf("can't use the data folder: %w", err)
	}
	err := filepath.WalkDir(dataDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		i, err := d.Info()
		if err != nil {
			return err
		}
		if s, ok := i.Sys().(*syscall.Stat_t); ok && s.Uid == nobody && s.Gid == nobody {
			return nil
		}
		return os.Lchown(p, nobody, nobody)
	})
	if err != nil {
		return fmt.Errorf("can't take over the data folder: %w", err)
	}
	if err := errors.Join(syscall.Setgroups([]int{}), syscall.Setgid(nobody), syscall.Setuid(nobody)); err != nil {
		return fmt.Errorf("can't give up root rights: %w", err)
	}
	if syscall.Setuid(0) == nil {
		return errors.New("root rights are still there")
	}
	return nil
}
