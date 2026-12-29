package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	// Docs https://pocketbase.io/docs/go-migrations/#initialize-default-application-settings
	m.Register(func(app core.App) error {
		settings := app.Settings()

		// for all available settings fields you could check
		// https://ganigeorgiev.com/pocketbase/pocketbase/files/core/settings_model.go?rev=refs/tags/v0.42.3
		settings.Meta.AppName = "github.com/stefandanzl/study-mentor"
		settings.Meta.AppURL = "http://localhost:8090"
		settings.Logs.MaxDays = 3
		settings.Logs.LogAuthId = true
		settings.Logs.LogIP = false

		superusers, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
		if err != nil {
			return err
		}

		record := core.NewRecord(superusers)

		// note: the values can be eventually loaded via os.Getenv(key)
		// or from a special local config file
		record.Set("email", "test@example.com")
		record.Set("password", "1234567890")

		if err := app.Save(record); err != nil {
			return err
		}

		return app.Save(settings)
	}, nil)
}
