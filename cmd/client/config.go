package main

import (
	"os"
	"time"
)

type clientConfig struct {
	ServerAddr     string
	ConnectTimeout time.Duration
	RequestTimeout time.Duration
	MaxRetries     int
}

func loadClientConfig() clientConfig {
	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}
	return clientConfig{
		ServerAddr:     addr,
		ConnectTimeout: 5 * time.Second,
		RequestTimeout: 10 * time.Second,
		MaxRetries:     3,
	}
}
