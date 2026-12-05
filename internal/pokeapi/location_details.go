package pokeapi

import (
	"encoding/json"
)

func (c *Client) ListPokemonEncounters(area string) ([]PokemonEncounters, error) {
	url := baseURL + "/location-area/" + area

	dat, err := c.Get(url)

	if err != nil {
		return nil, err
	}

	locationAreaResp := RespShallowLocationArea{}
	err = json.Unmarshal(dat, &locationAreaResp)

	if err != nil {
		return nil, err
	}

	return locationAreaResp.PokemonEncounters, nil
}
