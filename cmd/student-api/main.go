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

	config "github.com/leenarpawar13/students-api/internal"
	"github.com/leenarpawar13/students-api/internal/http/handlers/student"
	"github.com/leenarpawar13/students-api/internal/storage/sqllite"
)

func main() {
	cfg := config.MustLoad()

	storage, err := sqllite.New(cfg)

	if err != nil {
		log.Fatal(err)
	}
	slog.Info("storage initualize", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	router := http.NewServeMux()

	// POST /api/students
	router.HandleFunc("POST /api/students", student.New(storage))

	// GET /api/students/10
	router.HandleFunc("GET /api/students/{id...}", student.GetById(storage))

	// GET /api/students
	router.HandleFunc("GET /api/students", student.GetList(storage))

	server := http.Server{
		Addr:    cfg.HTTPServer.Addr,
		Handler: router,
	}

	slog.Info("server started", slog.String("address", cfg.HTTPServer.Addr))
	fmt.Printf("Starting server at %s\n", cfg.HTTPServer.Addr)

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	<-done
	slog.Info("shutting down the server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed shutdown", slog.String("error", err.Error()))
	}
	slog.Info("server shutdown successfully")
}
