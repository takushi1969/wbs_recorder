package main

// https://docs.fyne.io/

import (
	_ "embed"
	"fmt"
	_ "log"
	"regexp"
	"sort"
	"time"
	_ "time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// https://fonts.google.com/icons?q=account+tree&selected=Material+Symbols+Outlined:account_tree:FILL@0;wght@400;GRAD@0;opsz@24&icon.query=account_tree&icon.size=24&icon.color=%23FFFFFF
//go:embed images/account_tree.png
var icon_img []byte

type icon_resource struct {}

func (icon icon_resource)Name() string {
	return "account_tree.png"
}
func (icon icon_resource)Content() []byte {
	return icon_img
}

func set_system_tray(app fyne.App, main fyne.Window) {

	if desk, ok := app.(desktop.App); ok {
		var icon icon_resource
		desk.SetSystemTrayIcon(icon)
		
		m := fyne.NewMenu("WBS",
			fyne.NewMenuItem("Show", func() {
				main.Show()
				// main.RequestFocus()
			}))
		desk.SetSystemTrayMenu(m)
		main.SetCloseIntercept(func() {
			main.Hide()
		})
	}
}

func create_main_window(app fyne.App, config Work) fyne.Window {
	main := app.NewWindow(AppName)
	
	var values sort.StringSlice

	for wbs, titles := range config.Wbs {
		for _, title := range titles.Titles {
			values = append(values, fmt.Sprintf("%s(%s)", title, wbs))
		}
	}
	sort.Sort(values)
	
	combo := widget.NewRadioGroup(values, func(s string) {
		re := regexp.MustCompile(`(.+?)(?:\()(.+?)(?:\))`)
		match := re.FindStringSubmatch(s)
		if len(match) > 2 {
			setCurrentWbs(match[1], match[2])
		}
	})
	main.SetContent(combo)
	return main
}
	
func gui(config Work) {
	app  := app.New()
	main := create_main_window(app, config)

	go func() {
		ticker := time.NewTicker(6 * time.Minute)
		for range ticker.C {
			fyne.Do(func() {
				if isChangedForegroundApp() {
					main.Show()
					main.RequestFocus()
				}
			})
		}
	}()
	set_system_tray(app, main)
	app.Run()
}
