package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		// Helper: find collection by name, create if missing
		newIfMissing := func(name string, setup func(*core.Collection) error) (*core.Collection, error) {
			col, err := app.FindCollectionByNameOrId(name)
			if err == nil {
				return col, nil // already exists
			}
			col = core.NewBaseCollection(name)
			if err := setup(col); err != nil {
				return nil, err
			}
			return col, app.Save(col)
		}

		// --- curriculum ---
		curriculumCol, err := newIfMissing("curriculum", func(c *core.Collection) error {
			c.Fields.Add(&core.TextField{Name: "title", Required: true})
			c.Fields.Add(&core.TextField{Name: "code"})
			c.Fields.Add(&core.URLField{Name: "url"})
			c.Fields.Add(&core.SelectField{Name: "type", Values: []string{"BA", "MA", "custom"}})
			c.Fields.Add(&core.TextField{Name: "description"})
			c.Fields.Add(&core.SelectField{Name: "status", Values: []string{"interested", "none", "trying", "ongoing", "dropped", "completed"}})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- course ---
		courseCol, err := newIfMissing("course", func(c *core.Collection) error {
			c.Fields.Add(&core.TextField{Name: "name", Required: true})
			c.Fields.Add(&core.TextField{Name: "title", Required: true})
			c.Fields.Add(&core.RelationField{Name: "curriculum", CollectionId: curriculumCol.Id, Required: false})
			c.Fields.Add(&core.TextField{Name: "institute", Required: true})
			c.Fields.Add(&core.TextField{Name: "professors", Required: true})
			c.Fields.Add(&core.TextField{Name: "code", Required: true})
			c.Fields.Add(&core.TextField{Name: "number", Required: true})
			c.Fields.Add(&core.SelectField{Name: "type", Values: []string{"VO", "UE", "VU", "KU", "LU", "PR"}})
			c.Fields.Add(&core.NumberField{Name: "ects"})
			c.Fields.Add(&core.NumberField{Name: "sws"})
			c.Fields.Add(&core.NumberField{Name: "difficulty_rating"})
			c.Fields.Add(&core.SelectField{Name: "status", Values: []string{"done", "failed", "planning", "preparing", "dropped"}})
			c.Fields.Add(&core.NumberField{Name: "semester_number"})
			c.Fields.Add(&core.SelectField{Name: "semester_season", Values: []string{"SS", "WS"}})
			c.Fields.Add(&core.URLField{Name: "url", Required: true})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- document ---
		documentCol, err := newIfMissing("document", func(c *core.Collection) error {
			c.Fields.Add(&core.URLField{Name: "url", Required: true})
			c.Fields.Add(&core.TextField{Name: "title", Required: true})
			c.Fields.Add(&core.NumberField{Name: "size", Required: true})
			c.Fields.Add(&core.TextField{Name: "description", Required: true})
			c.Fields.Add(&core.FileField{Name: "content", Required: true})
			c.Fields.Add(&core.RelationField{Name: "course", CollectionId: courseCol.Id, Required: true})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- chapter ---
		chapterCol, err := newIfMissing("chapter", func(c *core.Collection) error {
			c.Fields.Add(&core.RelationField{Name: "course", CollectionId: courseCol.Id, Required: true})
			c.Fields.Add(&core.NumberField{Name: "level", Required: true})
			c.Fields.Add(&core.TextField{Name: "number", Required: true})
			c.Fields.Add(&core.TextField{Name: "code", Required: true})
			c.Fields.Add(&core.NumberField{Name: "index", Required: true})
			c.Fields.Add(&core.TextField{Name: "title", Required: true})
			c.Fields.Add(&core.SelectField{Name: "importance", Values: []string{"Hoch", "Mittel", "Niedrig"}})
			c.Fields.Add(&core.NumberField{Name: "confidence", Required: true})
			c.Fields.Add(&core.RelationField{Name: "document", CollectionId: documentCol.Id, Required: false})
			c.Fields.Add(&core.NumberField{Name: "relevance", Required: true})
			c.Fields.Add(&core.TextField{Name: "document_position", Required: true})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}
		// self-referential parent field (chapter can belong to another chapter)
		chapterCol.Fields.Add(&core.RelationField{Name: "parent", CollectionId: chapterCol.Id, Required: false})
		if err := app.Save(chapterCol); err != nil {
			return err
		}

		// --- exam_date ---
		_, err = newIfMissing("exam_date", func(c *core.Collection) error {
			c.Fields.Add(&core.RelationField{Name: "course", CollectionId: courseCol.Id, Required: true})
			c.Fields.Add(&core.DateField{Name: "start_date", Required: true})
			c.Fields.Add(&core.DateField{Name: "end_date", Required: true})
			c.Fields.Add(&core.DateField{Name: "register_before", Required: false})
			c.Fields.Add(&core.DateField{Name: "drop_before", Required: false})
			c.Fields.Add(&core.TextField{Name: "location", Required: true})
			c.Fields.Add(&core.TextField{Name: "details", Required: true})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- requirement ---
		_, err = newIfMissing("requirement", func(c *core.Collection) error {
			c.Fields.Add(&core.RelationField{Name: "course", CollectionId: courseCol.Id, Required: true})
			c.Fields.Add(&core.RelationField{Name: "requirement", CollectionId: courseCol.Id, Required: true})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- preparation ---
		preparationCol, err := newIfMissing("preparation", func(c *core.Collection) error {
			c.Fields.Add(&core.RelationField{Name: "course", CollectionId: courseCol.Id, Required: true})
			c.Fields.Add(&core.DateField{Name: "exam_date", Required: false})
			c.Fields.Add(&core.NumberField{Name: "safety_factor", Required: true})
			c.Fields.Add(&core.NumberField{Name: "total_hours", Required: true})
			c.Fields.Add(&core.NumberField{Name: "study_weeks", Required: true})
			c.Fields.Add(&core.DateField{Name: "study_start", Required: false})
			c.Fields.Add(&core.NumberField{Name: "hours_per_day", Required: true})
			c.Fields.Add(&core.NumberField{Name: "days_per_week", Required: true})
			c.Fields.Add(&core.SelectField{Name: "status", Values: []string{"geplant", "laufend", "bestanden", "abgebrochen"}})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- checkpoint ---
		_, err = newIfMissing("checkpoint", func(c *core.Collection) error {
			c.Fields.Add(&core.RelationField{Name: "preparation", CollectionId: preparationCol.Id, Required: true})
			c.Fields.Add(&core.NumberField{Name: "target_percent", Required: true})
			c.Fields.Add(&core.DateField{Name: "datum", Required: true})
			c.Fields.Add(&core.BoolField{Name: "achieved", Required: true})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- review ---
		_, err = newIfMissing("review", func(c *core.Collection) error {
			c.Fields.Add(&core.RelationField{Name: "chapter", CollectionId: chapterCol.Id, Required: true})
			c.Fields.Add(&core.NumberField{Name: "number", Required: true})
			c.Fields.Add(&core.DateField{Name: "date", Required: false})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- session ---
		_, err = newIfMissing("session", func(c *core.Collection) error {
			c.Fields.Add(&core.RelationField{Name: "chapter", CollectionId: chapterCol.Id, Required: true})
			c.Fields.Add(&core.DateField{Name: "start_date", Required: true})
			c.Fields.Add(&core.DateField{Name: "end_date", Required: true})
			c.Fields.Add(&core.NumberField{Name: "hours", Required: true})
			c.Fields.Add(&core.TextField{Name: "note", Required: true})
			c.Fields.Add(&core.NumberField{Name: "rating", Required: true})
			c.Fields.Add(&core.SelectField{Name: "work_type", Values: []string{"reading_script", "past_papers", "reading_summary", "writing_summary", "chatting_llm", "exercise_calc", "reading_book", "flashcards", "teaching"}})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- event ---
		_, err = newIfMissing("event", func(c *core.Collection) error {
			c.Fields.Add(&core.DateField{Name: "start_date", Required: true})
			c.Fields.Add(&core.DateField{Name: "end_date", Required: true})
			c.Fields.Add(&core.TextField{Name: "description", Required: true})
			c.Fields.Add(&core.TextField{Name: "title", Required: true})
			c.Fields.Add(&core.SelectField{Name: "status", Values: []string{"planned", "ongoing", "completed", "cancelled"}})
			c.Fields.Add(&core.TextField{Name: "source", Required: true})
			c.Fields.Add(&core.URLField{Name: "url"})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- rotation_slot ---
		_, err = newIfMissing("rotation_slot", func(c *core.Collection) error {
			c.Fields.Add(&core.DateField{Name: "datum", Required: true})
			c.Fields.Add(&core.NumberField{Name: "slot", Required: true})
			c.Fields.Add(&core.RelationField{Name: "course", CollectionId: courseCol.Id, Required: false})
			c.Fields.Add(&core.BoolField{Name: "gesperrt", Required: true})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// --- constant ---
		constantCol, err := newIfMissing("constant", func(c *core.Collection) error {
			c.Fields.Add(&core.TextField{Name: "key", Required: true})
			c.Fields.Add(&core.NumberField{Name: "wert", Required: true})
			c.Fields.Add(&core.BoolField{Name: "deleted"})
			c.Fields.Add(&core.TextField{Name: "source"})
			return nil
		})
		if err != nil {
			return err
		}

		// seed default constants ---
		defaults := []struct{ key, wert string }{
			{key: "ects_stunden", wert: "25"},
			{key: "semesterwochen", wert: "15"},
			{key: "stunden_pro_sst", wert: "1"},
			{key: "lerntage_pro_woche", wert: "5"},
			{key: "stunden_pro_lerntag", wert: "4"},
		}
		for _, d := range defaults {
			rec := core.NewRecord(constantCol)
			rec.Set("key", d.key)
			rec.Set("wert", d.wert)
			if err := app.Save(rec); err != nil {
				return err
			}
		}

		// Set collection access rules — allow all authenticated users full access
		ruleCollections := []string{
			"curriculum", "course", "document", "chapter", "exam_date",
			"requirement", "preparation", "checkpoint", "review", "session",
			"event", "rotation_slot", "constant",
		}
		authRule := "@request.auth.id != \"\""
		for _, name := range ruleCollections {
			col, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				continue
			}
			col.ListRule = &authRule
			col.ViewRule = &authRule
			col.CreateRule = &authRule
			col.UpdateRule = &authRule
			col.DeleteRule = &authRule
			if err := app.Save(col); err != nil {
				return err
			}
		}

		return nil
	}, func(app core.App) error {
		// down migration — drop all tables in reverse order
		collections := []string{
			"flashcard_action", "flashcard", "event", "session", "rotation_slot",
			"constant", "review", "checkpoint", "preparation", "chapter",
			"exam_date", "requirement", "curriculum",
		}
		for _, name := range collections {
			col, err := app.FindCollectionByNameOrId(name)
			if err == nil {
				if err := app.Delete(col); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
