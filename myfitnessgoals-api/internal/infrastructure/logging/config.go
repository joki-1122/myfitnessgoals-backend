package logging

import "fmt"

// Config holds configuration for creating a UnifiedLogger instance
type Config struct {
	// ServiceName is the base name of the service (e.g., "api-service", "payment-service")
	// REQUIRED - validation error returned if empty
	ServiceName string

	// Environment is the deployment environment ("local", "development", "production")
	// REQUIRED - validation error returned if empty
	// Used to construct full service name: "{ServiceName}-{Environment}"
	Environment string

	// LogLevel is the minimum log level ("Debug", "Info", "Warn", "Error")
	// OPTIONAL - defaults to "Info" if empty or invalid
	LogLevel string
}

// Validate checks if Config is valid
func (c *Config) Validate() error {
	if c.ServiceName == "" {
		return fmt.Errorf("ServiceName is required")
	}
	if c.Environment == "" {
		return fmt.Errorf("environment is required")
	}
	return nil
}
