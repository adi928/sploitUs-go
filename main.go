package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
)

type SploitusRequest struct {
	Type   string `json:"type"`
	Sort   string `json:"sort"`
	Query  string `json:"query"`
	Title  bool   `json:"title"`
	Offset int    `json:"offset"`
}

type APIError struct {
	Error      string `json:"error"`
	StatusCode int    `json:"status_code"`
}

// Global cache instance (stores raw JSON response bytes)
// 100 max keys, expires after 5 minutes
var responseCache = expirable.NewLRU[string, []byte](100, nil, time.Minute*5)

func sendJSONError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	errResp := APIError{
		Error:      message,
		StatusCode: code,
	}
	json.NewEncoder(w).Encode(errResp)
}

// Scraper interface for extensible backends
type Scraper interface {
	Search(query, sort, qtype string, offset int) ([]byte, int, error)
}

// SploitusScraper implements the Scraper interface
type SploitusScraper struct{}

func (s *SploitusScraper) Search(query, sort, qtype string, offset int) ([]byte, int, error) {
	reqBody := SploitusRequest{
		Type:   qtype,
		Sort:   sort,
		Query:  query,
		Title:  false,
		Offset: offset,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Internal server error marshalling request")
	}

	client := &http.Client{
		Timeout: 10 * time.Second, // 10 second timeout requirement
	}

	maxRetries := 1 // Retry once on 429
	retryDelay := 2 * time.Second

	var resp *http.Response
	for i := 0; i <= maxRetries; i++ {
		req, err := http.NewRequest("POST", "https://sploitus.com/search", bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, http.StatusInternalServerError, fmt.Errorf("Error creating outbound request")
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Mozilla/5.0 (SploitGET Go Server Cache/Proxy)")

		log.Printf("Sending request to Sploitus: %s", string(jsonData))

		resp, err = client.Do(req)

		if err != nil {
			// If it's a timeout error
			if nerr, ok := err.(interface{ Timeout() bool }); ok && nerr.Timeout() {
				return nil, http.StatusGatewayTimeout, fmt.Errorf("Gateway Timeout: Sploitus took too long to respond")
			}
			return nil, http.StatusBadGateway, fmt.Errorf("Error querying Sploitus: %v", err)
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close() // Close before retrying
			if i < maxRetries {
				log.Printf("Received 429 Too Many Requests. Retrying in %v...", retryDelay)
				time.Sleep(retryDelay)
				continue
			} else {
				return nil, http.StatusTooManyRequests, fmt.Errorf("Sploitus rate limit exceeded (429). Please try again later.")
			}
		}

		// Break out of retry loop for other status codes
		break
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, http.StatusBadGateway, fmt.Errorf("Sploitus returned non-200 status %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Error reading response from Sploitus")
	}

	return bodyBytes, http.StatusOK, nil
}

// Global registry of scrapers
var scrapers = map[string]Scraper{
	"sploitus": &SploitusScraper{},
}

// Helper to construct a deterministic cache key from the request parameters and source
func getCacheKey(source, query, qtype, sort string, offset int) string {
	return fmt.Sprintf("%s:%s:%s:%s:%d", source, query, qtype, sort, offset)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendJSONError(w, "Method not allowed. Use GET.", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query().Get("query")
	if query == "" {
		sendJSONError(w, "Missing required 'query' parameter.", http.StatusBadRequest)
		return
	}

	qtype := r.URL.Query().Get("type")
	if qtype == "" {
		qtype = "exploits"
	}

	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "default"
	}

	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	source := r.URL.Query().Get("source")
	if source == "" {
		source = "sploitus"
	}

	// 1. Get the scraper
	scraper, exists := scrapers[source]
	if !exists {
		sendJSONError(w, fmt.Sprintf("Unknown source: '%s'. Available sources: sploitus.", source), http.StatusBadRequest)
		return
	}

	// 2. Check cache first
	cacheKey := getCacheKey(source, query, qtype, sort, offset)
	if cachedData, ok := responseCache.Get(cacheKey); ok {
		log.Printf("CACHE HIT: %s", cacheKey)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(cachedData)
		return
	}

	// 3. Perform the actual search via the scraper
	bodyBytes, statusCode, err := scraper.Search(query, sort, qtype, offset)
	if err != nil {
		sendJSONError(w, err.Error(), statusCode)
		return
	}

	log.Printf("CACHE MISS - Storing: %s", cacheKey)
	responseCache.Add(cacheKey, bodyBytes)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(bodyBytes)
}

func main() {
	http.HandleFunc("/search", searchHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		sendJSONError(w, "Endpoint not found.", http.StatusNotFound)
	})

	port := ":8080"
	log.Printf("Server listening on port %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
