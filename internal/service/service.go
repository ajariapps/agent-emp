package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"runtime"
	"time"

	"go.uber.org/zap"

	"github.com/employee-monitoring/agent/internal/activity"
	"github.com/employee-monitoring/agent/internal/api"
	"github.com/employee-monitoring/agent/internal/config"
	"github.com/employee-monitoring/agent/internal/idle"
	"github.com/employee-monitoring/agent/internal/models"
	"github.com/employee-monitoring/agent/internal/screenshot"
)

// Service represents the monitoring service
type Service struct {
	config          *config.Config
	logger          *zap.Logger
	client          *api.Client
	activityTracker *activity.Tracker
	idleDetector    *idle.Detector
	stopChan        chan struct{}
	ctx             context.Context
	cancel          context.CancelFunc
}

// NewService creates a new monitoring service
func NewService(cfg *config.Config, logger *zap.Logger) *Service {
	ctx, cancel := context.WithCancel(context.Background())

	return &Service{
		config:          cfg,
		logger:          logger,
		client:          api.NewClient(cfg.ServerURL),
		activityTracker: activity.NewTracker(),
		idleDetector:    idle.NewDetector(time.Duration(cfg.IdleThreshold) * time.Second),
		stopChan:        make(chan struct{}),
		ctx:             ctx,
		cancel:          cancel,
	}
}

// Start starts the monitoring service
func (s *Service) Start() error {
	s.logger.Info("Starting employee monitoring service")

	// Register with server
	if err := s.register(); err != nil {
		return fmt.Errorf("failed to register: %w", err)
	}

	// Start idle detector
	s.idleDetector.Start()

	// Start background tasks
	go s.runHeartbeat()
	go s.runActivityTracking()
	go s.runScreenshotCapture()

	s.logger.Info("Monitoring service started successfully")
	return nil
}

// Stop stops the monitoring service
func (s *Service) Stop() error {
	s.logger.Info("Stopping monitoring service")

	s.idleDetector.Stop()
	s.cancel()
	close(s.stopChan)

	s.logger.Info("Monitoring service stopped")
	return nil
}

// register registers the agent with the server
func (s *Service) register() error {
	hostname, err := config.GetHostname()
	if err != nil {
		return err
	}

	req := &models.RegisterRequest{
		Hostname:  hostname,
		OSType:    runtime.GOOS,
		OSVersion: getOSVersion(),
	}

	resp, err := s.client.Register(req)
	if err != nil {
		return err
	}

	s.logger.Info("Successfully registered with server",
		zap.String("employee_id", resp.EmployeeID))

	s.client.SetAPIToken(resp.APIToken)
	return nil
}

// runHeartbeat sends periodic heartbeats to the server
func (s *Service) runHeartbeat() {
	ticker := time.NewTicker(s.config.GetHeartbeatInterval())
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			hostname, _ := config.GetHostname()
			req := &models.HeartbeatRequest{
				Hostname: hostname,
			}

			if _, err := s.client.Heartbeat(req); err != nil {
				s.logger.Error("Failed to send heartbeat", zap.Error(err))
			} else {
				s.logger.Debug("Heartbeat sent successfully")
			}

		case <-s.ctx.Done():
			return
		}
	}
}

// runActivityTracking tracks user activity
func (s *Service) runActivityTracking() {
	ticker := time.NewTicker(s.config.GetActivityInterval())
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if s.idleDetector.IsIdle() {
				s.logger.Debug("User is idle, skipping activity tracking")
				continue
			}

			activity, err := s.activityTracker.GetCurrentActivity()
			if err != nil {
				s.logger.Error("Failed to get current activity", zap.Error(err))
				continue
			}

			// Log activity
			act := &models.Activity{
				WindowTitle:    activity.WindowTitle,
				AppName:        activity.AppName,
				ActivityType:   "window_change",
				Timestamp:      time.Now().Format(time.RFC3339),
			}

			if err := s.client.LogActivity(act); err != nil {
				s.logger.Error("Failed to log activity", zap.Error(err))
			}

			s.idleDetector.UpdateActivity()

		case <-s.ctx.Done():
			return
		}
	}
}

// runScreenshotCapture captures screenshots periodically
func (s *Service) runScreenshotCapture() {
	ticker := time.NewTicker(s.config.GetScreenshotInterval())
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if s.idleDetector.IsIdle() {
				s.logger.Debug("User is idle, skipping screenshot capture")
				continue
			}

			// Capture screenshot
			data, width, height, err := screenshot.Capture()
			if err != nil {
				s.logger.Error("Failed to capture screenshot", zap.Error(err))
				continue
			}

			// Get current activity
			activity, _ := s.activityTracker.GetCurrentActivity()

			// Upload screenshot
			screenshot := &models.Screenshot{
				ImageData:   base64.StdEncoding.EncodeToString(data),
				Width:       width,
				Height:      height,
				WindowTitle: activity.WindowTitle,
				AppName:     activity.AppName,
				Timestamp:   time.Now().Format(time.RFC3339),
			}

			if _, err := s.client.UploadScreenshot(screenshot); err != nil {
				s.logger.Error("Failed to upload screenshot", zap.Error(err))
			} else {
				s.logger.Debug("Screenshot uploaded successfully")
			}

		case <-s.ctx.Done():
			return
		}
	}
}

// getOSVersion returns the OS version (simplified)
func getOSVersion() string {
	// In production, you'd use platform-specific code to get the actual version
	// For now, return a placeholder
	return runtime.GOARCH
}
