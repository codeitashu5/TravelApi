package sources

import (
	"encoding/json"
	"os"
	"path/filepath"
	"travel-api/models"
)

// JSONRoute struct for JSON unmarshaling (time as string for flexibility)
type JSONRoute struct {
	ID               string  `json:"id"`
	StartDestination string  `json:"start_destination"`
	EndDestination   string  `json:"end_destination"`
	StartTime        string  `json:"start_time"`
	EndTime          string  `json:"end_time"`
	Price            float64 `json:"price"`
}

type jsonRoutesWrapper struct {
	Routes []JSONRoute `json:"routes"`
}

// GetJSONRoutes reads and parses routes from the JSON file
func GetJSONRoutes() ([]models.Route, error) {
	dataPath := filepath.Join("data", "routes.json")
	data, err := os.ReadFile(dataPath)
	if err != nil {
		return nil, err
	}

	var wrapper jsonRoutesWrapper
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}

	return convertJSONRoutesToModels(wrapper.Routes)
}
