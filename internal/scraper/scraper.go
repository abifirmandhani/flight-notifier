package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

type FlightOffer struct {
	Airline   string
	Price     float64
	Currency  string
	Duration  string
	Stops     int
	Departure string
}

// tiketFlight represents raw scraped data from tiket.com
type tiketFlight struct {
	Departure string `json:"departure"`
	Arrival   string `json:"arrival"`
	Origin    string `json:"origin"`
	Dest      string `json:"dest"`
	Duration  string `json:"duration"`
	Direct    string `json:"direct"`
	Price     string `json:"price"`
	Airline   string `json:"airline"`
}

func SearchFlights(origin, dest, date, currency string, adults int) ([]FlightOffer, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	url := fmt.Sprintf(
		"https://www.tiket.com/pesawat/search?d=%s&a=%s&date=%s&adult=%d&child=0&infant=0&class=economy",
		origin, dest, date, adults,
	)

	log.Printf("  Scraping: %s", url)

	var jsResult string

	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.Sleep(15*time.Second),
		chromedp.Evaluate(`
			(function() {
				const body = document.body.innerText || '';
				return body;
			})()
		`, &jsResult),
	)
	if err != nil {
		return nil, fmt.Errorf("scrape error: %w", err)
	}

	offers := parseTiketPage(jsResult, currency)
	log.Printf("  Found %d offers", len(offers))

	return offers, nil
}

var priceRe = regexp.MustCompile(`IDR\s*([\d.,]+)`)
var durationRe = regexp.MustCompile(`(\d+)j\s*(\d+)m`)
var timeRe = regexp.MustCompile(`^(\d{2}:\d{2})$`)

// parseTiketPage parses the full page text from tiket.com
// Format per flight block:
//
//	11:10        <- departure
//	BPN          <- origin
//	1j 30m       <- duration
//	Direct       <- stops
//	11:40        <- arrival
//	SUB          <- dest
//	IDR 1,153,780  <- price
//	After cashback
//	IDR 1,129,131/pax  <- cashback price
//	Super Air Jet      <- airline
//	Reschedule & refund allowed
func parseTiketPage(body, currency string) []FlightOffer {
	// Filter out empty lines first
	rawLines := strings.Split(body, "\n")
	var lines []string
	for _, l := range rawLines {
		trimmed := strings.TrimSpace(l)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}

	var offers []FlightOffer
	seen := make(map[string]bool)

	// Tiket.com format (after removing empty lines):
	// [0] 11:10          <- departure time
	// [1] BPN            <- origin airport
	// [2] 1j 30m         <- duration
	// [3] Direct         <- stops
	// [4] 11:40          <- arrival time
	// [5] SUB            <- dest airport
	// [6] IDR 1,153,780  <- base price (sometimes missing)
	// [7] After cashback
	// [8] IDR 1,121,634/pax <- per-pax price
	// [9] Super Air Jet  <- airline
	// [10] Reschedule & refund allowed

	for i := 0; i < len(lines)-5; i++ {
		// Look for departure time (HH:MM)
		if !timeRe.MatchString(lines[i]) {
			continue
		}

		depTime := lines[i]
		origin := lines[i+1]

		// Validate: origin should be 3-letter airport code
		if len(origin) != 3 || origin != strings.ToUpper(origin) {
			continue
		}

		durationStr := lines[i+2]
		directStr := lines[i+3]

		// Validate duration format (Xj Xm)
		if !durationRe.MatchString(durationStr) {
			continue
		}

		// Parse duration
		duration := durationStr
		if m := durationRe.FindStringSubmatch(durationStr); len(m) > 2 {
			duration = m[1] + "h" + m[2] + "m"
		}

		// Parse stops
		stops := 0
		if strings.Contains(strings.ToLower(directStr), "transit") {
			re := regexp.MustCompile(`(\d+)`)
			if m := re.FindStringSubmatch(directStr); len(m) > 1 {
				stops, _ = strconv.Atoi(m[1])
			} else {
				stops = 1
			}
		}

		// Scan forward to find price and airline
		var price float64
		airline := "Unknown"

		for j := i + 5; j < len(lines) && j <= i+14; j++ {
			l := lines[j]

			// Get per-pax price (preferred) or base price
			if strings.Contains(l, "/pax") {
				if m := priceRe.FindStringSubmatch(l); len(m) > 1 {
					clean := strings.ReplaceAll(m[1], ",", "")
					clean = strings.ReplaceAll(clean, ".", "")
					if p, err := strconv.ParseFloat(clean, 64); err == nil && p > 0 {
						price = p
					}
				}
			} else if price == 0 && strings.HasPrefix(l, "IDR") && !strings.Contains(l, "/pax") {
				if m := priceRe.FindStringSubmatch(l); len(m) > 1 {
					clean := strings.ReplaceAll(m[1], ",", "")
					clean = strings.ReplaceAll(clean, ".", "")
					if p, err := strconv.ParseFloat(clean, 64); err == nil && p > 0 {
						price = p
					}
				}
			}

			// Find airline name: line after /pax price or after "After cashback"
			if strings.Contains(l, "Reschedule") || strings.Contains(l, "refund") {
				// The line before this should be the airline
				if j > 0 {
					prev := lines[j-1]
					if !strings.HasPrefix(prev, "IDR") && !strings.Contains(prev, "cashback") &&
						!timeRe.MatchString(prev) && len(prev) > 2 && len(prev) < 50 {
						airline = prev
					}
				}
				break
			}
		}

		if price <= 0 {
			continue
		}

		key := fmt.Sprintf("%s-%s", depTime, airline)
		if seen[key] {
			continue
		}
		seen[key] = true

		offers = append(offers, FlightOffer{
			Airline:   airline,
			Price:     price,
			Currency:  currency,
			Duration:  duration,
			Stops:     stops,
			Departure: depTime,
		})

		if len(offers) >= 5 {
			break
		}
	}

	return offers
}

// formatJSON is a helper for debugging
func formatJSON(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
