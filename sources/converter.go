package sources

import (
	"time"
	"travel-api/models"
)

// Time format used in both XML and JSON
const timeLayout = "2006-01-02T15:04:05Z07:00"

func parseTime(s string) (time.Time, error) {
	return time.Parse(timeLayout, s)
}

func convertXMLRoutesToModels(routes []XMLRoute) ([]models.Route, error) {
	result := make([]models.Route, len(routes))
	for i, r := range routes {
		startTime, err := parseTime(r.StartTime)
		if err != nil {
			return nil, err
		}
		endTime, err := parseTime(r.EndTime)
		if err != nil {
			return nil, err
		}
		result[i] = models.Route{
			ID:               r.ID,
			StartDestination: r.StartDestination,
			EndDestination:   r.EndDestination,
			StartTime:        startTime,
			EndTime:          endTime,
			Price:            r.Price,
		}
	}
	return result, nil
}

func convertJSONRoutesToModels(routes []JSONRoute) ([]models.Route, error) {
	result := make([]models.Route, len(routes))
	for i, r := range routes {
		startTime, err := parseTime(r.StartTime)
		if err != nil {
			return nil, err
		}
		endTime, err := parseTime(r.EndTime)
		if err != nil {
			return nil, err
		}
		result[i] = models.Route{
			ID:               r.ID,
			StartDestination: r.StartDestination,
			EndDestination:   r.EndDestination,
			StartTime:        startTime,
			EndTime:          endTime,
			Price:            r.Price,
		}
	}
	return result, nil
}
