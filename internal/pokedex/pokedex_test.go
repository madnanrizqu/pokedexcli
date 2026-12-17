package pokedex

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/madnanrizqu/pokedexcli/internal/pokeapi"
)

// pokemonResponse builds a PokeAPI-shaped response without having to spell out
// the deeply nested anonymous structs the generated types use. Going through
// JSON keeps the fixture readable and proves the json tags line up too.
func pokemonResponse(name string, hp, attack, defense, speed int) pokeapi.RespShallowPokemon {
	raw := `{
		"name": "` + name + `",
		"height": 4,
		"weight": 60,
		"stats": [
			{"base_stat": ` + strconv.Itoa(hp) + `, "stat": {"name": "hp"}},
			{"base_stat": ` + strconv.Itoa(attack) + `, "stat": {"name": "attack"}},
			{"base_stat": ` + strconv.Itoa(defense) + `, "stat": {"name": "defense"}},
			{"base_stat": ` + strconv.Itoa(speed) + `, "stat": {"name": "speed"}}
		],
		"types": [{"slot": 1, "type": {"name": "electric"}}]
	}`

	var res pokeapi.RespShallowPokemon
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		panic(err)
	}
	return res
}

func TestNewPokedexStartsEmpty(t *testing.T) {
	p := NewPokedex()

	if got := len(p.GetAll()); got != 0 {
		t.Errorf("GetAll() returned %d entries, want 0", got)
	}
	if _, ok := p.Get("pikachu"); ok {
		t.Error("Get() found pikachu in a brand new pokedex")
	}
}

func TestAddThenGetRoundTrips(t *testing.T) {
	p := NewPokedex()
	p.Add(pokemonResponse("pikachu", 35, 55, 40, 90))

	got, ok := p.Get("PIKACHU") // lookup is case sensitive today
	if !ok {
		// The API always lowercases names, and Add stores by res.Name.
		got, ok = p.Get("pikachu")
	}
	if !ok {
		t.Fatal("Get() could not find a pokemon that was just added")
	}
	if got.Name != "pikachu" {
		t.Errorf("Name = %q, want %q", got.Name, "pikachu")
	}
	if got.Height != 4 || got.Weight != 60 {
		t.Errorf("Height/Weight = %d/%d, want 4/60", got.Height, got.Weight)
	}
}

func TestGetReportsMissWithoutPanicking(t *testing.T) {
	p := NewPokedex()

	got, ok := p.Get("mewtwo")
	if ok {
		t.Error("Get() reported a hit for a pokemon that was never added")
	}
	if got.Name != "" || got.Stats != nil {
		t.Errorf("miss returned %+v, want the zero Pokemon", got)
	}
}

func TestAddOverwritesAnExistingEntry(t *testing.T) {
	p := NewPokedex()
	p.Add(pokemonResponse("pikachu", 1, 1, 1, 1))
	p.Add(pokemonResponse("pikachu", 99, 99, 99, 99))

	if got := len(p.GetAll()); got != 1 {
		t.Fatalf("GetAll() has %d entries after re-adding, want 1", got)
	}
	got, _ := p.Get("pikachu")
	if got.Stats["hp"] != 99 {
		t.Errorf("Stats[hp] = %d, want the newly added 99", got.Stats["hp"])
	}
}

func TestAddKeepsSeparatePokemonApart(t *testing.T) {
	p := NewPokedex()
	p.Add(pokemonResponse("pikachu", 4, 60, 0, 0))
	p.Add(pokemonResponse("charmander", 6, 85, 0, 0))

	if got := len(p.GetAll()); got != 2 {
		t.Fatalf("GetAll() has %d entries, want 2", got)
	}
}

func TestFromAPIFlattensStatsAndTypes(t *testing.T) {
	res := pokeapi.RespShallowPokemon{
		Name:   "pikachu",
		Height: 4,
		Weight: 60,
		Stats: []struct {
			BaseStat int `json:"base_stat"`
			Effort   int `json:"effort"`
			Stat     struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"stat"`
		}{
			{BaseStat: 35, Stat: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "hp"}},
			{BaseStat: 55, Stat: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "attack"}},
		},
		Types: []struct {
			Slot int `json:"slot"`
			Type struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"type"`
		}{
			{Slot: 1, Type: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "electric"}},
			{Slot: 2, Type: struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}{Name: "flying"}},
		},
	}

	got := FromAPI(res)

	if got.Stats["hp"] != 35 || got.Stats["attack"] != 55 {
		t.Errorf("Stats = %v, want hp:35 and attack:55", got.Stats)
	}
	if len(got.Stats) != 2 {
		t.Errorf("Stats has %d entries, want 2", len(got.Stats))
	}
	wantTypes := []string{"electric", "flying"}
	if len(got.Types) != 2 || got.Types[0] != wantTypes[0] || got.Types[1] != wantTypes[1] {
		t.Errorf("Types = %v, want %v", got.Types, wantTypes)
	}
}
