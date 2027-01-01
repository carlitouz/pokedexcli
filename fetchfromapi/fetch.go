package fetchfromapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const UrlLocationAreas = "https://pokeapi.co/api/v2/location-area/"

type LocationAreas struct {
	Count    int                 `json:"count"`
	Next     *string             `json:"next"`
	Previous *string             `json:"previous"`
	Results  []map[string]string `json:"results"`
}

func GetLocationAreas(urlLocationAreas string) (LocationAreas, error) {
	res, err := http.Get(urlLocationAreas)
	if err != nil {
		return LocationAreas{}, fmt.Errorf("Error creating request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return LocationAreas{}, fmt.Errorf("Response failed with status code: %d\n", res.StatusCode)
	}

	var locations LocationAreas
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locations)
	if err != nil {
		return LocationAreas{}, fmt.Errorf("Error decoding JSON data: %w", err)
	}

	return locations, nil

}
