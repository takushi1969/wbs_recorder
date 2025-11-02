package main

import (
	"os"
	
	"github.com/naoina/toml"
)

	
type (
	Work struct {
		Wbs map[string]wbs
	}

	wbs struct {
		Titles []string
	}
)

func parseToml(initFile string) Work {
	f, err := os.Open(initFile)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var config Work
	if err := toml.NewDecoder(f).Decode(&config); err != nil {
		panic(err)
	}

	return config
}
