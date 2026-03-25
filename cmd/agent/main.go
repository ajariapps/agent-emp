package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/kardianos/service"

	"github.com/employee-monitoring/agent/internal/config"
	"github.com/employee-monitoring/agent/internal/service"
)

var (
	logger *zap.Logger
	svc    *ServiceWrapper
)

// ServiceWrapper wraps the monitoring service for kardianos/service
type ServiceWrapper struct {
	monitoringService *service.Service
}

// Start implements service.Service interface
func (s *ServiceWrapper) Start(service.Service) error {
	logger.Info("Starting agent service")
	go func() {
		if err := s.monitoringService.Start(); err != nil {
			logger.Error("Failed to start service", zap.Error(err))
		}
	}()
	return nil
}

// Stop implements service.Service interface
func (s *ServiceWrapper) Stop(service.Service) error {
	logger.Info("Stopping agent service")
	return s.monitoringService.Stop()
}

func main() {
	var (
		configPath  = flag.String("config", "/etc/employee-monitoring/agent.yaml", "Path to configuration file")
		install     = flag.Bool("install", false, "Install as system service")
		uninstall   = flag.Bool("uninstall", false, "Uninstall system service")
		start       = flag.Bool("start", false, "Start system service")
		stop        = flag.Bool("stop", false, "Stop system service")
		run         = flag.Bool("run", false, "Run as foreground process")
		serviceName = flag.String("name", "employee-monitoring-agent", "Service name")
		serviceDesc = flag.String("description", "Employee Monitoring Agent", "Service description")
	)
	flag.Parse()

	// Initialize logger
	initLogger()
	defer logger.Sync()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}

	// Create monitoring service
	monitoringService := service.NewService(cfg, logger)
	svc = &ServiceWrapper{monitoringService: monitoringService}

	// Handle service management commands
	if *install || *uninstall || *start || *stop {
		if err := handleServiceCommands(*serviceName, *serviceDesc, *install, *uninstall, *start, *stop); err != nil {
			logger.Fatal("Service command failed", zap.Error(err))
		}
		return
	}

	// Run as service if supported, otherwise run in foreground
	if *run {
		if err := monitoringService.Start(); err != nil {
			logger.Fatal("Failed to start service", zap.Error(err))
		}

		// Wait for interrupt signal
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		logger.Info("Shutting down...")
		if err := monitoringService.Stop(); err != nil {
			logger.Error("Failed to stop service", zap.Error(err))
		}
		return
	}

	// Run as system service
	if service.Interactive() {
		logger.Info("Running in interactive mode")
		if err := monitoringService.Start(); err != nil {
			logger.Fatal("Failed to start service", zap.Error(err))
		}

		// Wait for interrupt signal
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		logger.Info("Shutting down...")
		if err := monitoringService.Stop(); err != nil {
			logger.Error("Failed to stop service", zap.Error(err))
		}
	} else {
		logger.Info("Running as system service")
		svcConfig := &service.Config{
			Name:        *serviceName,
			DisplayName: *serviceName,
			Description: *serviceDesc,
		}

		s, err := service.New(svc, svcConfig)
		if err != nil {
			logger.Fatal("Failed to create service", zap.Error(err))
		}

		if err := s.Run(); err != nil {
			logger.Fatal("Service failed", zap.Error(err))
		}
	}
}

func initLogger() {
	config := zap.NewProductionConfig()
	config.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	var err error
	logger, err = config.Build()
	if err != nil {
		fmt.Printf("Failed to create logger: %v\n", err)
		os.Exit(1)
	}
}

func handleServiceCommands(name, desc string, install, uninstall, start, stop bool) error {
	svcConfig := &service.Config{
		Name:        name,
		DisplayName: name,
		Description: desc,
	}

	s, err := service.New(nil, svcConfig)
	if err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}

	switch {
	case install:
		if err := s.Install(); err != nil {
			return fmt.Errorf("failed to install service: %w", err)
		}
		logger.Info("Service installed successfully")

	case uninstall:
		if err := s.Uninstall(); err != nil {
			return fmt.Errorf("failed to uninstall service: %w", err)
		}
		logger.Info("Service uninstalled successfully")

	case start:
		if err := s.Start(); err != nil {
			return fmt.Errorf("failed to start service: %w", err)
		}
		logger.Info("Service started successfully")

	case stop:
		if err := s.Stop(); err != nil {
			return fmt.Errorf("failed to stop service: %w", err)
		}
		logger.Info("Service stopped successfully")
	}

	return nil
}
