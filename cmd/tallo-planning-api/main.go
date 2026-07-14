package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"

	"github.com/mbnaysinger/tallo-planning-api/internal/adapters/grpcclient"
	"github.com/mbnaysinger/tallo-planning-api/internal/adapters/handlers"
	"github.com/mbnaysinger/tallo-planning-api/internal/adapters/middlewares"
	"github.com/mbnaysinger/tallo-planning-api/internal/adapters/repositories"
	"github.com/mbnaysinger/tallo-planning-api/internal/config"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/services"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)
	slog.Info("Iniciando serviço tallo-planning-api")

	godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	nayzAuthGrpcUrl := os.Getenv("NAYZ_AUTH_GRPC_URL")

	if dsn == "" {
		slog.Error("Variável DATABASE_URL ausente")
		os.Exit(1)
	}
	if jwtSecret == "" {
		jwtSecret = "XV}WhD,}d#%NTo9T6;i],PJezLlH|$Z#EM-;fJ@3vKS"
	}
	if nayzAuthGrpcUrl == "" {
		nayzAuthGrpcUrl = "localhost:50051"
	}

	db := config.ConnectDB(dsn)
	defer db.Close()
	runMigrations(db)

	authClient, err := grpcclient.NewNayzAuthClient(nayzAuthGrpcUrl)
	if err != nil {
		slog.Error("Falha ao iniciar gRPC Client", "erro", err)
	} else {
		defer authClient.Close()
	}

	// Repositories
	projectRepo := repositories.NewPostgresProjectRepository(db)
	activityRepo := repositories.NewPostgresActivityRepository(db)

	// Services
	activityService := services.NewActivityService(activityRepo, projectRepo)

	// Handlers
	projectHandler := handlers.NewProjectHandler(projectRepo)
	activityHandler := handlers.NewActivityHandler(activityService)

	authMiddleware := middlewares.NewAuthMiddleware(jwtSecret)
	mux := handlers.SetupRoutes(projectHandler, activityHandler, authMiddleware)

	loggedRouter := middlewares.LoggerMiddleware(mux)
	corsRouter := middlewares.CorsMiddleware(loggedRouter)

	slog.Info("Servidor escutando chamadas", slog.Int("port", 8081))
	if err := http.ListenAndServe(":8081", corsRouter); err != nil {
		slog.Error("Falha crítica no servidor Web", "erro", err.Error())
		os.Exit(1)
	}
}

func runMigrations(db *sqlx.DB) {
	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		slog.Error("Não instanciou driver migração", "erro", err.Error())
		os.Exit(1)
	}
	m, err := migrate.NewWithDatabaseInstance("file://db/migrations", "postgres", driver)
	if err != nil {
		slog.Error("Não inicializou migração", "erro", err.Error())
		os.Exit(1)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		slog.Error("Erro crítico nas migrações", "erro", err.Error())
		os.Exit(1)
	}
	slog.Info("Migrações de banco de dados atualizadas com sucesso!")
}
