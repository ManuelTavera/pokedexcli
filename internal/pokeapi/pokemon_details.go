package pokeapi

import "encoding/json"

func (c *Client) GetPokemonDetails(name string) (PokemonDetails, error) {
	url := baseURL + "/pokemon/" + name

	dat, err := c.Get(url)

	if err != nil {
		return PokemonDetails{}, err
	}

	pokemonDetailResp := PokemonDetails{}
	err = json.Unmarshal(dat, &pokemonDetailResp)

	if err != nil {
		return PokemonDetails{}, err
	}

	return pokemonDetailResp, nil
}
