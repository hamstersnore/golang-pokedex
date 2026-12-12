package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"

	"github.com/hamstersnore/golang-pokedex/constants"
	"github.com/hamstersnore/golang-pokedex/models"
)

func commandCatch(c *config, pokemonName string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	pokeInfo, err := getPokemonInfo(c, pokemonName)
	if err != nil {
		return err
	}
	randomNumber := rand.Float64() * constants.POKEMON_MAX_BASE_EXPERIENCE
	limit := math.Min(float64(constants.POKEMON_MAX_BASE_EXPERIENCE/3+pokeInfo.BaseExperience), constants.POKEMON_MAX_BASE_EXPERIENCE)
	if randomNumber > limit {
		fmt.Printf("%s was caught!\n", pokemonName)
		c.pokedex[pokemonName] = pokeInfo
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}
	return nil
}

func mapPokemonInfoServiceRequest(url string) (*http.Request, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	return req, nil
}

func getPokemonInfo(c *config, pokemonName string) (models.Pokemon, error) {
	url := fmt.Sprintf("%s/%s", constants.URL_POKEMON_INFO, pokemonName)
	var err error
	data, ok := c.cache.Get(url)
	if !ok {
		data, err = getPokemonInfoFromService(c.client, url)
	}
	var svcRes models.Pokemon
	if err = json.Unmarshal(data, &svcRes); err != nil {
		return models.Pokemon{}, err
	}
	return svcRes, nil
}

func getPokemonInfoFromService(client *http.Client, url string) ([]byte, error) {
	req, err := mapPokemonInfoServiceRequest(url)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	return data, nil
}
