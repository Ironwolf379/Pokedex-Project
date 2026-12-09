package main

import "fmt"

func commandInspect(cfg *config, args ...string) error {
	if pokemon, ok := cfg.pokedex[args[0]]; ok {
		//if pokemon in pokedex
		fmt.Printf("Name: %v\n", pokemon.Name)
		fmt.Printf("Height: %v\n", pokemon.Height)
		fmt.Printf("Weight: %v\n", pokemon.Weight)
		fmt.Printf("Stats: \n")
		for _, val := range pokemon.Stats {
			fmt.Printf("	-%v: %v\n", val.Stat.Name, val.BaseStat)
		}
		fmt.Printf("Types: \n")
		for _, val := range pokemon.Types {
			fmt.Printf("	-%v\n", val.Type.Name)
		}

	} else {
		//if pokemon not found in pokedex
		fmt.Printf("'%v' not found in Pokedex, catch the Pokemon to be able to inspect it! \n", args[0])
	}

	return nil
}
