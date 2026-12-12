package logging

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
)

// NewOTELLokiLogger creates an OTEL logger configured for Grafana Loki
func NewOTELLokiLogger(serviceName, environment string) (logger log.Logger, cleanup func()) {
	if environment == "local" {
		return createNoOpLogger()
	}

	grafanaEndpoint := os.Getenv("GRAFANA_OTLP_ENDPOINT")
	grafanaInstanceID := os.Getenv("GRAFANA_INSTANCE_ID")
	grafanaAPIKey := os.Getenv("GRAFANA_API_KEY")

	if grafanaEndpoint == "" || grafanaInstanceID == "" || grafanaAPIKey == "" {
		return createNoOpLogger()
	}

	// Create OTLP HTTP exporter for Loki with basic auth
	exporter, err := otlploghttp.New(context.Background(),
		otlploghttp.WithEndpoint(grafanaEndpoint),
		otlploghttp.WithURLPath("/otlp/v1/logs"),
		otlploghttp.WithHeaders(map[string]string{
			"Authorization": "Basic " + basicAuth(grafanaInstanceID, grafanaAPIKey),
		}),
	)

	if err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: Failed to create OTLP exporter: %v. Remote logging disabled.\n", err)
		return createNoOpLogger()
	}

	// Create resource with service information
	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion("1.0.0"),
			semconv.DeploymentEnvironment(environment),
		),
	)

	if err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: Failed to create OTEL resource: %v. Remote logging disabled.\n", err)
		return createNoOpLogger()
	}

	// Create log processor
	processor := sdklog.NewBatchProcessor(exporter)

	// Create logger provider
	provider := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(processor),
	)

	// Set global logger provider
	otel.SetLoggerProvider(provider)

	// Create logger
	logger = provider.Logger("unified-logger")

	// Return cleanup function
	cleanup = func() {
		if err := provider.Shutdown(context.Background()); err != nil {
			// Write to stderr since logger may not be available during shutdown
			fmt.Fprintf(os.Stderr, "WARNING: Failed to shutdown OTEL logger: %v. Some logs may be lost.\n", err)
		}
	}

	return logger, cleanup
}

// basicAuth encodes username and password as HTTP Basic Auth credentials
func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

// createNoOpLogger returns a nil logger and no-op cleanup function for cases
// where OTEL is disabled (local environment or missing credentials)
func createNoOpLogger() (logger log.Logger, cleanup func()) {
	return nil, func() {}
}
