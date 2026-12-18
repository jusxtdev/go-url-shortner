package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jusxtdev/go-url-shortner/config"
	"github.com/jusxtdev/go-url-shortner/internal/controller"
)

func main() {
	// load environment variables
	env := config.LoadEnv()

	db := config.ConnectDB(env.DATABASE_URL)
	defer db.Close()

	c := controller.NewURLController(db, &env)

	mux := http.NewServeMux()

	RegisterRoutes(mux, c)

	srvr := CreateAndRunServer(mux)

	err := Shutdown(srvr)
	if err != nil {
		log.Fatalf("Shutdown err %v\n", err)
	}

	fmt.Println("Shutdown")
}

// creates a server and runs it in a goroutine, returns the server instance
func CreateAndRunServer(mux *http.ServeMux) *http.Server {
	srvr := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	go func() {
		fmt.Println("Server starting on :8080")
		err := srvr.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Listen Serve %v\n", err)
		}
	}()
	return srvr
}

// waits for SIGTERM or SIGINT signal and gracefully shuts down the server
// SIGTERM - signal sent by the OS when the process is being terminated
// SIGINT - signal sent by the OS when the process is being interrupted (Ctrl+C)
func Shutdown(srvr *http.Server) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err := srvr.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("Shutdown err %v\n", err)
	}
	return nil
}

func RegisterRoutes(mux *http.ServeMux, c *controller.URLController) {
	mux.HandleFunc("GET /", c.Health)
	mux.HandleFunc("POST /url", c.POSTLongUrl)
	mux.HandleFunc("GET /s/{shortID}", c.RedirectToLongUrl)
}
