package main

import (
	_ "embed"
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"

	"tierlist-app/storage"
	"tierlist-app/ui"
)

var iconData []byte

func main() {
	myApp := app.NewWithID("com.kolpa40k.tierlist")

	app.SetMetadata(fyne.AppMetadata{
		Name:    "Tierlister",
		Version: "2.0.1",
		ID:      "com.kolpa40k.tierlist",
	})

	appIcon := fyne.NewStaticResource("icon.png", iconData)
	myApp.SetIcon(appIcon)

	settings, err := storage.LoadSettings()
	if err != nil {
		log.Printf("не удалось загрузить настройки: %v", err)
	}
	if settings == nil || settings.ThemeName == "" {
		settings = &storage.Settings{ThemeName: "Классическая"}
	}
	ui.ApplyPreset(myApp, settings.ThemeName)

	myWindow := myApp.NewWindow("Tier List Maker")
	myWindow.SetIcon(appIcon)
	myWindow.Resize(fyne.NewSize(900, 600))

	categories, loadErr := storage.LoadCategories()
	if loadErr != nil {
		log.Printf("не удалось загрузить категории: %v", loadErr)
	}

	if loadErr == nil && len(categories) > 0 {
		changed, migErr := storage.MigrateAllImages(categories)
		if migErr != nil {
			log.Printf("ошибка миграции картинок: %v", migErr)
		} else if changed {
			if err := storage.SaveCategories(categories); err != nil {
				log.Printf("не удалось сохранить после миграции: %v", err)
			} else {
				log.Printf("миграция картинок выполнена, пути обновлены")
			}
		}
	}

	myWindow.SetContent(ui.NewHomeScreen(myWindow, categories))

	if loadErr != nil {
		myApp.Lifecycle().SetOnStarted(func() {
			dialog.ShowError(
				fmt.Errorf(
					"Не удалось загрузить сохранённые категории.\n"+
						"Приложение запущено с пустым списком.\n\n%v",
					loadErr,
				),
				myWindow,
			)
		})
	}

	myWindow.ShowAndRun()
	myWindow.SetIcon(appIcon)
	myApp.Run()
}
