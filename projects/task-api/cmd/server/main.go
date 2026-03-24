package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/xiaojz1998/go_learning/projects/task-api/internal/config"
	"github.com/xiaojz1998/go_learning/projects/task-api/internal/logger"
	"github.com/xiaojz1998/go_learning/projects/task-api/internal/repository/filetask"
	"github.com/xiaojz1998/go_learning/projects/task-api/internal/service"
	httptransport "github.com/xiaojz1998/go_learning/projects/task-api/internal/transport/http"
)

func main() {
	cfg := config.Load()
	log := logger.New()

	repo, err := filetask.New(cfg.DataFile)
	if err != nil {
		log.Fatal(err)
	}

	taskService := service.NewTaskService(repo)
	handler := httptransport.NewHandler(taskService)
	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: httptransport.NewRouter(log, handler),
	}

	go func() {
		log.Printf("%s listening on %s", cfg.AppName, cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
