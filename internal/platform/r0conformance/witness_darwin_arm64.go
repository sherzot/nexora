package r0conformance

import (
	"os"
	"path/filepath"
	"syscall"
)

func openJournal(root string, create bool) (*os.File, error) {
	canonical, e := filepath.EvalSymlinks(root)
	if e != nil || canonical != root || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return nil, ErrContinuity
	}
	dir, e := os.Lstat(root)
	if e != nil || !dir.IsDir() || dir.Mode().Perm() != 0700 {
		return nil, ErrContinuity
	}
	owner, ok := dir.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		return nil, ErrContinuity
	}
	flags := os.O_RDWR | syscall.O_NOFOLLOW
	if create {
		flags |= os.O_CREATE | os.O_EXCL
	}
	handle, e := os.OpenRoot(root)
	if e != nil {
		return nil, e
	}
	defer handle.Close()
	pinned, e := handle.Stat(".")
	if e != nil || !os.SameFile(dir, pinned) {
		return nil, ErrContinuity
	}
	f, e := handle.OpenFile("journal.bin", flags, 0600)
	if e != nil {
		return nil, e
	}
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 {
		f.Close()
		return nil, ErrContinuity
	}
	own, ok := st.Sys().(*syscall.Stat_t)
	if !ok || own.Uid != uint32(os.Geteuid()) {
		f.Close()
		return nil, ErrContinuity
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, ErrContinuity
	}
	return f, nil
}
func syncDirectory(root string) error {
	f, e := os.Open(root)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}
