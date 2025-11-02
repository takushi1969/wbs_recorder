package main

// https://docs.fyne.io/

import (
	_ "embed"
	"fmt"
	_ "time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/driver/desktop"
)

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
			}))
		desk.SetSystemTrayMenu(m)
		main.SetCloseIntercept(func() {
			main.Hide()
		})
	}
}

func create_main_window(app fyne.App, config Work) fyne.Window {
	main := app.NewWindow("WBS Viewer")
	
	values := []string{}

	for _, titles := range config.Wbs {
		values = append(values, titles.Titles...)
	}
	
	combo := widget.NewRadioGroup(values, func(s string) {
		fmt.Println("Selected:", s)
	})
	main.SetContent(combo)
	return main
}
	
func gui(config Work) {
	app  := app.New()
	main := create_main_window(app, config)

	set_system_tray(app, main)
	app.Run()
}
