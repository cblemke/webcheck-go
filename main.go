package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Site struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type CheckResult struct {
	Site       Site   `json:"site"`
	Online     bool   `json:"online"`
	StatusCode int    `json:"statusCode"`
	Status     string `json:"status"`
	LatencyMS  int64  `json:"latencyMs"`
	Error      string `json:"error,omitempty"`
	CheckedAt  string `json:"checkedAt"`
}

var sites = []Site{
	{ID: "youtube", Name: "YouTube", URL: "https://www.youtube.com"},
	{ID: "wikipedia", Name: "Wikipedia", URL: "https://www.wikipedia.org"},
	{ID: "google", Name: "Google", URL: "https://www.google.com"},
	{ID: "amazon", Name: "Amazon", URL: "https://www.amazon.com"},
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

func main() {
	staticDir, err := filepath.Abs("static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/sites", sitesHandler)
	mux.HandleFunc("/api/check", checkHandler)
	mux.Handle("/", http.FileServer(http.Dir(staticDir)))

	address := ":8080"
	log.Printf("WebCheck escuchando en http://localhost%s", address)
	log.Fatal(http.ListenAndServe(address, loggingMiddleware(mux)))
}

func sitesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, sites)
}

func checkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimSpace(r.URL.Query().Get("site"))
	if id == "all" || id == "" {
		results := make([]CheckResult, len(sites))
		var wg sync.WaitGroup
		for i, site := range sites {
			wg.Add(1)
			go func(index int, current Site) {
				defer wg.Done()
				results[index] = checkSite(r.Context(), current)
			}(i, site)
		}
		wg.Wait()
		writeJSON(w, results)
		return
	}

	for _, site := range sites {
		if site.ID == id {
			writeJSON(w, checkSite(r.Context(), site))
			return
		}
	}
	http.Error(w, "sitio no encontrado", http.StatusNotFound)
}

func checkSite(parent context.Context, site Site) CheckResult {
	started := time.Now()
	result := CheckResult{Site: site, CheckedAt: started.Format(time.RFC3339)}

	ctx, cancel := context.WithTimeout(parent, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, site.URL, nil)
	if err != nil {
		result.Error = err.Error()
		result.LatencyMS = time.Since(started).Milliseconds()
		return result
	}
	req.Header.Set("User-Agent", "WebCheck-learning-project/1.0")
	response, err := httpClient.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.LatencyMS = time.Since(started).Milliseconds()
		return result
	}
	response.Body.Close()

	result.StatusCode = response.StatusCode
	result.Status = response.Status
	result.Online = response.StatusCode >= 200 && response.StatusCode < 400
	result.LatencyMS = time.Since(started).Milliseconds()
	return result
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("error escribiendo JSON: %v", err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, formatDuration(time.Since(started)))
	})
}

func formatDuration(duration time.Duration) string {
	return fmt.Sprintf("%d ms", duration.Milliseconds())
}
