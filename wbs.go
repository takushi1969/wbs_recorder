package main

import (
	"log"
	"os"
	"time"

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

type CurrentWbs struct {
	code string
	title string
	start time.Time
}

var currentWbs CurrentWbs

func setCurrentWbs(code, title string) {
	currentWbs.code = code
	currentWbs.title = title
	currentWbs.start = time.Now()

	log.Printf("%s %s %v",
		currentWbs.code, currentWbs.title, currentWbs.start)
}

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
