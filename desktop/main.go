package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	service := &DesktopService{}
	app := application.New(application.Options{
		Name:        "WhatsFuwa",
		Description: "WhatsApp ringan di desktop",
		Services: []application.Service{
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "WhatsFuwa",
		Width:  1280,
		Height: 800,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(17, 27, 33),
		URL:              "/",
	})
	app.OnShutdown(func() {
		if err := service.Close(); err != nil {
			log.Printf("menutup sesi: %v", err)
		}
	})
	if err := service.Start(app); err != nil {
		log.Printf("memulai WhatsApp: %v", err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
