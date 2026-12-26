//go:build !linux

package library

import "syscall"

// Free returns how many bytes are left on the drive with the podcasts folder.
func (l *Library) Free() (uint64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(l.dir, &stat); err != nil {
		return 0, err
	}
	return stat.Bavail * uint64(stat.Bsize), nil
}
