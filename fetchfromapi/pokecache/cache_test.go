package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second

	c := NewCache(interval)
	c.Add("first", []byte("original"))
	c.Add("second", []byte("other"))
	c.Add("first", []byte("updated"))

	ts := []struct {
		key   string
		want  string
		found bool
	}{
		{key: "first", want: "updated", found: true},
		{key: "second", want: "other", found: true},
		{key: "missing", found: false},
	}
	for _, testCase := range ts {
		t.Run(testCase.key, func(t *testing.T) {
			res, ok := c.Get(testCase.key)
			if ok != testCase.found || string(res) != testCase.want {
				t.Fatalf("Get(%q) = %q, %v; want %q, %v", testCase.key, res, ok, testCase.want, testCase.found)
			}
			if !ok && res != nil {
				t.Fatal("missing key should return nil")
			}
		})
	}

}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + (5 * time.Millisecond)

	c := NewCache(baseTime)
	c.Add("example data", []byte("testdata"))

	_, ok := c.Get("example data")
	if !ok {
		t.Errorf("expected to find a key")
	}

	time.Sleep(waitTime)

	_, ok = c.Get("example data")
	if ok {
		t.Errorf("expected to not find a key")
	}
}
