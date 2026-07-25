package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// assets 会在打包时嵌入 frontend/dist，最终 Windows 用户不需要单独拷贝前端文件。
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "研发工时自动化工具",
		Width:     1280,
		Height:    820,
		MinWidth:  960,
		MinHeight: 700,
		// 使用无边框窗口，由前端自绘最小化、最大化和关闭按钮，保证 Windows 版入口清晰一致。
		Frameless: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 248, G: 250, B: 252, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
