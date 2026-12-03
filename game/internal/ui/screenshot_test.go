package ui

import (
	"path/filepath"
	"testing"
)

func TestScreenshotDirUsesBazelWorkspace(t *testing.T) {
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", "/work/space")
	if got := screenshotDir(); got != filepath.Join("/work/space", "screenshots") {
		t.Errorf("screenshotDir() = %q", got)
	}
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", "")
	if got := screenshotDir(); got != "screenshots" {
		t.Errorf("screenshotDir() without bazel = %q, want screenshots", got)
	}
}
