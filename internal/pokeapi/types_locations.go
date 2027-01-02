package pokeapi

type LocationAreas struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type Location struct {
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

/*
type Location struct {
	Id                   int
	Name                 string
	GameIndex            int
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string
			URL  string
		}
		VersionDetails []struct {
			Rate    int
			Version struct {
				Name string
				URL  string
			}
		}
	}
	Location struct {
		Name string
		URL  string
	}
	Names []struct {
		Name     string
		Language struct {
			Name string
			URL  string
		}
	}
	PokemonEncounters []struct {
		Pokemon struct {
			Name string
			URL  string
		}
		VersionDetails []struct {
			Version struct {
				Name string
				URL  string
			}
			MaxChance        int
			EncounterDetails []struct {
				MinLevel int
				MaxLevel int
				Chance   int
				Method   struct {
					Name string
					URL  string
				}
				ConditionValues []struct {
					Name string
					URL  string
				}
				PokemonDetails struct {
					MinPerfectIVs int
					AlwaysShiny   bool
					NeverShiny    bool
					IsAlpha       bool
				}
			}
		}
	}
}*/
