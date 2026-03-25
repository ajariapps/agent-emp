package screenshot

import (
	"fmt"

	"github.com/go-vgo/robotgo"
)

// Capture captures the entire primary screen
func Capture() ([]byte, int, int, error) {
	// Capture the primary screen using robotgo
	img := robotgo.CaptureScreen()
	if img == nil {
		return nil, 0, 0, ErrNoDisplay
	}

	width := img.Width
	height := img.Height

	return img.Data, width, height, nil
}

// CaptureRect captures a specific region of the screen
func CaptureRect(x, y, width, height int) ([]byte, error) {
	img := robotgo.CaptureScreen(x, y, width, height)
	if img == nil {
		return nil, ErrNoDisplay
	}

	return img.Data, nil
}

// NumDisplays returns the number of displays
func NumDisplays() int {
	// robotgo doesn't have a direct NumDisplays function
	// We'll return 1 for the primary display
	return 1
}

// GetDisplayBounds returns the bounds of a specific display
func GetDisplayBounds(displayIndex int) (int, int, int, int) {
	// Get screen size using robotgo
	width, height := robotgo.GetScreenSize()
	return 0, 0, width, height
}

// ErrNoDisplay is returned when no display is found
var ErrNoDisplay = fmt.Errorf("no display found")
