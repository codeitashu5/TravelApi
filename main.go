package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"travel-api/models"
	"travel-api/sources"
)

func main() {
	http.HandleFunc("/routes", routesHandler)
	log.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func routesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse query parameters
	query := r.URL.Query()
	startDestination := strings.TrimSpace(query.Get("start_destination"))
	endDestination := strings.TrimSpace(query.Get("end_destination"))
	startTimeStr := strings.TrimSpace(query.Get("start_time"))
	endTimeStr := strings.TrimSpace(query.Get("end_time"))

	// Fetch routes from both sources
	xmlRoutes, err := sources.GetXMLRoutes()
	if err != nil {
		log.Printf("Error loading XML routes: %v", err)
		http.Error(w, "Failed to load XML routes", http.StatusInternalServerError)
		return
	}

	jsonRoutes, err := sources.GetJSONRoutes()
	if err != nil {
		log.Printf("Error loading JSON routes: %v", err)
		http.Error(w, "Failed to load JSON routes", http.StatusInternalServerError)
		return
	}

	// Merge routes from both sources
	merged := append(xmlRoutes, jsonRoutes...)

	// Filter based on query parameters
	filtered := filterRoutes(merged, FilterParams{
		StartDestination: startDestination,
		EndDestination:   endDestination,
		StartTime:        startTimeStr,
		EndTime:          endTimeStr,
	})

	// Return merged and filtered response
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"routes": filtered,
		"count":  len(filtered),
	}
	json.NewEncoder(w).Encode(response)
}

// FilterParams holds query parameter filters
type FilterParams struct {
	StartDestination string
	EndDestination   string
	StartTime        string
	EndTime          string
}

func filterRoutes(routes []models.Route, params FilterParams) []models.Route {
	if params.StartDestination == "" && params.EndDestination == "" &&
		params.StartTime == "" && params.EndTime == "" {
		return routes
	}

	var result []models.Route
	for _, route := range routes {
		if matchesFilter(route, params) {
			result = append(result, route)
		}
	}
	return result
}

func parseQueryTime(s string) (time.Time, error) {
	// Try RFC3339 / ISO 8601 format first
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02T15:04:05Z", s); err == nil {
		return t, nil
	}
	// Try Unix timestamp (seconds)
	if unix, err := strconv.ParseInt(s, 10, 64); err == nil {
		if unix > 1e12 {
			// Milliseconds
			return time.UnixMilli(unix).UTC(), nil
		}
		// Seconds
		return time.Unix(unix, 0).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid timestamp: %s", s)
}

func matchesFilter(route models.Route, params FilterParams) bool {
	// Filter by start destination (case-insensitive partial match)
	if params.StartDestination != "" {
		if !strings.EqualFold(route.StartDestination, params.StartDestination) &&
			!strings.Contains(strings.ToLower(route.StartDestination), strings.ToLower(params.StartDestination)) {
			return false
		}
	}

	// Filter by end destination (case-insensitive partial match)
	if params.EndDestination != "" {
		if !strings.EqualFold(route.EndDestination, params.EndDestination) &&
			!strings.Contains(strings.ToLower(route.EndDestination), strings.ToLower(params.EndDestination)) {
			return false
		}
	}

	// Filter by start time (route starts on or after the given time)
	if params.StartTime != "" {
		filterTime, err := parseQueryTime(params.StartTime)
		if err != nil {
			return false
		}
		if route.StartTime.Before(filterTime) {
			return false
		}
	}

	// Filter by end time (route ends on or before the given time)
	if params.EndTime != "" {
		filterTime, err := parseQueryTime(params.EndTime)
		if err != nil {
			return false
		}
		if route.EndTime.After(filterTime) {
			return false
		}
	}

	return true
}
