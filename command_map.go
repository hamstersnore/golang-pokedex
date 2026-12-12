package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hamstersnore/golang-pokedex/constants"
)

type LocationAreaResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous any    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(c *config, parameter string) error {

	url := constants.URL_LOCATION
	if c.nextLocation != "" {
		url = c.nextLocation
	}
	return getLocationsAndPrintResults(c, url)
}

func commandMapb(c *config, parameter string) error {
	if c.previousLocation == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	return getLocationsAndPrintResults(c, c.previousLocation)
}

func getLocationsAndPrintResults(c *config, url string) error {
	data, ok := c.cache.Get(url)
	var err error
	if !ok {
		fmt.Println("Getting data from service")
		data, err = getDataFromService(c, url)
		if err != nil {
			return err
		}
		c.cache.Add(url, data, time.Minute*5)
	} else {
		fmt.Println("Getting data from cache")
	}

	var response LocationAreaResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}

	for i := range response.Results {
		fmt.Println(response.Results[i].Name)
	}

	c.nextLocation = response.Next
	f, ok := response.Previous.(string)

	if ok {
		c.previousLocation = f
	}

	return nil
}

func getDataFromService(c *config, url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	res, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Not a success status code: %d", res.StatusCode)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	return data, nil
}
