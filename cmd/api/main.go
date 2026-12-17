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

func main(){
	// load environment variables
	env := config.LoadEnv()

	db := config.ConnectDB(env.DATABASE_URL)
	defer db.Close()

	c := controller.NewURLController(db, &env)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", c.Health)
	mux.HandleFunc("POST /url", c.POSTLongUrl)
	mux.HandleFunc("GET /{shortID}", c.RedirectToLongUrl)

	srvr := &http.Server{
		Addr: ":8080",
		Handler: mux,
	}
	go func(){
		fmt.Println("Server starting on :8080")
		err := srvr.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Listen Serve %v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 30 * time.Second)
	defer cancel()

	err := srvr.Shutdown(ctx)
	if err != nil {
		log.Fatalf("Shutdown err %v\n", err)
	}
	fmt.Println("Shutdown")

}
