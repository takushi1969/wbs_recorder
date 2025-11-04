//go:build windows
package main

func getForegroundApp() ForegroundApp {
	var fgApp ForegroundApp
	fgApp.name = "dummy"
	fgApp.id = 12345

	return fgApp
}
