package idle

import (
	"sync"
	"time"

	"github.com/go-vgo/robotgo"
)

// Detector detects user idle time
type Detector struct {
	mu               sync.Mutex
	lastActivityTime time.Time
	idleThreshold    time.Duration
	stopChan         chan struct{}
	mousePos         struct {
		x, y int
	}
}

// NewDetector creates a new idle detector
func NewDetector(idleThreshold time.Duration) *Detector {
	d := &Detector{
		lastActivityTime: time.Now(),
		idleThreshold:    idleThreshold,
		stopChan:         make(chan struct{}),
		mousePos: struct{ x, y int }{x: -1, y: -1},
	}

	// Initialize mouse position
	x, y := robotgo.GetMousePos()
	d.mousePos.x = x
	d.mousePos.y = y

	return d
}

// Start starts the idle detector
func (d *Detector) Start() {
	go d.monitor()
}

// Stop stops the idle detector
func (d *Detector) Stop() {
	close(d.stopChan)
}

// monitor monitors user activity
func (d *Detector) monitor() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			d.checkActivity()
		case <-d.stopChan:
			return
		}
	}
}

// checkActivity checks if there's any user activity
func (d *Detector) checkActivity() {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Check mouse movement
	x, y := robotgo.GetMousePos()
	mouseMoved := x != d.mousePos.x || y != d.mousePos.y

	if mouseMoved {
		d.mousePos.x = x
		d.mousePos.y = y
		d.lastActivityTime = time.Now()
		return
	}

	// In a real implementation, you'd also check:
	// - Keyboard input (using platform-specific APIs)
	// - Mouse clicks
	// - Scroll events
	// For now, we just track mouse position
}

// IsIdle returns true if the user has been idle for longer than the threshold
func (d *Detector) IsIdle() bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	return time.Since(d.lastActivityTime) > d.idleThreshold
}

// GetIdleTime returns how long the user has been idle
func (d *Detector) GetIdleTime() time.Duration {
	d.mu.Lock()
	defer d.mu.Unlock()

	return time.Since(d.lastActivityTime)
}

// GetLastActivityTime returns the last time activity was detected
func (d *Detector) GetLastActivityTime() time.Time {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.lastActivityTime
}

// UpdateActivity updates the last activity time (call this when you detect activity)
func (d *Detector) UpdateActivity() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.lastActivityTime = time.Now()
}
