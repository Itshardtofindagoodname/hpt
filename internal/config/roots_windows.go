//go:build windows

package config

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// extraRoots returns the root of every fixed local drive other than the one
// holding the home folder. The home folder already covers the user's folders on
// its own drive; other fixed drives (for example D:\) are indexed from the root.
func extraRoots() []string {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var drives []string
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			drives = append(drives, string(rune('A'+i))+`:\`)
		}
	}
	return otherFixedDrives(Home(), drives, func(root string) uint32 {
		p, err := windows.UTF16PtrFromString(root)
		if err != nil {
			return windows.DRIVE_UNKNOWN
		}
		return windows.GetDriveType(p)
	})
}

// otherFixedDrives filters drives to fixed local disks other than home's drive,
// cleanly formatted as roots. Split out so tests can pass fake drives.
func otherFixedDrives(home string, drives []string, driveType func(string) uint32) []string {
	homeVol := strings.TrimRight(filepath.VolumeName(home), `\/`)
	var out []string
	for _, d := range drives {
		vol := strings.TrimRight(filepath.VolumeName(d), `\/`)
		if vol == "" || strings.EqualFold(vol, homeVol) || driveType(d) != windows.DRIVE_FIXED {
			continue
		}
		out = append(out, filepath.Clean(d))
	}
	return out
}
