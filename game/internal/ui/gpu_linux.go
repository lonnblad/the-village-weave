package ui

import (
	"os"
	"strings"
)

// Under WSL, Mesa draws in software (llvmpipe) unless told to use the
// d3d12 driver, which passes the drawing to the Windows GPU: on a big
// board that is 4 frames a second against 60. So ask for it when WSL
// offers a GPU (/dev/dxg) and nothing else was asked for. This runs
// before the window, and so the OpenGL driver, is created.
func init() {
	if os.Getenv("GALLIUM_DRIVER") != "" || !inWSL() {
		return
	}
	if _, err := os.Stat("/dev/dxg"); err != nil {
		return
	}
	os.Setenv("GALLIUM_DRIVER", "d3d12")
}

func inWSL() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		return true
	}
	v, err := os.ReadFile("/proc/sys/kernel/osrelease")
	return err == nil && strings.Contains(strings.ToLower(string(v)), "microsoft")
}
