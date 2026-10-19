package gamefile

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func acquireProcessLock(path string) (*lockedFile, error) {
	fd, err := unix.Open(path, unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	if err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		closeErr := file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
			return nil, errors.Join(ErrStoreLocked, closeErr)
		}
		return nil, errors.Join(err, closeErr)
	}
	return &lockedFile{file: file}, nil
}

type lockedFile struct {
	file *os.File
}

func (f *lockedFile) Close() error {
	return f.file.Close()
}
