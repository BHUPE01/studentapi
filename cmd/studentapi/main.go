package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BHUPE01/studentapi/internal/config"
)

func main() {
	// load config

	cfg := config.MustLoad()
	//database setup
	//setup router
	router := http.NewServeMux()

	router.HandleFunc("GET/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome to student api"))

	})

	server := http.Server{
		Addr:    cfg.Address,
		Handler: router,
	}

	slog.Info("server started ", slog.String("address", cfg.Address))

	fmt.Printf("server started at: %s", cfg.HTTPServer.Address)

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("faild to start server")
		}
	}()

	<-done

	slog.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := server.Shutdown(ctx)

	if err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("shutt down ")
	//setup server

}
