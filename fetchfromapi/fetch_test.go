package fetchfromapi

import (
	"testing"
)

func TestGetLocationAreas(t *testing.T) {
	url := UrlLocationAreas

	res, err := GetLocationAreas(url)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	t.Logf("%v", res.Next)

	if res.Count == 0 {
		t.Errorf("Expected count > 0, got %d", res.Count)
	}

}
