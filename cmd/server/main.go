package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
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
	"plata_go_engineer_test_assignment/internal/logger"
	"plata_go_engineer_test_assignment/internal/postgres"
	"plata_go_engineer_test_assignment/internal/router"
	"plata_go_engineer_test_assignment/internal/usecase"
)

func main() {
	logger.Init()
	slog.Info("Запуск приложения")
	if err := run(); err != nil {
		slog.Error("Аварийное завершение приложения", "error", err)
		os.Exit(1)
	}
	slog.Info("Приложение завершило работу")
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load(ctx)
	if err != nil {
		return err
	}
	slog.Info("Конфигурация загружена")
	client, err := exchangerates.NewExchangeRatesClientFromEnv()
	if err != nil {
		return err
	}
	db, err := postgres.Connect(ctx, cfg.Postgres)
	if err != nil {
		return err
	}
	slog.Info("Подключение к PostgreSQL установлено")
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("Ошибка закрытия подключения к PostgreSQL", "error", err)
		} else {
			slog.Info("Подключение к PostgreSQL закрыто")
		}
	}()
	svc := service.NewService(repository.NewPostgresRepository(db), client)
	h := handlers.NewHandlers(usecase.NewUsecase(svc))
	srv := &http.Server{Addr: cfg.App.Addr(), Handler: router.SetupRouter(h), ReadHeaderTimeout: 5 * time.Second}
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	slog.Info("HTTP-сервер слушает", "addr", listener.Addr().String())
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		svc.RunWorker(ctx)
	}()
	serverDone := make(chan error, 1)
	go func() { serverDone <- srv.Serve(listener) }()
	select {
	case err = <-serverDone:
		stop()
	case <-ctx.Done():
		slog.Info("Получен сигнал завершения, останавливаем HTTP-сервер")
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = srv.Shutdown(shutdown)
		cancel()
		if err != nil {
			_ = srv.Close()
		}
	}
	<-workerDone
	slog.Info("HTTP-сервер остановлен")
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
