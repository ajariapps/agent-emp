package activity

import (
	"runtime"

	"github.com/go-vgo/robotgo"
)

// Activity represents the current user activity
type Activity struct {
	WindowTitle  string
	AppName      string
	URL          string // Only available for browsers
}

// Tracker tracks user activity (active window, etc.)
type Tracker struct {
	lastTitle  string
	lastApp    string
}

// NewTracker creates a new activity tracker
func NewTracker() *Tracker {
	return &Tracker{}
}

// GetCurrentActivity returns the current user activity
func (t *Tracker) GetCurrentActivity() (*Activity, error) {
	// Get the active window title
	title := robotgo.GetTitle()

	// Get the name of the active application
	// Note: robotgo doesn't have a direct way to get app name on all platforms
	// We'll infer it from the window title or use platform-specific code
	appName := t.detectAppName(title)

	activity := &Activity{
		WindowTitle: title,
		AppName:     appName,
	}

	return activity, nil
}

// detectAppName tries to detect the application name from the window title
func (t *Tracker) detectAppName(title string) string {
	// Simple heuristic - in production, you'd use platform-specific APIs
	// For now, return the process name if available
	if runtime.GOOS == "windows" {
		pid := robotgo.GetPid()
		name, err := robotgo.FindName(pid)
		if err == nil && name != "" {
			return name
		}
	}

	// Fallback to extracting from window title
	// This is a simple implementation - real apps need better detection
	return extractAppNameFromTitle(title)
}

// extractAppNameFromTitle extracts app name from window title
func extractAppNameFromTitle(title string) string {
	// Try to extract the app name (first word or pattern matching)
	// This is a simple heuristic
	for i, c := range title {
		if c == ' ' || c == '-' || c == ':' || c == '|' {
			return title[:i]
		}
	}
	return title
}

// GetMousePosition returns the current mouse position
func GetMousePosition() (x, y int) {
	return robotgo.GetMousePos()
}

// IsKeyPressed checks if a key is pressed
func IsKeyPressed(key string) bool {
	return robotgo.KeyToggle(key)
}
