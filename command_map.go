package main

import (
	"encoding/json"
	"fmt"
	"net/http"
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

func commandMap(c *config) error {

	url := "https://pokeapi.co/api/v2/location-area/"
	if c.nextLocation != "" {
		url = c.nextLocation
	}
	return getLocationsAndPrintResults(c, url)
}

func commandMapb(c *config) error {
	if c.previousLocation == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	return getLocationsAndPrintResults(c, c.previousLocation)
}

func getLocationsAndPrintResults(c *config, url string) error {
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	if res.StatusCode != 200 {
		return fmt.Errorf("Not a success status code: %d", res.StatusCode)
	}

	var response LocationAreaResponse
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&response); err != nil {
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
