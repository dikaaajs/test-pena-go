package server

import (
	"order-service/internal/config"
	"testing"
)

func TestNewServer(t *testing.T) {
	cfg := &config.Config{
		Port:              "8080",
		DatabaseURL:       "test:test@/test",
		RabbitMQURL:       "amqp://guest:guest@localhost:5672/",
		RedisURL:          "localhost:6379",
		ProductServiceURL: "http://localhost:3000",
	}

	server := New(cfg)

	if server == nil {
		t.Error("Expected server to be created, got nil")
	}

	if server.cfg != cfg {
		t.Error("Expected config to be set correctly")
	}
}

func TestServer_Run_InvalidConfig(t *testing.T) {
	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: "invalid-db-url",
	}

	server := New(cfg)

	// This should panic due to invalid database URL
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected server.Run() to panic with invalid DB URL")
		}
	}()

	server.Run()
}
