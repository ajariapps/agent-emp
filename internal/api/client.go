package api

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/employee-monitoring/agent/internal/models"
)

// Client is the HTTP client for communicating with the server
type Client struct {
	client    *resty.Client
	serverURL string
	apiToken  string
}

// NewClient creates a new API client
func NewClient(serverURL string) *Client {
	client := resty.New().
		SetTimeout(30 * time.Second).
		SetRetryCount(3).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(5 * time.Second).
		AddRetryCondition(func(r *resty.Response, err error) bool {
			// Retry on network errors or 5xx errors
			return err != nil || r.StatusCode() >= 500
		})

	return &Client{
		client:    client,
		serverURL: serverURL,
	}
}

// SetAPIToken sets the API token for authentication
func (c *Client) SetAPIToken(token string) {
	c.apiToken = token
	c.client.SetAuthToken(token)
}

// Register registers the agent with the server
func (c *Client) Register(req *models.RegisterRequest) (*models.RegisterResponse, error) {
	var resp models.RegisterResponse

	response, err := c.client.R().
		SetBody(req).
		SetResult(&resp).
		Post(c.serverURL + "/api/v1/agents/register")

	if err != nil {
		return nil, fmt.Errorf("failed to register: %w", err)
	}

	if response.IsError() {
		return nil, fmt.Errorf("registration failed: %s", response.String())
	}

	return &resp, nil
}

// Heartbeat sends a heartbeat to the server
func (c *Client) Heartbeat(req *models.HeartbeatRequest) (*models.HeartbeatResponse, error) {
	var resp models.HeartbeatResponse

	response, err := c.client.R().
		SetBody(req).
		SetResult(&resp).
		Post(c.serverURL + "/api/v1/agents/heartbeat")

	if err != nil {
		return nil, fmt.Errorf("failed to send heartbeat: %w", err)
	}

	if response.IsError() {
		return nil, fmt.Errorf("heartbeat failed: %s", response.String())
	}

	// Update API token if provided
	if resp.APIToken != "" {
		c.SetAPIToken(resp.APIToken)
	}

	return &resp, nil
}

// LogActivity sends activity log to the server
func (c *Client) LogActivity(activity *models.Activity) error {
	response, err := c.client.R().
		SetBody(activity).
		Post(c.serverURL + "/api/v1/activity")

	if err != nil {
		return fmt.Errorf("failed to log activity: %w", err)
	}

	if response.IsError() {
		return fmt.Errorf("activity logging failed: %s", response.String())
	}

	return nil
}

// UploadScreenshot uploads a screenshot to the server
func (c *Client) UploadScreenshot(screenshot *models.Screenshot) (*models.ScreenshotResponse, error) {
	var resp models.ScreenshotResponse

	response, err := c.client.R().
		SetBody(screenshot).
		SetResult(&resp).
		Post(c.serverURL + "/api/v1/screenshots")

	if err != nil {
		return nil, fmt.Errorf("failed to upload screenshot: %w", err)
	}

	if response.IsError() {
		return nil, fmt.Errorf("screenshot upload failed: %s", response.String())
	}

	return &resp, nil
}

// GetServerInfo retrieves server information
func (c *Client) GetServerInfo() (map[string]interface{}, error) {
	var result map[string]interface{}

	response, err := c.client.R().
		SetResult(&result).
		Get(c.serverURL + "/api/v1/agents/info")

	if err != nil {
		return nil, fmt.Errorf("failed to get server info: %w", err)
	}

	if response.IsError() {
		return nil, fmt.Errorf("failed to retrieve server info: %s", response.String())
	}

	return result, nil
}

// HealthCheck performs a health check on the server
func (c *Client) HealthCheck() error {
	response, err := c.client.R().
		Get(c.serverURL + "/health")

	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	if response.IsError() {
		return fmt.Errorf("server unhealthy: %s", response.String())
	}

	return nil
}

// Helper function to encode image to base64
func encodeImageToBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}
