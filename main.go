package main

import (
	"flag"
	"os"
	"path/filepath"
)

var initFile string

func init() {
	homedir, _ := os.UserHomeDir()
	flag.StringVar(
		&initFile,
		"i",
		filepath.Join(homedir, "wbs.toml"),
		"the parameter file formatted in TOML")

	flag.Parse()
}

func main() {
	config := parseToml(initFile)
	gui(config)
}
