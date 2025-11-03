package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/naoina/toml"
	_ "modernc.org/sqlite"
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
	start int64
}

var currentWbs CurrentWbs

func setCurrentWbs(code, title string) {
	if currentWbs.code != "" {
		recordWBS()
	}
	currentWbs.code = code
	currentWbs.title = title
	currentWbs.start = time.Now().Local().Unix()

	Logger.Printf("%s %s %v",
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

func recordWBS() {
	db, err := sql.Open("sqlite", filepath.Join(WBSDir, "wbs.sqlite3"))
	if err != nil {
		Logger.Fatal(err)
	}
	defer db.Close()

	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	appSignal := make(chan os.Signal, 3)
	signal.Notify(appSignal, os.Interrupt)

	go func() {
		<- appSignal
		stop()
	}()

	insertWBS(db, ctx)
}

func insertWBS(db *sql.DB, ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	result, err := db.ExecContext(ctx,
		`insert into wbs (code, title, start, end) values (?,?,?,?);`,
		currentWbs.code, currentWbs.title, currentWbs.start, time.Now().Local().Unix())
	if err != nil {
		log.Fatal(err)
	}
	Logger.Print(result)
}
