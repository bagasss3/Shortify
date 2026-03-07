package command

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bagasss3/Shortify/internal/api/http/handler"
	"github.com/bagasss3/Shortify/internal/config"
	"github.com/bagasss3/Shortify/internal/infrastructure/database"
	"github.com/bagasss3/Shortify/internal/infrastructure/server"
	userMiddleware "github.com/bagasss3/Shortify/internal/middleware"
	"github.com/bagasss3/Shortify/internal/repository"
	"github.com/bagasss3/Shortify/internal/service"
	"github.com/bagasss3/Shortify/internal/token"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:     "server",
	Aliases: []string{"s"},
	Short:   "run server",
	Long:    "Start running the server",
	Run:     runServer,
}

func init() {
	RootCmd.AddCommand(serverCmd)
}

func runServer(cmd *cobra.Command, args []string) {
	log.SetReportCaller(true)
	log.SetFormatter(&log.JSONFormatter{})

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize DB
	database.InitDB()
	defer database.CloseDB()

	redisConn := database.NewRedisConn(config.RedisHost())
	defer redisConn.Close()

	// Initialize Echo
	httpServer := server.NewHTTPServer()

	// Depedency injection
	corsMiddleware := userMiddleware.ModuleCorsMiddleware(httpServer.Engine())
	corsMiddleware.Setup()

	// Initialize token maker
	tokenMaker, err := token.NewPasetoMaker(config.PasetoSymmetricKey())
	if err != nil {
		log.WithError(err).Fatal("Failed to create token maker")
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(database.PostgresDB, redisConn)
	urlRepo := repository.NewUrlRepository(database.PostgresDB, redisConn)

	// Initialize services
	authService := service.NewAuthService(userRepo, tokenMaker)
	userService := service.NewUserService(userRepo)
	urlService := service.NewUrlService(urlRepo)

	// Initialize handlers and register routes
	v1 := httpServer.Engine().Group("/api/v1")
	handler.NewAuthHandler(authService, tokenMaker).RegisterRoutes(v1)
	handler.NewUserHandler(userService, tokenMaker).RegisterRoutes(v1)
	handler.NewUrlHandler(urlService, tokenMaker).RegisterRoutes(v1)

	// Setup signal handling
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)

	// Start server
	go func() {
		log.WithField("addr", config.Port()).Info("Starting server")

		if err := httpServer.Start(config.Port()); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Server failed unexpectedly")
		}
	}()

	// Wait for interrupt signal
	<-signalCh
	log.Info("Received shutdown signal")

	// Gracefully shutdown the server
	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 10*time.Second)
	defer shutdownCancel()

	if err := httpServer.Engine().Shutdown(shutdownCtx); err != nil {
		log.WithError(err).Error("Server shutdown failed")
	}

	log.Info("Server shutdown complete")
}
