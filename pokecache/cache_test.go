package pokecache

import (
	"fmt"
	"testing"
	"time"
)

func TestNewCache(t *testing.T) {
	duration, err := time.ParseDuration("1s")
	if err != nil {
		t.Error("Error parsing duration")
	}
	actual := NewCache(duration)

	fmt.Printf("%v", actual)

	if actual.Content == nil {
		t.Error("Cache not defined")
	}
}

func TestAddCache(t *testing.T) {
	duration, err := time.ParseDuration("1s")
	if err != nil {
		t.Error("Error parsing duration")
	}
	actual := NewCache(duration)
	actual.Add("Location", []byte{}, duration)
	actual.Add("Locations2", []byte{}, duration)
	actual.Add("Locations3", []byte{}, duration)

	keysToCheck := []string{"Location", "Locations2", "Locations3"}
	for i := range keysToCheck {
		_, ok := actual.Content[keysToCheck[i]]
		if !ok {
			t.Errorf("Key %s not present", keysToCheck[i])
		}
	}
}

func TestGetCache(t *testing.T) {
	cases := []struct {
		key      string
		expected bool
	}{
		{
			key:      "Key_1",
			expected: true,
		},
		{
			key:      "Key_2",
			expected: true,
		},
		{
			key:      "Key_3",
			expected: false,
		},
	}
	duration, err := time.ParseDuration("1s")
	if err != nil {
		t.Error("Error parsing duration")
	}
	actual := NewCache(duration)
	actual.Add("Key_1", []byte{}, duration)
	actual.Add("Key_2", []byte{}, duration)

	for i := range cases {
		current_case := cases[i]
		_, ok := actual.Get(current_case.key)
		if ok != current_case.expected {
			t.Errorf("Unexpected result, expected %v and found %v", current_case.expected, ok)
		}
	}
}

func TestCacheExpiration(t *testing.T) {
	cases := []struct {
		key       string
		delayInMs int
		expected  bool
	}{
		{
			key:       "Key_1",
			delayInMs: 0,
			expected:  true,
		},
		{
			key:       "Key_2",
			delayInMs: 2000,
			expected:  false,
		},
	}

	interval, err := time.ParseDuration("300ms")
	if err != nil {
		t.Error("Error running test")
	}
	cache := NewCache(interval)
	for i := range cases {
		c := cases[i]
		cache.Add(c.key, []byte{}, time.Millisecond*300)
		time.Sleep(time.Duration(c.delayInMs) * time.Millisecond)
		fmt.Printf("Key: %s\n", c.key)
		_, ok := cache.Get(c.key)
		if ok != c.expected {
			t.Errorf("Unexpected value, expected %v, found %v", c.expected, ok)
		}
	}
}
