package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"virelia/internal/notify"
	"virelia/internal/platform/config"
	"virelia/internal/platform/database"
	"virelia/internal/platform/jobs"
	mw "virelia/internal/platform/middleware"
	"virelia/internal/prescriptions"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	defer db.Close()

	log.Println("Connected to PostgreSQL")

	mailer := notify.Brevo{
		APIKey: cfg.BrevoAPIKey,
		From:   cfg.EmailFrom,
	}

	termii := notify.Termii{
		APIKey:   cfg.TermiiAPIKey,
		SenderID: cfg.SMSSenderID,
		BaseURL:  cfg.TermiiURL,
	}

	sms := notify.Texts{DB: db, Mail: mailer, SMS: termii}

	go jobs.Start(ctx, db, mailer)
	go prescriptions.StartReminders(ctx, db, sms)

	router := gin.New()

	router.Use(gin.Logger())
	router.Use(mw.Recover())
	router.Use(mw.CORS(cfg.FrontendURLs))

	setupRoutes(router, db, cfg)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Println("Virelia API running on port " + cfg.Port)

		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Server failed: ", err)
		}
	}()

	<-ctx.Done()

	log.Println("Shutting down, finishing open requests")

	done, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err = server.Shutdown(done)
	if err != nil {
		log.Println("Shutdown error: ", err)
	}

	log.Println("Server stopped")
}
