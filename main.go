package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

const AppName = "WBS"

var TopDir string
var WBSDir string
var LogDir string
var InitFile string

var Logger *log.Logger

func init() {
	homedir, _ := os.UserHomeDir()
	TopDir = filepath.Join(homedir, ".wbs")
	WBSDir = filepath.Join(TopDir, "db")
	LogDir = filepath.Join(TopDir, "log")
	for _, dir := range []string{TopDir, WBSDir, LogDir} {
		os.MkdirAll(dir, 0777)
	}
	
	flag.StringVar(
		&InitFile,
		"i",
		filepath.Join(TopDir, "wbs.toml"),
		"the parameter file formatted in TOML")

	flag.Parse()
}

func main() {
	f, err := os.OpenFile(
		filepath.Join(LogDir,
			fmt.Sprintf("%s.log", time.Now().Format(time.DateOnly))),
		os.O_CREATE|os.O_APPEND |os.O_WRONLY, 0644)
	if err != nil {
		log.Panic(err)
	}
	Logger = log.New(f, "", log.LstdFlags|log.Lshortfile)

	config := parseToml(InitFile)
	gui(config)
}
