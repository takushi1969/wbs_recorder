package main

import (
	"fmt"
)

type ForegroundApp struct {
	name string
	id int
}

func (fgApp ForegroundApp)String() string {
	return fmt.Sprintf("Name: '%s', ID: '%d'", fgApp.name, fgApp.id)
}

var FgApp ForegroundApp

func isChangedForegroundApp() bool {
	if FgApp.name == "" {
		FgApp = getForegroundApp()
		Logger.Println("FgApp is initialized: ", FgApp)
		return true
	}

	curFgApp := getForegroundApp()
	if (curFgApp.name != "") && (curFgApp.name != AppName) {
		if curFgApp.name != FgApp.name ||
			curFgApp.id != FgApp.id {
			Logger.Printf("FgApp is changed from %s to %s", FgApp, curFgApp)
			FgApp = curFgApp
			return true
		}
	}
	
	Logger.Printf("FgApp is not changed: cur %s, fg %s", curFgApp, FgApp)
	
	return false
}
