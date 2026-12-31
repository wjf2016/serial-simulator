package main

import (
	_ "embed"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	appui "serial-simulator/internal/ui"
	"serial-simulator/internal/vcom"
)

//go:embed assets/tray-icon.png
var trayIcon []byte

func main() {
	mygo.App.SetName("串口设备模拟器")
	mygo.App.SetVersion("1.0.0")
	mygo.Theme.SetSource(mygo.ThemeLight)

	mygo.App.WhenReady(func() {
		app := appui.New(vcom.IsAdmin(), trayIcon)
		const (
			defaultWidth  = 1180
			defaultHeight = 820
			minWidth      = 960
			minHeight     = 700
		)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "串口设备模拟器",
			Width:           defaultWidth,
			Height:          defaultHeight,
			MinWidth:        minWidth,
			MinHeight:       minHeight,
			StateKey:        "main",
			BackgroundColor: "#F4F7FB",
			Content:         ui.View(app.View),
		})
		if !win.IsMaximized() && !win.IsFullScreen() {
			if b := win.Bounds(); b.Width < minWidth || b.Height < minHeight {
				b.Width = max(b.Width, minWidth)
				b.Height = max(b.Height, minHeight)
				win.SetBounds(b)
			}
		}
		app.Start(win)
	})
	mygo.App.Run()
}
