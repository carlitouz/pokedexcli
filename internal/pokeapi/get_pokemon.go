package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/carlitouz/pokedexcli/internal/pokemon"
)

func (c *Client) GetPokemon(pokemonName string) (pokemon.Pokemon, error) {
	url := baseURL + "/pokemon/" + pokemonName
	var pokeResp pokemon.Pokemon

	if data, exists := c.cache.Get(url); exists {
		if err := json.Unmarshal(data, &pokeResp); err != nil {
			return pokemon.Pokemon{}, err
		}
		return pokeResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return pokemon.Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return pokemon.Pokemon{}, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return pokemon.Pokemon{}, fmt.Errorf("unexpected status: %s", res.Status)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return pokemon.Pokemon{}, err
	}
	err = json.Unmarshal(data, &pokeResp)
	c.cache.Add(url, data)

	return pokeResp, nil

}
