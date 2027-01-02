package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocation(location string) (Location, error) {
	url := baseURL + "/location-area/" + location

	var locs Location

	if data, exists := c.cache.Get(url); exists {
		if err := json.Unmarshal(data, &locs); err != nil {
			return Location{}, err
		}
		return locs, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Location{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Location{}, err
	}
	err = json.Unmarshal(data, &locs)
	if err != nil {
		return Location{}, err
	}

	c.cache.Add(url, data)

	return locs, nil

}
