package ui

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Screenshots: press F12 or click the camera button in the top-right
// corner to save the current frame as a PNG. The button and the "saved"
// notice are drawn after the capture, so they don't appear in the image.

const toastFrames = 180 // how long the "saved" notice stays, at 60 fps

// cameraButton returns the button's rectangle, in design units.
func cameraButton() image.Rectangle {
	w := int(disp.w)
	return image.Rect(w-62, 10, w-12, 48)
}

type screenshotter struct {
	requested bool
	toast     string
	toastLeft int
}

// update reports whether the camera button consumed this frame's click.
func (s *screenshotter) update() (clicked bool) {
	if s.toastLeft > 0 {
		s.toastLeft--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF12) {
		s.requested = true
	}
	if cursor().In(cameraButton()) && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		s.requested = true
		return true
	}
	return false
}

// capture saves screen if a screenshot was requested. Call it after the
// scene is drawn and before drawing the overlay.
func (s *screenshotter) capture(screen *ebiten.Image) {
	if !s.requested {
		return
	}
	s.requested = false
	path, err := saveScreenshot(screen, screenshotDir(), time.Now())
	if err != nil {
		s.toast = "Screenshot failed: " + err.Error()
	} else {
		s.toast = "Saved " + path
	}
	s.toastLeft = toastFrames
}

// drawOverlay draws the camera button and the latest notice.
func (s *screenshotter) drawOverlay(screen *ebiten.Image, f *fonts) {
	r := cameraButton()
	x, y, w, h := rectF(r)
	fill := colorButton
	if cursor().In(r) {
		fill = colorButtonHover
	}
	fillRect(screen, x, y, w, h, fill)
	strokeRect(screen, x, y, w, h, 2, colorButtonEdge)
	// Camera icon.
	cx, cy := x+w/2, y+h/2+2
	fillRect(screen, cx-6, cy-13, 12, 5, colorText)
	fillRect(screen, cx-15, cy-9, 30, 19, colorText)
	fillCircle(screen, cx, cy, 7, fill)
	fillCircle(screen, cx, cy, 4, colorText)

	if s.toastLeft > 0 {
		tw := measure(s.toast, f.small) + 24
		tx := x + w - tw
		ty := y + h + 8
		fillRect(screen, tx, ty, tw, 30, colorButton)
		strokeRect(screen, tx, ty, tw, 30, 1.5, colorButtonEdge)
		drawCentered(screen, s.toast, f.small, tx+tw/2, ty+15, colorText)
	}
}

// screenshotDir is where screenshots go: the workspace's screenshots/
// folder when started with `bazel run`, otherwise ./screenshots.
func screenshotDir() string {
	if ws := os.Getenv("BUILD_WORKSPACE_DIRECTORY"); ws != "" {
		return filepath.Join(ws, "screenshots")
	}
	return "screenshots"
}

// saveScreenshot writes img as a PNG named after t into dir and returns
// the file's path.
func saveScreenshot(img *ebiten.Image, dir string, t time.Time) (string, error) {
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	img.ReadPixels(rgba.Pix)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("village-weave_%s.png", t.Format("2006-01-02_15-04-05.000")))
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	if err := png.Encode(f, rgba); err != nil {
		f.Close()
		return "", err
	}
	return path, f.Close()
}
