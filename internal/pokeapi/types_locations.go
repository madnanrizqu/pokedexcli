package pokeapi

type RespShallowLocations struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type RespShallowLocation struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

// NamedRef is the PokeAPI's ubiquitous {"name", "url"} reference.
type NamedRef struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// PokemonEncounter is one species that can appear in a location area. Named
// rather than anonymous so callers outside this package can work with the
// slice — an anonymous struct type cannot be written down anywhere else.
type PokemonEncounter struct {
	Pokemon        NamedRef `json:"pokemon"`
	VersionDetails []struct {
		Version          NamedRef `json:"version"`
		MaxChance        int      `json:"max_chance"`
		EncounterDetails []struct {
			MinLevel        int           `json:"min_level"`
			MaxLevel        int           `json:"max_level"`
			Chance          int           `json:"chance"`
			Method          NamedRef      `json:"method"`
			ConditionValues []interface{} `json:"condition_values"`
			PokemonDetails  interface{}   `json:"pokemon_details"`
		} `json:"encounter_details"`
	} `json:"version_details"`
}
