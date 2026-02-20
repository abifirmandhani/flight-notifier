package amadeus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const baseURL = "https://test.api.amadeus.com"

type Client struct {
	apiKey    string
	apiSecret string
	token     string
	tokenExp  time.Time
	mu        sync.Mutex
	http      *http.Client
}

func NewClient(apiKey, apiSecret string) *Client {
	return &Client{
		apiKey:    apiKey,
		apiSecret: apiSecret,
		http:      &http.Client{Timeout: 30 * time.Second},
	}
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

func (c *Client) authenticate() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token != "" && time.Now().Before(c.tokenExp) {
		return nil
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", c.apiKey)
	data.Set("client_secret", c.apiSecret)

	resp, err := c.http.Post(
		baseURL+"/v1/security/oauth2/token",
		"application/x-www-form-urlencoded",
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return fmt.Errorf("auth request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("auth failed (status %d): %s", resp.StatusCode, body)
	}

	var tok tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return fmt.Errorf("decode token: %w", err)
	}

	c.token = tok.AccessToken
	c.tokenExp = time.Now().Add(time.Duration(tok.ExpiresIn-60) * time.Second)
	return nil
}

type FlightOffer struct {
	Airline   string
	Price     float64
	Currency  string
	Duration  string
	Stops     int
	Departure string
}

type searchRequest struct {
	CurrencyCode   string           `json:"currencyCode"`
	OriginDests    []originDest     `json:"originDestinations"`
	Travelers      []traveler       `json:"travelers"`
	SearchCriteria searchCriteria   `json:"searchCriteria"`
	Sources        []string         `json:"sources"`
}

type originDest struct {
	ID                string    `json:"id"`
	OriginLocationCode string  `json:"originLocationCode"`
	DestLocationCode   string  `json:"destinationLocationCode"`
	DepartureDateRange dateRange `json:"departureDateTimeRange"`
}

type dateRange struct {
	Date string `json:"date"`
}

type traveler struct {
	ID           string       `json:"id"`
	TravelerType string       `json:"travelerType"`
}

type searchCriteria struct {
	MaxFlightOffers int `json:"maxFlightOffers"`
}

type searchResponse struct {
	Data         []flightData    `json:"data"`
	Dictionaries dictionaries    `json:"dictionaries"`
}

type flightData struct {
	Itineraries []itinerary `json:"itineraries"`
	Price       priceInfo   `json:"price"`
}

type itinerary struct {
	Duration string    `json:"duration"`
	Segments []segment `json:"segments"`
}

type segment struct {
	Departure location `json:"departure"`
	Arrival   location `json:"arrival"`
	CarrierCode string `json:"carrierCode"`
}

type location struct {
	IATACode string `json:"iataCode"`
	At       string `json:"at"`
}

type priceInfo struct {
	Total    string `json:"total"`
	Currency string `json:"currency"`
}

type dictionaries struct {
	Carriers map[string]string `json:"carriers"`
}

func (c *Client) SearchFlights(origin, dest, date, currency string, adults int) ([]FlightOffer, error) {
	if err := c.authenticate(); err != nil {
		return nil, err
	}

	travelers := make([]traveler, adults)
	for i := range travelers {
		travelers[i] = traveler{
			ID:           fmt.Sprintf("%d", i+1),
			TravelerType: "ADULT",
		}
	}

	reqBody := searchRequest{
		CurrencyCode: currency,
		OriginDests: []originDest{
			{
				ID:                 "1",
				OriginLocationCode: origin,
				DestLocationCode:   dest,
				DepartureDateRange: dateRange{Date: date},
			},
		},
		Travelers:      travelers,
		SearchCriteria: searchCriteria{MaxFlightOffers: 5},
		Sources:        []string{"GDS"},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", baseURL+"/v2/shopping/flight-offers", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("search failed (status %d): %s", resp.StatusCode, respBody)
	}

	var result searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	var offers []FlightOffer
	for _, d := range result.Data {
		var price float64
		fmt.Sscanf(d.Price.Total, "%f", &price)

		if len(d.Itineraries) == 0 {
			continue
		}

		itin := d.Itineraries[0]
		carrierCode := ""
		if len(itin.Segments) > 0 {
			carrierCode = itin.Segments[0].CarrierCode
		}

		airlineName := carrierCode
		if name, ok := result.Dictionaries.Carriers[carrierCode]; ok {
			airlineName = name
		}

		departure := ""
		if len(itin.Segments) > 0 {
			departure = itin.Segments[0].Departure.At
		}

		offers = append(offers, FlightOffer{
			Airline:   airlineName,
			Price:     price,
			Currency:  d.Price.Currency,
			Duration:  parseDuration(itin.Duration),
			Stops:     len(itin.Segments) - 1,
			Departure: departure,
		})
	}

	return offers, nil
}

// parseDuration converts ISO 8601 duration (PT2H30M) to readable format (2h30m).
func parseDuration(iso string) string {
	iso = strings.TrimPrefix(iso, "PT")
	iso = strings.ToLower(iso)
	return iso
}
