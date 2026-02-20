package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"flight-notifier/internal/config"
	"flight-notifier/internal/scraper"
	"flight-notifier/internal/telegram"
	"flight-notifier/internal/tracker"
)

func main() {
	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	telegramChatID := os.Getenv("TELEGRAM_CHAT_ID")

	if telegramToken == "" || telegramChatID == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID must be set")
	}

	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("Load config: %v", err)
	}

	bot := telegram.NewBot(telegramToken, telegramChatID)

	cachePath := "prices.json"
	cache := tracker.LoadCache(cachePath)

	var results []tracker.RouteResult

	for _, route := range cfg.Routes {
		for _, days := range cfg.SearchDaysAhead {
			date := time.Now().AddDate(0, 0, days).Format("2006-01-02")

			log.Printf("Searching %s → %s on %s ...", route.From, route.To, date)

			offers, err := scraper.SearchFlights(
				route.From, route.To, date, cfg.Currency, cfg.Adults,
			)
			if err != nil {
				log.Printf("  Error: %v", err)
				continue
			}

			log.Printf("  Found %d offers", len(offers))

			prev := tracker.GetPreviousPrice(cache, route.From, route.To, days)

			results = append(results, tracker.RouteResult{
				Route:  route,
				Days:   days,
				Date:   date,
				Offers: offers,
				Prev:   prev,
			})
		}
	}

	if len(results) == 0 {
		log.Println("No results found for any route")
		return
	}

	message, err := tracker.FormatMessage(results, cache, cachePath)
	if err != nil {
		log.Printf("Warning: cache save error: %v", err)
	}

	if err := bot.SendMessage(message); err != nil {
		log.Fatalf("Send telegram: %v", err)
	}

	fmt.Println("Notification sent successfully!")
}
