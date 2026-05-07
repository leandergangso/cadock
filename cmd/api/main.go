package main

import (
	"app/internal/account"
	"app/internal/billing"
	"app/internal/config"
	"app/internal/invoice"
	"app/internal/mailer"
	"app/internal/repo"
	"app/internal/server"
	"app/internal/workspace"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx := context.Background()
	err := run(ctx)
	if err != nil {
		slog.Error("running application", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	config.Load()

	// signal context
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// connect database
	pxRepo, err := repo.NewPostgres(ctx, config.App.DSN)
	if err != nil {
		return err
	}
	defer pxRepo.Close()

	// initialize
	mailer := mailer.New(config.App.BrevoToken, config.App.SenderName, config.App.SenderFrom)
	account := account.New(pxRepo, mailer)
	billing := billing.New(pxRepo, mailer)
	invoice := invoice.New(pxRepo)
	workspace := workspace.New(pxRepo, billing, mailer)

	// setup api server
	apiHandler := server.RegisterRoutes(&server.Services{
		Account:   account,
		Billing:   billing,
		Invoice:   invoice,
		Workspace: workspace,
	})
	apiServer := http.Server{
		Addr:    config.App.Addr,
		Handler: apiHandler,
	}
	go func() {
		slog.Info("starting http server", slog.String("addr", config.App.Addr))
		err := apiServer.ListenAndServe()
		if err != nil {
			slog.Error("http listen and serve", slog.String("error", err.Error()))
		}
	}()

	// wait for shutdown
	<-ctx.Done()
	stop()

	// gracefull shutdown
	shutdownCtx, shutdownStop := context.WithTimeout(context.Background(), time.Second*10)
	defer shutdownStop()

	err = apiServer.Shutdown(shutdownCtx)
	if err != nil {
		slog.Error("http shutdown", slog.String("error", err.Error()))
	}

	return shutdownCtx.Err()
}
