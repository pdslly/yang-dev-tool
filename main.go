package main

import (
	"embed"
	"log"

	"devbox/backend/converter"
	"devbox/backend/encoding"
	"devbox/backend/file"
	"devbox/backend/formatter"
	"devbox/backend/generator"
	"devbox/backend/logger"
	"devbox/backend/network"
	"devbox/backend/storage"
	"devbox/backend/system"
	"devbox/backend/timeutil"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	logSvc, err := logger.NewService()
	if err == nil {
		defer logSvc.Close()
	}

	app := NewApp()

	storageSvc, err := storage.NewService()
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}

	jsonSvc := formatter.NewJSONService()
	encodingSvc := encoding.NewEncodingService()
	generatorSvc := generator.NewGeneratorService()
	timeSvc := timeutil.NewTimeService()
	systemSvc := system.NewSystemService()
	converterSvc := converter.NewConverterService()
	networkSvc := network.NewNetworkService()
	fileSvc := file.NewFileService()

	err = wails.Run(&options.App{
		Title:     "阳哥开发工具箱",
		Width:     1240,
		Height:    820,
		MinWidth:  900,
		MinHeight: 620,
		Frameless: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 37, G: 37, B: 37, A: 255},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
			storageSvc,
			jsonSvc,
			encodingSvc,
			generatorSvc,
			timeSvc,
			systemSvc,
			converterSvc,
			networkSvc,
			fileSvc,
			logSvc,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			Theme:                windows.Dark,
		},
	})

	if err != nil {
		log.Fatalf("application error: %v", err)
	}
}
