package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Veer0729/olx_golang/internal/config"
	"github.com/Veer0729/olx_golang/internal/db"
	"github.com/Veer0729/olx_golang/internal/handlers"
	"github.com/Veer0729/olx_golang/internal/middleware"
)

func main(){

	cfg:= config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}

	// structured logging
	loghandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level: slog.LevelInfo,
	})
	logger := slog.New(loghandler)
	slog.SetDefault(logger)

	fmt.Println("Database Connected...")
	fmt.Println("server is starting...")
	// 1. Create router (mux)
	mux:= http.NewServeMux() // Our private router

	lh := handlers.NewListingHandler(db, logger)

	// 2. Register routes (HandleFunc)
	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)
	mux.HandleFunc("POST /listings", lh.Create)

	handler := middleware.RequestId(mux) // Before wrapping: request goes straight to mux → your handler. 
	  
	// 3. Configure server (http.Server{...})
	srv:= http.Server{
		Addr: ":" + cfg.Port, // "Which port do I listen on?"
		Handler: handler, // "Who do I hand requests to?"
		ReadTimeout: time.Second * 10, // "How long do I wait for the client to finish sending their request (headers + body)?"
		WriteTimeout: time.Second * 30, // "How long do I give my handler to finish writing the response?" 
		IdleTimeout: time.Second * 60, // "How long do I keep an idle keep-alive connection open before closing it?"
	}

	// 4. Start it and die if it can't (ListenAndServe)
	if err:= srv.ListenAndServe(); err != nil{ // ListenAndServe: Starts the server — it begins listening on :8090 and blocks (never returns) while the server is running
		log.Fatalf("server failed: %v", err)
	}
}