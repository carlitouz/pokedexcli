package pokeapi

import (
	"testing"
)

func TestLocationsList(t *testing.T) {
	c := Client{}
	var pageUrl string
	pageUrlPtr := &pageUrl
	pageUrl = baseURL + "/location-area"
	res, err := c.ListLocations(pageUrlPtr)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	t.Logf("%v", res.Next)

	if res.Count == 0 {
		t.Errorf("Expected count > 0, got %d", res.Count)
	}

}
