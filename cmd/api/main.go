package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jusxtdev/go-url-shortner/config"
	"github.com/jusxtdev/go-url-shortner/internal/handler"
	"github.com/jusxtdev/go-url-shortner/internal/repository"
	"github.com/jusxtdev/go-url-shortner/internal/service"
	"github.com/jusxtdev/go-url-shortner/middleware"
)

func main() {
	// load environment variables
	env := config.LoadEnv()
	logger := config.NewLogger(env.LOG_LEVEL)

	logger.Info("starting application", "mode", env.MODE, "log_level", env.LOG_LEVEL)

	db, err := config.ConnectDB(env.DATABASE_URL, logger)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	urlRepo := repository.NewUrlRepository(db)
	shortURLBase := env.ShortURLBase()
	slog.Info("short url base", "base_url", shortURLBase)
	urlService := service.NewUrlService(urlRepo, shortURLBase, logger)
	h := handler.NewURLHandler(urlService, logger)

	mux := http.NewServeMux()

	RegisterRoutes(mux, h)

	// attach options pre-flight middelware to mux
	router := middleware.OptionsMiddleware(mux, env.ALLOWED_ORIGINS)

	srvr := CreateAndRunServer(router, env.PORT, logger)

	if err := Shutdown(srvr, logger); err != nil {
		logger.Error("shutdown failed", "error", err)
		os.Exit(1)
	}

	logger.Info("application stopped")
}

// creates a server and runs it in a goroutine, returns the server instance
func CreateAndRunServer(router http.Handler, port string, logger *slog.Logger) *http.Server {
	var addr string
	if port == "" {
		addr = ":8080"
	} else {
		addr = ":" + port
	}
	srvr := &http.Server{
		Addr:    addr,
		Handler: router,
	}
	go func() {
		logger.Info("server starting", "address", addr)
		err := srvr.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			logger.Error("server listen failed", "address", addr, "error", err)
			os.Exit(1)
		}
	}()
	return srvr
}

// waits for SIGTERM or SIGINT signal and gracefully shuts down the server
// SIGTERM - signal sent by the OS when the process is being terminated
// SIGINT - signal sent by the OS when the process is being interrupted (Ctrl+C)
func Shutdown(srvr *http.Server, logger *slog.Logger) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	sig := <-quit
	logger.Info("shutdown signal received", "signal", sig.String())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := srvr.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}
	return nil
}

func RegisterRoutes(mux *http.ServeMux, h *handler.URLHandler) {
	mux.HandleFunc("GET /", h.Health)
	mux.HandleFunc("POST /url", h.POSTLongUrl)
	mux.HandleFunc("GET /s/{shortID}", h.RedirectToLongUrl)
}
