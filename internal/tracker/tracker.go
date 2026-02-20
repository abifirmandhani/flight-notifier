package tracker

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"flight-notifier/internal/config"
	"flight-notifier/internal/scraper"
)

// RouteKey uniquely identifies a route + departure window.
type RouteKey struct {
	From     string `json:"from"`
	To       string `json:"to"`
	DaysAhead int   `json:"days_ahead"`
}

// PriceRecord stores the last known cheapest price for a route.
type PriceRecord struct {
	Price    float64 `json:"price"`
	Airline  string  `json:"airline"`
	Currency string  `json:"currency"`
}

type PriceCache map[string]PriceRecord

func keyString(k RouteKey) string {
	return fmt.Sprintf("%s-%s-%d", k.From, k.To, k.DaysAhead)
}

func LoadCache(path string) PriceCache {
	data, err := os.ReadFile(path)
	if err != nil {
		return make(PriceCache)
	}
	var cache PriceCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return make(PriceCache)
	}
	return cache
}

func SaveCache(path string, cache PriceCache) error {
	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal cache: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

type RouteResult struct {
	Route   config.Route
	Days    int
	Date    string
	Offers  []scraper.FlightOffer
	Prev    *PriceRecord
}

func FormatMessage(results []RouteResult, cache PriceCache, cachePath string) (string, error) {
	now := time.Now().In(time.FixedZone("WIB", 7*3600))
	var sb strings.Builder

	sb.WriteString("✈️ *Flight Price Update*\n")
	sb.WriteString(fmt.Sprintf("📅 %s WIB\n\n", now.Format("2006-01-02 15:04")))

	for _, r := range results {
		sb.WriteString(fmt.Sprintf("🔹 *%s* (%d hari lagi — %s)\n", r.Route.Label, r.Days, r.Date))

		if len(r.Offers) == 0 {
			sb.WriteString("   _Tidak ada penerbangan ditemukan_\n\n")
			continue
		}

		key := keyString(RouteKey{From: r.Route.From, To: r.Route.To, DaysAhead: r.Days})

		for i, offer := range r.Offers {
			priceStr := formatPrice(offer.Price, offer.Currency)
			stopsStr := "Direct"
			if offer.Stops > 0 {
				stopsStr = fmt.Sprintf("%d transit", offer.Stops)
			}

			line := fmt.Sprintf("   %s — %s (%s, %s)", priceStr, offer.Airline, offer.Duration, stopsStr)

			// Show price change indicator for the cheapest offer
			if i == 0 && r.Prev != nil {
				diff := offer.Price - r.Prev.Price
				if diff < -1 {
					line += fmt.Sprintf(" ↓ %s", formatPrice(math.Abs(diff), offer.Currency))
				} else if diff > 1 {
					line += fmt.Sprintf(" ↑ %s", formatPrice(diff, offer.Currency))
				} else {
					line += " → sama"
				}
			}
			sb.WriteString(line + "\n")
		}

		// Update cache with cheapest offer
		if len(r.Offers) > 0 {
			cheapest := r.Offers[0]
			cache[key] = PriceRecord{
				Price:    cheapest.Price,
				Airline:  cheapest.Airline,
				Currency: cheapest.Currency,
			}
		}

		sb.WriteString("\n")
	}

	if err := SaveCache(cachePath, cache); err != nil {
		return sb.String(), fmt.Errorf("save cache: %w", err)
	}

	return sb.String(), nil
}

func GetPreviousPrice(cache PriceCache, from, to string, days int) *PriceRecord {
	key := keyString(RouteKey{From: from, To: to, DaysAhead: days})
	if rec, ok := cache[key]; ok {
		return &rec
	}
	return nil
}

func formatPrice(amount float64, currency string) string {
	if currency == "IDR" {
		return fmt.Sprintf("Rp %s", formatNumber(int64(amount)))
	}
	return fmt.Sprintf("%s %.2f", currency, amount)
}

func formatNumber(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}

	var result strings.Builder
	remainder := len(s) % 3
	if remainder > 0 {
		result.WriteString(s[:remainder])
		if len(s) > remainder {
			result.WriteString(".")
		}
	}
	for i := remainder; i < len(s); i += 3 {
		if i > remainder {
			result.WriteString(".")
		}
		result.WriteString(s[i : i+3])
	}
	return result.String()
}
