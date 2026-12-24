//go:build windows

package config

import (
	"slices"
	"testing"

	"golang.org/x/sys/windows"
)

func TestOtherFixedDrives(t *testing.T) {
	drives := []string{`C:\`, `D:\`, `E:\`, `F:\`, `G:\`}
	types := map[string]uint32{
		`C:\`: windows.DRIVE_FIXED,
		`D:\`: windows.DRIVE_FIXED,
		`E:\`: windows.DRIVE_CDROM,
		`F:\`: windows.DRIVE_REMOTE,
		`G:\`: windows.DRIVE_FIXED,
	}
	kind := func(root string) uint32 { return types[root] }
	if got, want := otherFixedDrives(`C:\Users\me`, drives, kind), []string{`D:\`, `G:\`}; !slices.Equal(got, want) {
		t.Fatalf("home on C: got %v, want %v", got, want)
	}
	if got, want := otherFixedDrives(`D:\Users\me`, drives, kind), []string{`C:\`, `G:\`}; !slices.Equal(got, want) {
		t.Fatalf("home on D: got %v, want %v", got, want)
	}
}
