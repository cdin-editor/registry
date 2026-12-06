//go:build linux

package workspace

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

type renameat2Func func(oldDirFD int, oldPath string, newDirFD int, newPath string, flags uint) error

// renameDirectoryNoReplace performs an atomic same-filesystem directory rename
// and fails when the destination exists, including when it is an empty directory.
func renameDirectoryNoReplace(oldPath, newPath string) error {
	return renameDirectoryNoReplaceWith(unix.Renameat2, oldPath, newPath)
}

// renameDirectoryNoReplaceWith keeps the syscall boundary injectable for tests.
// It must never fall back to plain rename: that could overwrite an empty
// destination created by a concurrent publisher.
func renameDirectoryNoReplaceWith(renameat2 renameat2Func, oldPath, newPath string) error {
	err := renameat2(unix.AT_FDCWD, oldPath, unix.AT_FDCWD, newPath, unix.RENAME_NOREPLACE)
	if errors.Is(err, unix.EEXIST) {
		err = os.ErrExist
	}
	if errors.Is(err, unix.EINVAL) || errors.Is(err, unix.EOPNOTSUPP) || errors.Is(err, unix.ENOSYS) {
		err = fmt.Errorf(
			"atomic renameat2(RENAME_NOREPLACE) is unavailable on this kernel/filesystem; use a kernel/filesystem combination that supports atomic no-replace directory publication (for WSL, use the WSL Linux filesystem). Registry will not fall back to an overwrite-capable rename: %w",
			err,
		)
	}
	if err != nil {
		return &os.LinkError{Op: "rename", Old: oldPath, New: newPath, Err: err}
	}
	return nil
}
