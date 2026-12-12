package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/hamstersnore/golang-pokedex/constants"
	"github.com/hamstersnore/golang-pokedex/models"
)

func commandExplore(c *config, locationName string) error {
	url := fmt.Sprintf("%s/%s", constants.URL_LOCATION, locationName)
	data, ok := c.cache.Get(url)
	var err error
	if !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return err
		}
		res, err := c.client.Do(req)
		if err != nil {
			return err
		}
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("Invalid status code: %d", res.StatusCode)
		}
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		c.cache.Add(url, data, constants.CACHE_DURATION_HTTP)
	}
	var resModel models.GetLocationAreaResponse
	if err = json.Unmarshal(data, &resModel); err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", resModel.Name)
	fmt.Println("Found Pokemon:")
	for i := range resModel.PokemonEncounters {
		fmt.Printf("- %s\n", resModel.PokemonEncounters[i].Pokemon.Name)
	}
	return nil
}
