package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"pokedex/internal/pokecache"
	"pokedex/internal/serialization"
	"strings"
	"time"
)

var pokeapiBaseUrl = "https://pokeapi.co/api/v2"

type Config struct {
	Next     string
	Previous string
}

func commandExit(args []string, cfg *Config, pokedex *[]string, cache *pokecache.Cache) {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
}

func commandHelp(args []string, cfg *Config, pokedex *[]string, cache *pokecache.Cache) {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for key := range cmdList {
		cmd := cmdList[key]
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
}

func commandMap(args []string, cfg *Config, pokedex *[]string, cache *pokecache.Cache) {
	url := pokeapiBaseUrl + "/location"
	if cfg.Next != "" {
		url = cfg.Next
	}

	if data, ok := cache.Get(url); ok {
		var result serialization.LocationListRequestResponse
		err := json.Unmarshal(data, &result)
		if err != nil {
			log.Fatal(err)
		}

		cfg.Next = result.Next
		cfg.Previous = result.Previous

		fmt.Println("")
		for _, v := range result.Results {
			fmt.Println(v.Name + "-area")
		}
		return
	}

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	cache.Add(url, bodyBytes)

	var result serialization.LocationListRequestResponse
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		log.Fatal(err)
	}

	cfg.Next = result.Next
	cfg.Previous = result.Previous

	fmt.Println("")
	for _, v := range result.Results {
		fmt.Println(v.Name)
	}
}

func commandMapb(args []string, cfg *Config, pokedex *[]string, cache *pokecache.Cache) {
	if cfg.Previous == "" {
		fmt.Println("Nowhere to go but forward!")
		return
	}

	url := cfg.Previous

	if data, ok := cache.Get(url); ok {
		var result serialization.LocationListRequestResponse
		err := json.Unmarshal(data, &result)
		if err != nil {
			log.Fatal(err)
		}

		cfg.Next = result.Next
		cfg.Previous = result.Previous

		fmt.Println("")
		for _, v := range result.Results {
			fmt.Println(v.Name)
		}
		return
	}

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	cache.Add(url, bodyBytes)

	var result serialization.LocationListRequestResponse
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		log.Fatal(err)
	}

	cfg.Next = result.Next
	cfg.Previous = result.Previous

	fmt.Println("")
	for _, v := range result.Results {
		fmt.Println(v.Name + "-area")
	}
}

func commandExplore(args []string, cfg *Config, pokedex *[]string, cache *pokecache.Cache) {
	if len(args) != 1 {
		fmt.Println("Please provide a location area name")
		return
	}

	url := pokeapiBaseUrl + "/location-area/" + args[0]
	fmt.Printf("Debug: Requesting URL: %s\n", url)

	var area serialization.LocationAreaResponse

	if data, ok := cache.Get(url); ok {
		fmt.Println("Debug: Found in cache")
		if err := json.Unmarshal(data, &area); err != nil {
			fmt.Printf("Debug: Cache unmarshal error: %v\n", err)
			log.Fatal(err)
		}
		fmt.Println("Exploring " + area.Name)
		for _, v := range area.PokemonEncounters {
			fmt.Println(v.Pokemon.Name)
		}
		return
	}

	fmt.Println("Debug: Making HTTP request")
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Debug: HTTP error: %v\n", err)
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		fmt.Printf("Location area '%s' not found\n", args[0])
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Debug: Read error: %v\n", err)
		log.Fatal(err)
	}

	cache.Add(url, bodyBytes)

	if err := json.Unmarshal(bodyBytes, &area); err != nil {
		fmt.Printf("Debug: Response unmarshal error: %v\n", err)
		log.Fatal(err)
	}

	fmt.Println("Exploring " + area.Name)
	for _, v := range area.PokemonEncounters {
		fmt.Println(v.Pokemon.Name)
	}
}

func commandCatch(args []string, cfg *Config, pokedex *[]string, cache *pokecache.Cache) {
	if len(args) != 1 {
		fmt.Println("Please provide a pokemon name")
		return
	}

	url := pokeapiBaseUrl + "/pokemon/" + args[0]

	var pokemon serialization.PokemonResponse

	if data, ok := cache.Get(url); ok {
		if err := json.Unmarshal(data, &pokemon); err != nil {
			log.Fatal(err)
		}

		fmt.Println("Throwing a Pokeball at " + pokemon.Name)
	}

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	cache.Add(url, bodyBytes)

	if err := json.Unmarshal(bodyBytes, &pokemon); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Throwing a Pokeball at " + pokemon.Name + "...")

	// randomValue := fn(pokemon.BaseExperience)
	randomInt := rand.Intn(100)

	if randomInt > 10 {
		*pokedex = append(*pokedex, pokemon.Name)
		fmt.Println(pokemon.Name + " was caught!")
	} else {
		fmt.Println(pokemon.Name + " escaped!")
	}
}

func commandPokedex(args []string, cfg *Config, pokedex *[]string, cache *pokecache.Cache) {
	if len(*pokedex) == 0 {
		fmt.Println("Pokedex is empty! Go out and catch something, you rascal!")
	}

	for _, v := range *pokedex {
		fmt.Println(v)
	}

}

type cliCommand struct {
	name        string
	description string
	callback    func(args []string, cfg *Config, pokedex *[]string, cache *pokecache.Cache)
}

var cmdList map[string]cliCommand

func init() {
	cmdList = map[string]cliCommand{
		"exit": {
			name:        "Exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "Help",
			description: "Displays a helpful message",
			callback:    commandHelp,
		},
		"map": {
			name:        "Map",
			description: "Displays location names on the map",
			callback:    commandMap,
		},
		"mapb": {
			name:        "Mapb",
			description: "Displays the last location list on the map",
			callback:    commandMapb,
		},
		"explore": {
			name:        "Explore",
			description: "Explore a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "Catch",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"pokedex": {
			name:        "Pokedex",
			description: "View caught pokemon",
			callback:    commandPokedex,
		},
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cache := pokecache.NewCache(10 * time.Minute)
	var pokedex []string
	cfg := Config{}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		if len(cleanedInput) == 0 {
			fmt.Println("Please enter a command")
			continue
		}
		command := cleanedInput[0]
		args := cleanedInput[1:]
		if cmd, exists := cmdList[command]; exists {
			cmd.callback(args, &cfg, &pokedex, cache)
		} else {
			fmt.Println("Unknown command. Type 'help' to see available commands")
		}
	}
}

func cleanInput(input string) []string {
	return strings.Split(strings.ToLower(input), " ")
}
