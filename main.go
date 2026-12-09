package main

import (
	"time"

	"github.com/Ironwolf379/Pokedex-Project/internal/pokecache"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		cache:    pokecache.NewCache(5 * time.Minute),
		pokedex:  map[string]pokemonInfo{},
	}
	startRepl(cfg)
}
