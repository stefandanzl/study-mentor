package migrations

import (
	dbx "ganigeorgiev.com/pocketbase/dbx"
	"fmt"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// calendar fields per CALENDAR.md spec:
// date_value TEXT (primary key, YYYY-MM-DD),
// year INTEGER, month INTEGER, day INTEGER, day_of_week INTEGER (1=Mon..7=Sun),
// is_weekend BOOLEAN, deleted BOOLEAN, source TEXT
//
// Dates are seeded with the recursive CTE approach from CALENDAR.md,
// covering from today forward 2 years (R7 calendar generation).

func init() {
	m.Register(func(app core.App) error {
		col, err := app.FindCollectionByNameOrId("calendar")
		if err != nil {
			col = core.NewBaseCollection("calendar")
			col.Fields.Add(&core.TextField{Name: "date_value", Required: true})
			col.Fields.Add(&core.NumberField{Name: "year", Required: true})
			col.Fields.Add(&core.NumberField{Name: "month", Required: true})
			col.Fields.Add(&core.NumberField{Name: "day", Required: true})
			col.Fields.Add(&core.NumberField{Name: "day_of_week", Required: true})
			col.Fields.Add(&core.BoolField{Name: "is_weekend"})
			col.Fields.Add(&core.BoolField{Name: "deleted"})
			col.Fields.Add(&core.TextField{Name: "source"})
			if err := app.Save(col); err != nil {
				return err
			}
		}

		// API rules: allow all authenticated users full access (same as other collections)
		calendarAuthRule := "@request.auth.id != \"\""
		col.ListRule = &calendarAuthRule
		col.ViewRule = &calendarAuthRule
		col.CreateRule = &calendarAuthRule
		col.UpdateRule = &calendarAuthRule
		col.DeleteRule = &calendarAuthRule
		if err := app.Save(col); err != nil {
			return err
		}

		// Seed calendar dates from today forward 2 years via recursive CTE
		now := time.Now().UTC()
		start := now.Format("2006-01-02")
		end := now.AddDate(2, 0, 0).Format("2006-01-02")

		_, err = app.DB().NewQuery(`
			WITH RECURSIVE dates(dt) AS (
				SELECT {:start}
				UNION ALL
				SELECT date(dt, '+1 day') FROM dates WHERE dt < {:end}
			)
			INSERT OR IGNORE INTO calendar (id, date_value, year, month, day, day_of_week, is_weekend, deleted, source)
			SELECT
				lower(hex(randomblob(7))),
				dt,
				CAST(strftime('%Y', dt) AS INTEGER),
				CAST(strftime('%m', dt) AS INTEGER),
				CAST(strftime('%d', dt) AS INTEGER),
				CASE WHEN strftime('%w', dt) = '0' THEN 7 ELSE CAST(strftime('%w', dt) AS INTEGER) END,
				CASE WHEN strftime('%w', dt) IN ('0', '6') THEN 1 ELSE 0 END,
				0,
				'system'
			FROM dates
		`).Bind(dbx.Params{"start": start, "end": end}).Execute()
		if err != nil {
			return fmt.Errorf("failed to seed calendar: %w", err)
		}
		return nil
	}, func(app core.App) error {
		col, err := app.FindCollectionByNameOrId("calendar")
		if err == nil {
			return app.Delete(col)
		}
		return nil
	})
}
