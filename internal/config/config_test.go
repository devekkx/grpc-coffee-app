package config

import (
	"os"
	"testing"
)

func TestLoad_DefaultPort(t *testing.T) {
	os.Unsetenv("GRPC_PORT")
	cfg := Load()
	if cfg.Port != "50051" {
		t.Errorf("expected default port 50051, got %s", cfg.Port)
	}
}

func TestLoad_CustomPort(t *testing.T) {
	os.Setenv("GRPC_PORT", "9090")
	defer os.Unsetenv("GRPC_PORT")
	cfg := Load()
	if cfg.Port != "9090" {
		t.Errorf("expected port 9090, got %s", cfg.Port)
	}
}
