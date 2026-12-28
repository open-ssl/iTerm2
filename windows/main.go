package main

import (
	"embed"
	"encoding/json"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

// icon is the window / taskbar icon (Wails falls back to it when the exe has no icon resource).
//
//go:embed icon.png
var icon []byte

func main() {
	var app *application.App
	emit := func(name string, data any) {
		b, err := json.Marshal(data)
		if err != nil {
			return
		}
		app.Event.Emit(name, json.RawMessage(b))
	}
	term := newTerminal(emit)
	app = application.New(application.Options{
		Name:     "iTerm2",
		Icon:     icon,
		Services: []application.Service{application.NewService(term)},
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "iTerm2", Width: 1100, Height: 700, MinWidth: 600, MinHeight: 400,
		BackgroundColour: application.NewRGB(0x1e, 0x1e, 0x1e), URL: "/",
	})
	app.OnShutdown(term.m.KillAll)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
