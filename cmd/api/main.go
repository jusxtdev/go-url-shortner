package main

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jusxtdev/go-url-shortner/internal/controller"
)

func main(){
	c := controller.NewURLController()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", c.Health)

	mux.HandleFunc("POST /url", c.POSTLongUrl)

	err := http.ListenAndServe(":8080", mux)
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Println("Server Closed")
	} else if err != nil {
		fmt.Printf("error : %s\n", err)
	}

}
