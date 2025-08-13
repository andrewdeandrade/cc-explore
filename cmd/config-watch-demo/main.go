package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: config-watch-demo <config-file>")
		fmt.Println("Example: config-watch-demo configs/config.yaml")
		os.Exit(1)
	}

	configPath := os.Args[1]

	fmt.Printf("🔍 Starting configuration watch demo for: %s\n", configPath)
	fmt.Println("This demo shows hot-reloadable configuration with kratos config")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	// Create kratos config with file watching enabled
	kratosConfig := config.New(
		config.WithSource(
			file.NewSource(configPath),
		),
	)
	defer func() {
		if err := kratosConfig.Close(); err != nil {
			fmt.Fprintf(os.Stderr, `{"level":"warn","msg":"Failed to close config","error":"%v"}%s`, err, "\n")
		}
	}()

	// Set up a watcher to monitor configuration changes
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load initial configuration
	if err := kratosConfig.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load initial config: %v\n", err)
		return
	}

	// Watch for configuration changes
	go func() {
		if err := kratosConfig.Watch("server.http.addr", func(key string, value config.Value) {
			fmt.Printf("⚡ Configuration change detected!\n")
			fmt.Printf("   Key: %s\n", key)

			// Re-scan the entire configuration
			var bc conf.Bootstrap
			if err := kratosConfig.Scan(&bc); err != nil {
				fmt.Printf("   ❌ Failed to scan updated config: %v\n", err)
				return
			}

			fmt.Printf("   ✅ Updated HTTP address: %s\n", bc.Server.Http.Addr)
			fmt.Printf("   ✅ Updated gRPC address: %s\n", bc.Server.Grpc.Addr)
			fmt.Printf("   ✅ Configuration hot-reloaded successfully!\n")
			fmt.Println()
		}); err != nil {
			fmt.Printf("Failed to watch configuration: %v\n", err)
		}
	}()

	// Periodically display current configuration
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Main loop
	for {
		select {
		case <-ctx.Done():
			return
		case <-sigChan:
			fmt.Println("\n🛑 Shutting down configuration watch demo...")
			cancel()
			return
		case <-ticker.C:
			// Display current configuration every 10 seconds
			var bc conf.Bootstrap
			if err := kratosConfig.Scan(&bc); err != nil {
				fmt.Printf("❌ Failed to scan current config: %v\n", err)
				continue
			}

			fmt.Printf("📊 Current Configuration (hot-reloadable via kratos config):\n")
			fmt.Printf("   HTTP Address: %s\n", bc.Server.Http.Addr)
			fmt.Printf("   gRPC Address: %s\n", bc.Server.Grpc.Addr)
			if bc.Data != nil && bc.Data.Database != nil {
				fmt.Printf("   Database: %s\n", bc.Data.Database.Driver)
			}
			if bc.E2E != nil && bc.E2E.Service != nil {
				fmt.Printf("   E2E HTTP: %s\n", bc.E2E.Service.HttpUrl)
			}
			fmt.Println("   (Modify the config file to see hot-reload in action)")
			fmt.Println()
		}
	}
}
