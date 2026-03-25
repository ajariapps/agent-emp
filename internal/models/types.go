package models

import "time"

// RegisterRequest represents agent registration request
type RegisterRequest struct {
	Hostname   string `json:"hostname"`
	OSType     string `json:"os_type"`
	OSVersion  string `json:"os_version"`
	IPAddress  string `json:"ip_address"`
	MACAddress string `json:"mac_address"`
}

// RegisterResponse represents agent registration response
type RegisterResponse struct {
	EmployeeID string `json:"employee_id"`
	APIToken   string `json:"api_token"`
	Message    string `json:"message"`
}

// HeartbeatRequest represents heartbeat request
type HeartbeatRequest struct {
	Hostname string `json:"hostname"`
}

// HeartbeatResponse represents heartbeat response
type HeartbeatResponse struct {
	Status   string `json:"status"`
	Message  string `json:"message"`
	APIToken string `json:"api_token,omitempty"`
}

// Activity represents employee activity
type Activity struct {
	WindowTitle    string `json:"window_title"`
	AppName        string `json:"app_name"`
	URL            string `json:"url"`
	ActivityType   string `json:"activity_type"`
	Notes          string `json:"notes"`
	DurationSeconds int    `json:"duration_seconds"`
	Timestamp      string `json:"timestamp"`
}

// Screenshot represents a screenshot capture
type Screenshot struct {
	ImageData   string `json:"image_data"` // Base64 encoded
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	WindowTitle string `json:"window_title"`
	AppName     string `json:"app_name"`
	Timestamp   string `json:"timestamp"`
}

// ScreenshotResponse represents screenshot upload response
type ScreenshotResponse struct {
	ID       string `json:"id"`
	FilePath string `json:"file_path"`
	URL      string `json:"url"`
	Message  string `json:"message"`
}

// Employee represents an employee/agent
type Employee struct {
	ID         string     `json:"id"`
	Hostname   string     `json:"hostname"`
	OSType     string     `json:"os_type"`
	OSVersion  string     `json:"os_version"`
	IPAddress  string     `json:"ip_address"`
	MACAddress string     `json:"mac_address"`
	Status     string     `json:"status"`
	LastSeen   *time.Time `json:"last_seen"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
