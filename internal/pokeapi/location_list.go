package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Take a pointer to string because the LocationAreas struct has fields that are pointers.
func (c *Client) ListLocations(pageUrl *string) (LocationAreas, error) {
	url := baseURL + "/location-area"
	if pageUrl != nil {
		url = *pageUrl
	}

	var locationsResponse LocationAreas

	// If the data exists in the cache, use that data and return
	// early. No network request required. Unmarshal the data into
	// the address of our LocationAreas variable
	if data, exists := c.cache.Get(url); exists {
		if err := json.Unmarshal(data, &locationsResponse); err != nil {
			return LocationAreas{}, err
		}
		return locationsResponse, nil
	}

	// Set up the request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreas{}, err
	}

	// Send the request
	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreas{}, nil
	}

	// ensure we close the reading of the response body when the function ends
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return LocationAreas{}, fmt.Errorf("unexpected status: %s", res.Status)
	}

	// read the response body []byte data and store it with io.ReadAll.
	// cannot use a json.decoder because you won't get the bytes
	// and we need them to fill the cache
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreas{}, err
	}
	err = json.Unmarshal(data, &locationsResponse)
	if err != nil {
		return LocationAreas{}, err
	}

	// fill the cache with the new data from the network response
	c.cache.Add(url, data)
	return locationsResponse, nil

}
