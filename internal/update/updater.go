package update

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"go.uber.org/zap"
)

// Updater handles auto-updates for the agent
type Updater struct {
	logger      *zap.Logger
	updateURL   string
	currentVersion string
	updateChan  chan UpdateInfo
	stopChan    chan struct{}
}

// UpdateInfo contains information about an available update
type UpdateInfo struct {
	Version     string
	DownloadURL string
	ReleaseDate time.Time
	Notes       string
}

// NewUpdater creates a new updater
func NewUpdater(logger *zap.Logger, updateURL, currentVersion string) *Updater {
	return &Updater{
		logger:        logger,
		updateURL:     updateURL,
		currentVersion: currentVersion,
		updateChan:    make(chan UpdateInfo, 1),
		stopChan:      make(chan struct{}),
	}
}

// Start starts the update checker
func (u *Updater) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := u.checkForUpdates(); err != nil {
				u.logger.Error("Failed to check for updates", zap.Error(err))
			}

		case <-u.stopChan:
			return
		}
	}
}

// Stop stops the updater
func (u *Updater) Stop() {
	close(u.stopChan)
}

// checkForUpdates checks if there's a new version available
func (u *Updater) checkForUpdates() error {
	// In a real implementation, you'd query an update API
	// For now, this is a placeholder

	u.logger.Info("Checking for updates...",
		zap.String("current_version", u.currentVersion))

	// Placeholder: In production, make HTTP request to update API
	// Example: GET https://api.example.com/updates/latest?version=x.x.x

	return nil
}

// downloadUpdate downloads the update
func (u *Updater) downloadUpdate(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with status: %s", resp.Status)
	}

	return io.ReadAll(resp.Body)
}

// installUpdate installs the update
func (u *Updater) installUpdate(data []byte) error {
	// Create temporary directory for update
	tempDir, err := os.MkdirTemp("", "agent-update-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)

	// Extract zip file
	if err := u.extractZip(data, tempDir); err != nil {
		return err
	}

	// Get executable path
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	// Get directory of current executable
	exeDir := filepath.Dir(exePath)

	// In production, you would:
	// 1. Stop the agent service
	// 2. Replace the executable with the new one
	// 3. Restart the agent service

	// For now, this is a placeholder
	u.logger.Info("Update would be installed here",
		zap.String("path", exePath),
		zap.String("temp_dir", tempDir))

	return nil
}

// extractZip extracts a zip file to a directory
func (u *Updater) extractZip(data []byte, destDir string) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}

	for _, file := range reader.File {
		// Create file path
		filePath := filepath.Join(destDir, file.Name)

		// Create directory if needed
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(filePath, 0755); err != nil {
				return err
			}
			continue
		}

		// Create parent directories
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return err
		}

		// Open file in archive
		fileReader, err := file.Open()
		if err != nil {
			return err
		}
		defer fileReader.Close()

		// Create destination file
		destFile, err := os.Create(filePath)
		if err != nil {
			return err
		}
		defer destFile.Close()

		// Copy file contents
		if _, err := io.Copy(destFile, fileReader); err != nil {
			return err
		}

		// Set file permissions
		if err := os.Chmod(filePath, file.Mode()); err != nil {
			return err
		}
	}

	return nil
}

// GetPlatform returns the platform identifier for updates
func GetPlatform() string {
	return fmt.Sprintf("%s-%s", runtime.GOOS, runtime.GOARCH)
}
