package main

import (
	"context"
	"log"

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
	sms := notify.Termii{
		APIKey:   cfg.TermiiAPIKey,
		SenderID: cfg.SMSSenderID,
		BaseURL:  cfg.TermiiURL,
	}

	go jobs.Start(context.Background(), db, mailer)
	go prescriptions.StartReminders(context.Background(), db, sms)

	router := gin.Default()

	router.Use(mw.CORS(cfg.FrontendURLs))

	setupRoutes(router, db, cfg)

	log.Println("Virelia API running on port " + cfg.Port)

	err = router.Run(":" + cfg.Port)
	if err != nil {
		log.Fatal("Server failed: ", err)
	}
}