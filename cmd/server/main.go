package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/yash91989201/corbett-booking-be/internal/app"
	"github.com/yash91989201/corbett-booking-be/internal/config"
	"github.com/yash91989201/corbett-booking-be/internal/logger"
	"github.com/yash91989201/corbett-booking-be/internal/routes"
)

const shutdownTimeout = 10 * time.Second

func main() {
	envErr := godotenv.Load()
	if envErr != nil && !errors.Is(envErr, os.ErrNotExist) {
		logger.Errors("application stopped", fmt.Errorf("load .env: %w", envErr))
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		logger.Errors("application stopped", err)
		os.Exit(1)
	}
	logger.Init(logger.Load(cfg.IsDevelopment()))
	err = run(cfg)
	if err != nil {
		logger.Errors("application stopped", err)
		os.Exit(1)
	}
}

func run(cfg *config.Config) error {
	if len(os.Args) > 1 {
		if os.Args[1] == "superadmin" {
			return superAdmin(cfg, os.Args[2:])
		}
		return fmt.Errorf("unknown command %q", os.Args[1])
	}

	application, err := app.New(cfg)
	if err != nil {
		return fmt.Errorf("initialize app: %w", err)
	}
	defer func() {
		if closeErr := application.Close(); closeErr != nil {
			slog.Error("failed to close app", "error", closeErr)
		}
	}()
	server := &http.Server{
		Addr: ":" + cfg.Port, Handler: routes.SetupRoutes(application),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	slog.Info("server starting", "port", cfg.Port, "env", cfg.AppEnv, "url", "http://localhost:"+cfg.Port)
	if err := serve(server); err != nil {
		return err
	}
	slog.Info("server stopped")
	return nil
}

// superAdmin creates the sole super admin, or rotates its credentials with
// --rotate. Without --password the password is read from standard input.
func superAdmin(cfg *config.Config, args []string) error {
	flags := flag.NewFlagSet("superadmin", flag.ContinueOnError)
	email := flags.String("email", "", "login email of the super admin")
	password := flags.String("password", "", "password; read from standard input when empty")
	rotate := flags.Bool("rotate", false, "replace the existing super admin's email and password")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *email == "" {
		return errors.New("superadmin requires --email")
	}
	if *password == "" {
		fmt.Fprint(os.Stderr, "Password: ")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read password: %w", err)
		}
		*password = strings.TrimSuffix(line, "\n")
	}
	application, err := app.New(cfg)
	if err != nil {
		return fmt.Errorf("initialize app: %w", err)
	}
	defer func() {
		if closeErr := application.Close(); closeErr != nil {
			slog.Error("failed to close app", "error", closeErr)
		}
	}()
	changed, err := application.AccountService.Bootstrap(*email, *password, *rotate)
	if err != nil {
		return err
	}
	if !changed {
		if *rotate {
			return errors.New("no super admin exists to rotate")
		}
		fmt.Fprintln(os.Stdout, "A super admin already exists. Use --rotate to recover it.")
		return nil
	}
	fmt.Fprintln(os.Stdout, "Super admin credentials saved.")
	return nil
}

func serve(server *http.Server) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ListenAndServe blocks. Keep SIGTERM responsive.
	serverError := make(chan error, 1)
	go func() {
		serverError <- server.ListenAndServe()
	}()

	select {
	case err := <-serverError:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
	}

	slog.Info("server shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		// The grace period is over. Close what remains.
		_ = server.Close()
		return fmt.Errorf("shut down HTTP server: %w", err)
	}
	return nil
}
