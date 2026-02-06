package sources

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"travel-api/models"
)

// XMLRoute struct for XML unmarshaling (time as string for flexibility)
type XMLRoute struct {
	ID               string  `xml:"id"`
	StartDestination string  `xml:"start_destination"`
	EndDestination   string  `xml:"end_destination"`
	StartTime        string  `xml:"start_time"`
	EndTime          string  `xml:"end_time"`
	Price            float64 `xml:"price"`
}

type xmlRoutesWrapper struct {
	XMLName xml.Name   `xml:"routes"`
	Routes  []XMLRoute `xml:"route"`
}

// GetXMLRoutes reads and parses routes from the XML file
func GetXMLRoutes() ([]models.Route, error) {
	dataPath := filepath.Join("data", "routes.xml")
	data, err := os.ReadFile(dataPath)
	if err != nil {
		return nil, err
	}

	var wrapper xmlRoutesWrapper
	if err := xml.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}

	return convertXMLRoutesToModels(wrapper.Routes)
}
