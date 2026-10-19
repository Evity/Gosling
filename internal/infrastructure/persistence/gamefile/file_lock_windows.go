package gamefile

import (
	"errors"

	"golang.org/x/sys/windows"
)

func acquireProcessLock(path string) (*lockedFile, error) {
	handle, err := windows.CreateFile(
		windows.StringToUTF16Ptr(path),
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_ALWAYS,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT,
		0,
	)
	if err != nil {
		return nil, err
	}
	var info windows.ByHandleFileInformation
	if err = windows.GetFileInformationByHandle(handle, &info); err != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		closeErr := windows.CloseHandle(handle)
		if err != nil {
			return nil, errors.Join(err, closeErr)
		}
		return nil, errors.Join(errors.New("catalog lock cannot be a reparse point"), closeErr)
	}
	overlapped := &windows.Overlapped{}
	err = windows.LockFileEx(handle, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, overlapped)
	if err != nil {
		closeErr := windows.CloseHandle(handle)
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return nil, errors.Join(ErrStoreLocked, closeErr)
		}
		return nil, errors.Join(err, closeErr)
	}
	return &lockedFile{handle: handle, overlapped: overlapped}, nil
}

type lockedFile struct {
	handle     windows.Handle
	overlapped *windows.Overlapped
}

func (f *lockedFile) Close() error {
	unlockErr := windows.UnlockFileEx(f.handle, 0, 1, 0, f.overlapped)
	closeErr := windows.CloseHandle(f.handle)
	return errors.Join(unlockErr, closeErr)
}
