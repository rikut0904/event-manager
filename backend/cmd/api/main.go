package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"backend/internal/infrastructure/auth"
	"backend/internal/infrastructure/database"
	"backend/internal/infrastructure/session"
	"backend/internal/infrastructure/web"
	"backend/internal/interface/handler"
	"backend/internal/interface/repository"
	"backend/internal/usecase"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	appOrigin, err := requiredEnv("APP_ORIGIN")
	if err != nil {
		log.Fatal(err)
	}
	appSessionSecret, err := requiredEnv("APP_SESSION_SECRET")
	if err != nil {
		log.Fatal(err)
	}
	secureCookie, _ := strconv.ParseBool(os.Getenv("APP_SESSION_SECURE"))
	appSession, err := session.New(appSessionSecret, secureCookie)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Infrastructure
	db := database.NewDB()
	identity, err := auth.New()
	if err != nil {
		log.Fatal(err)
	}
	// Repositories
	userRepo := repository.NewUserRepository(db)
	eventRepo := repository.NewEventRepository(db)

	// Usecases
	healthUsecase := usecase.NewHealthUsecase()
	authUsecase := usecase.NewAuthUsecase(userRepo)
	eventUsecase := usecase.NewEventUsecase(eventRepo)

	// Handlers
	healthHandler := handler.NewHealthHandler(healthUsecase)
	authHandler := handler.NewAuthHandler(authUsecase, identity, appOrigin, appSession)
	eventHandler := handler.NewEventHandler(eventUsecase)

	// Background Tasks: 終了時刻を過ぎたイベントを自動で finished に更新
	if db != nil {
		go func() {
			ticker := time.NewTicker(1 * time.Minute)
			defer ticker.Stop()

			for range ticker.C {
				if err := eventUsecase.UpdateExpiredEvents(ctx); err != nil {
					log.Printf("error updating expired events: %v", err)
				}
			}
		}()
	} else {
		log.Println("Skipping expired event background task because database is unavailable")
	}

	// Router
	e := web.NewRouter(healthHandler, authHandler, eventHandler, appOrigin, appSession)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func requiredEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}
