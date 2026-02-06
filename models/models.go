package models

import "time"

// Route represents a travel route with start/end destinations and times
type Route struct {
	ID               string    `json:"id" xml:"id"`
	StartDestination string    `json:"start_destination" xml:"start_destination"`
	EndDestination   string    `json:"end_destination" xml:"end_destination"`
	StartTime        time.Time `json:"start_time" xml:"start_time"`
	EndTime          time.Time `json:"end_time" xml:"end_time"`
	Price            float64   `json:"price" xml:"price"`
}

// RoutesResponse wraps multiple routes for XML/JSON
type RoutesResponse struct {
	Routes []Route `json:"routes" xml:"route"`
}
