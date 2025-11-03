//go:build linux
package main

// https://extensions.gnome.org/extension/5592/focused-window-d-bus/

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/godbus/dbus"
)

type FocusedWindow struct {
	Title string
	Pid int
}
	
func getForegroundApp() ForegroundApp {
	conn, err := dbus.SessionBus()
	if err != nil {
		fmt.Fprintf(
			os.Stderr, "Failed to connect to session bus: %v\n", err)
		os.Exit(1)
	}

	obj := conn.Object("org.gnome.Shell",
		"/org/gnome/shell/extensions/FocusedWindow")
	
	var srep string
	err = obj.Call(
		"org.gnome.shell.extensions.FocusedWindow.Get", 0).Store(&srep)
	if err != nil {
		fmt.Fprintf(os.Stderr,
			"Failed to call org.gnome.Shell.Eval: %v\n", err)
		os.Exit(1)
	}

	var focused FocusedWindow
	err = json.Unmarshal([]byte(srep), &focused)
	if err == nil {
		Logger.Printf("%v", focused)
	} else {
		fmt.Println(err)
	}

	var fgApp ForegroundApp
	fgApp.name = focused.Title
	fgApp.id = focused.Pid

	return fgApp
}

// Local Variables:
// tab-width: 4
// End:
