package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"taller-frenos-api/application"
	"taller-frenos-api/infrastructure/postgres"
	httpiface "taller-frenos-api/interfaces/http"
	"taller-frenos-api/interfaces/http/handlers"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func buildDSN() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}
	user := getEnv("DB_USER", "taller_user")
	pass := getEnv("DB_PASS", "TallerFrenos222")
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	name := getEnv("DB_NAME", "taller_frenos_db")
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, name)
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.ConnectDB(ctx, buildDSN())
	if err != nil {
		slog.Error("no se pudo conectar a PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Inyección de dependencias (Infrastructure -> Application -> Interfaces)
	uow := postgres.NewSQLUnitOfWork(db)
	store := uow.Store()

	jwtSecret := getEnv("JWT_SECRET", "cambia-esta-clave-secreta-en-produccion-2026")
	adminUser := getEnv("ADMIN_USER", "admin")
	adminPass := getEnv("ADMIN_PASS", "AdminTaller2026")

	authUC := application.NewAuthUseCase(store.Usuarios(), jwtSecret)
	if err := authUC.EnsureAdminInicial(ctx, adminUser, adminPass); err != nil {
		slog.Error("no se pudo inicializar el usuario administrador", "error", err)
		os.Exit(1)
	}

	repuestosUC := application.NewRepuestosUseCase(store.Repuestos(), uow)
	ordenesUC := application.NewOrdenesUseCase(store.Ordenes(), uow)
	cajaUC := application.NewCajaUseCase(store.Caja())

	router := httpiface.NewRouter(httpiface.Handlers{
		Auth:      handlers.NewAuthHandler(authUC),
		Repuestos: handlers.NewRepuestosHandler(repuestosUC),
		Ordenes:   handlers.NewOrdenesHandler(ordenesUC),
		Caja:      handlers.NewCajaHandler(cajaUC),
		Export:    handlers.NewExportHandler(ordenesUC, cajaUC),
	}, authUC, store.Idempotency())

	port := getEnv("APP_PORT", "8080")
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("servidor HTTP iniciado", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("error fatal en servidor HTTP", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("señal de apagado recibida, cerrando servidor ordenadamente...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("error durante el apagado ordenado", "error", err)
	}
	slog.Info("servidor detenido correctamente")
}
