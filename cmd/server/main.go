package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"plata_go_engineer_test_assignment/internal/adapter/repository"
	"plata_go_engineer_test_assignment/internal/adapter/service"
	"plata_go_engineer_test_assignment/internal/config"
	"plata_go_engineer_test_assignment/internal/exchangerates"
	"plata_go_engineer_test_assignment/internal/handlers"
	"plata_go_engineer_test_assignment/internal/postgres"
	"plata_go_engineer_test_assignment/internal/router"
	"plata_go_engineer_test_assignment/internal/usecase"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load(ctx)
	if err != nil {
		return err
	}
	client, err := exchangerates.NewExchangeRatesClientFromEnv()
	if err != nil {
		return err
	}
	db, err := postgres.Connect(ctx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer db.Close()
	svc := service.NewService(repository.NewPostgresRepository(db), client)
	h := handlers.NewHandlers(usecase.NewUsecase(svc))
	srv := &http.Server{Addr: cfg.App.Addr(), Handler: router.SetupRouter(h), ReadHeaderTimeout: 5 * time.Second}
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		svc.RunWorker(ctx)
	}()
	serverDone := make(chan error, 1)
	go func() { serverDone <- srv.ListenAndServe() }()
	select {
	case err = <-serverDone:
		stop()
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = srv.Shutdown(shutdown)
		cancel()
		if err != nil {
			_ = srv.Close()
		}
	}
	<-workerDone
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
