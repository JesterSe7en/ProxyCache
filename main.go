package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JesterSe7en/ProxyCache/cmd"
	c "github.com/JesterSe7en/ProxyCache/internal/cache"
	"github.com/JesterSe7en/ProxyCache/internal/logger"
	"github.com/JesterSe7en/ProxyCache/internal/proxy"
	"github.com/JesterSe7en/ProxyCache/internal/ratelimit"
)

func isValidPort(port int) bool {
	return port > 0 && port <= 65535
}

func main() {
	cmd.Execute() // TODO: This should be the only line here
	// Parse command-line arguments
	port := flag.Int("port", -1, "Required. The port on which the server will listen for incoming requests")
	redirectURL := flag.String("redirectURL", "", "Required. The URL of the external service to be proxied")
	flag.Parse()

	// TODO: santatize redirectURL

	if *port == -1 || *redirectURL == "" || !isValidPort(*port) {
		flag.Usage()
		os.Exit(1)
	}

	// Initialize logger
	err := logger.InitLogger()
	if err != nil {
		logger.LogError("cannot initialize logger", err)
		os.Exit(1)
	}
	defer logger.CloseLogger()

	// Load Redis configuration
	redisConfig, err := c.LoadConfig()
	if err != nil {
		logger.LogError("cannot load Redis config", err)
		os.Exit(1)
	}

	if redisConfig == nil {
		logger.LogError("redis config is nil", nil)
		os.Exit(1)
	}

	// Connect to Redis
	redisCache := &c.RedisCache{}
	redisClient, err := c.ConnectToRedis(redisConfig)
	if err != nil || redisClient == nil {
		logger.LogError("cannot connect to Redis", err)
		os.Exit(1)
	}

	// TODO: There's probably a better way to do this
	redisCache.RedisClient = redisClient

	// Start HTTP server
	server := &http.Server{
		Addr: fmt.Sprintf(":%d", *port),
	}

	tb := ratelimit.NewTokenBucket(100, 10, 1*time.Second)
	go tb.RefillTokens()
	defer tb.Stop()

	go func() {
		err := proxy.StartServer(server, redisCache, *redirectURL, tb)
		if !errors.Is(err, http.ErrServerClosed) {
			logger.LogError("cannot start web server", err)
			return
		}
	}()

	// Handle system signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	// Shutdown the server gracefully
	shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownRelease()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.LogError("could not shutdown server gracefully: %v", err)
		os.Exit(1)
	}
	logger.LogInfo("server gracefully shutdown.")
}
