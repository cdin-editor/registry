//go:build linux

package workspace

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestRenameDirectoryNoReplaceExplainsUnsupportedFilesystem(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{name: "invalid argument", err: unix.EINVAL},
		{name: "operation not supported", err: unix.EOPNOTSUPP},
		{name: "syscall unavailable", err: unix.ENOSYS},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			calls := 0
			err := renameDirectoryNoReplaceWith(
				func(oldDirFD int, oldPath string, newDirFD int, newPath string, flags uint) error {
					calls++
					if oldDirFD != unix.AT_FDCWD || newDirFD != unix.AT_FDCWD {
						t.Fatalf("renameat2 dirfds = (%d, %d), want AT_FDCWD", oldDirFD, newDirFD)
					}
					if oldPath != "/stage" || newPath != "/published" {
						t.Fatalf("renameat2 paths = (%q, %q), want /stage -> /published", oldPath, newPath)
					}
					if flags != unix.RENAME_NOREPLACE {
						t.Fatalf("renameat2 flags = %d, want RENAME_NOREPLACE", flags)
					}
					return testCase.err
				},
				"/stage",
				"/published",
			)

			if calls != 1 {
				t.Fatalf("renameat2 calls = %d, want exactly one; unsafe fallback is forbidden", calls)
			}
			if err == nil {
				t.Fatal("rename error = nil, want unsupported-filesystem diagnostic")
			}
			if !errors.Is(err, testCase.err) {
				t.Fatalf("rename error %v does not preserve underlying errno %v", err, testCase.err)
			}
			for _, fragment := range []string{
				"atomic renameat2(RENAME_NOREPLACE) is unavailable on this kernel/filesystem",
				"kernel/filesystem combination that supports atomic no-replace directory publication",
				"for WSL, use the WSL Linux filesystem",
				"will not fall back to an overwrite-capable rename",
			} {
				if !strings.Contains(err.Error(), fragment) {
					t.Fatalf("rename error %q does not contain %q", err, fragment)
				}
			}
		})
	}
}

func TestRenameDirectoryNoReplaceDoesNotFallbackAfterUnsupportedSyscall(t *testing.T) {
	calls := 0
	err := renameDirectoryNoReplaceWith(
		func(int, string, int, string, uint) error {
			calls++
			return unix.EINVAL
		},
		"/stage",
		"/published",
	)
	if err == nil {
		t.Fatal("rename error = nil, want fail-closed result")
	}
	if calls != 1 {
		t.Fatalf("filesystem syscall calls = %d, want 1; plain rename fallback must not run", calls)
	}
	if !strings.Contains(err.Error(), "Registry will not fall back") {
		t.Fatalf("rename error is not actionable: %v", err)
	}
}
