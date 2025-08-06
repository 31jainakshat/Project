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

	"github.com/31jainakshat/studentsApi/internal/config"
	"github.com/31jainakshat/studentsApi/internal/http/handler/student"
	"github.com/31jainakshat/studentsApi/internal/storage/sqlite"
)

func main() {
	fmt.Println("hello!")

	// load config

	cfg := config.MustLoad()

	// database setup

	dbInstance, err := sqlite.New(cfg)
	if err != nil{
		log.Fatal(err)
	}

	slog.Info("Storage intialized", slog.String("Env:", cfg.Env), slog.String("Version", "1.0.0"))
	

	// setup router

	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(dbInstance))
	router.HandleFunc("GET /api/students/{id}", student.RetrieveById(dbInstance))
	router.HandleFunc("GET /api/students", student.GetList(dbInstance))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteStudentById(dbInstance))
	router.HandleFunc("PUT /api/students/{id}", student.UpdateStudentById(dbInstance))

	// setup server
	server := http.Server{
		Addr:    cfg.Addr, 
		Handler: router,
	}
	slog.Info("Server started at", slog.String("address:",cfg.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)	// whenever these calls are trigeered the the done channel will get notified
	go func() {
		err := server.ListenAndServe()

		if err != nil {
			log.Fatal("Failed to start server!")
		}
	}()
	<-done

	slog.Info("Stopping the server")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil{
		slog.Error("Failed to shutdown the server", slog.String("error: ", err.Error()))
	}
	slog.Info("Server successfully stopped!")
}
