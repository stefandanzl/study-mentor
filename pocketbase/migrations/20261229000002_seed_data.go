package migrations

import (
	"fmt"
	"time"

	dbx "ganigeorgiev.com/pocketbase/dbx"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

// Seeds hardcoded demo data into every collection with appropriate sample records.
// Idempotent: skips collections that already have records.
func init() {
	m.Register(func(app core.App) error {
		now := time.Now().UTC()
		nowYr := now.Year()

		// --- 1. Seed constants ---
		colConst, err := app.FindCollectionByNameOrId("constant")
		if err != nil {
			return fmt.Errorf("constant collection not found: %w", err)
		}
		totalCnt, _ := app.CountRecords(colConst, dbx.NewExp("1=1"))
		if totalCnt == 0 {
			defaults := []struct{ key, wert string }{
				{key: "ects_stunden", wert: "25"},
				{key: "semesterwochen", wert: "15"},
				{key: "stunden_pro_sst", wert: "1"},
				{key: "lerntage_pro_woche", wert: "5"},
				{key: "stunden_pro_lerntag", wert: "4"},
			}
			for _, d := range defaults {
				rec := core.NewRecord(colConst)
				rec.Set("key", d.key)
				rec.Set("wert", d.wert)
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed constant %s: %w", d.key, err)
				}
			}
			fmt.Println("✅ seeded", len(defaults), "constant(s)")
		}

		// --- 2. Seed curriculum ---
		colCur, err := app.FindCollectionByNameOrId("curriculum")
		if err != nil {
			return fmt.Errorf("curriculum collection not found: %w", err)
		}
		totalCur, _ := app.CountRecords(colCur, dbx.NewExp("1=1"))
		if totalCur == 0 {
			curricula := []struct {
				title, code, url, desc, status, typ string
			}{
				{title: "Informatik", code: "INF-101", url: "https://example.com/cur/inf", desc: "Informatik Grundlagen", status: "ongoing", typ: "BA"},
				{title: "Mathematik", code: "MAT-202", url: "https://example.com/cur/mat", desc: "Mathematik für Informatik", status: "interested", typ: "MA"},
				{title: "Physik", code: "PHY-303", url: "https://example.com/cur/phy", desc: "Physik für Informatik", status: "trying", typ: "custom"},
			}
			for _, c := range curricula {
				rec := core.NewRecord(colCur)
				rec.Set("title", c.title)
				rec.Set("code", c.code)
				rec.Set("url", c.url)
				rec.Set("description", c.desc)
				rec.Set("status", c.status)
				rec.Set("type", c.typ)
				rec.Set("deleted", false)
				rec.Set("source", "seed")
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed curriculum %s: %w", c.title, err)
				}
			}
			fmt.Println("✅ seeded", len(curricula), "curriculum(s)")
		}

		// --- 3. Seed courses ---
		colCourse, err := app.FindCollectionByNameOrId("course")
		if err != nil {
			return fmt.Errorf("course collection not found: %w", err)
		}
		totalCourse, _ := app.CountRecords(colCourse, dbx.NewExp("1=1"))
		if totalCourse == 0 {
			courses := []struct {
				name, title, institute, professors, code, number, typ, semester_season, url string
				ects, sws, difficulty_rating                                                float64
				semester_number                                                             int
				status                                                                      string
			}{
				{
					name: "Software Architecture", title: "Software Architecture Seminar",
					institute: "TU Berlin", professors: "Prof. Mustermann", code: "SWE-101", number: "1",
					typ: "VO", semester_season: "SS", url: "https://example.com/course/swe",
					ects: 6.0, sws: 3.0, difficulty_rating: 4,
					semester_number: 1, status: "planning",
				},
				{
					name: "Databases", title: "Database Systems",
					institute: "University Hagen", professors: "Prof. Weber", code: "DB-202", number: "2",
					typ: "VU", semester_season: "WS", url: "https://example.com/course/db",
					ects: 7.5, sws: 4.0, difficulty_rating: 2,
					semester_number: 3, status: "preparing",
				},
				{
					name: "Algorithms", title: "Algorithmic Thinking",
					institute: "TU Dresden", professors: "Prof. Müller", code: "ALG-303", number: "3",
					typ: "VU", semester_season: "SS", url: "https://example.com/course/alg",
					ects: 5.0, sws: 2.5, difficulty_rating: 1,
					semester_number: 2, status: "done",
				},
			}
			courseIds := []string{}
			for _, c := range courses {
				rec := core.NewRecord(colCourse)
				rec.Set("name", c.name)
				rec.Set("title", c.title)
				rec.Set("institute", c.institute)
				rec.Set("professors", c.professors)
				rec.Set("code", c.code)
				rec.Set("number", c.number)
				rec.Set("ects", c.ects)
				rec.Set("sws", c.sws)
				rec.Set("difficulty_rating", c.difficulty_rating)
				rec.Set("status", c.status)
				rec.Set("type", c.typ)
				rec.Set("semester_number", c.semester_number)
				rec.Set("semester_season", c.semester_season)
				rec.Set("url", c.url)
				rec.Set("deleted", false)
				rec.Set("source", "seed")
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed course %s: %w", c.name, err)
				}
				courseIds = append(courseIds, rec.Id)
			}
			fmt.Println("✅ seeded", len(courseIds), "course(s)")

			// --- 5. Seed exam_dates linked to courses ---
			colExam, err := app.FindCollectionByNameOrId("exam_date")
			if err != nil {
				return fmt.Errorf("exam_date collection not found: %w", err)
			}
			totalExam, _ := app.CountRecords(colExam, dbx.NewExp("1=1"))
			if totalExam == 0 && len(courseIds) > 0 {
				examCount := 0
				for i, courseId := range courseIds {
					rec := core.NewRecord(colExam)
					rec.Set("course", courseId)
					rec.Set("start_date", fmt.Sprintf("%d-05-%02d", nowYr, 15+i%15))
					rec.Set("end_date", fmt.Sprintf("%d-05-%02d", nowYr, 20+i%15))
					rec.Set("register_before", fmt.Sprintf("%d-04-01", nowYr))
					rec.Set("drop_before", fmt.Sprintf("%d-05-01", nowYr))
					rec.Set("location", fmt.Sprintf("University, Room %d", i+1))
					rec.Set("details", fmt.Sprintf("Exam %d", i+1))
					rec.Set("deleted", false)
					rec.Set("source", "seed")
					if err := app.Save(rec); err != nil {
						return fmt.Errorf("failed to seed exam_date: %w", err)
					}
					examCount++
				}
				fmt.Println("✅ seeded", examCount, "exam_date(s)")
			}

			// --- 6. Seed requirements (circular prerequisite chain) ---
			colReq, err := app.FindCollectionByNameOrId("requirement")
			if err != nil {
				return fmt.Errorf("requirement collection not found: %w", err)
			}
			totalReq, _ := app.CountRecords(colReq, dbx.NewExp("1=1"))
			if totalReq == 0 && len(courseIds) > 0 {
				reqCount := 0
				for i, courseId := range courseIds {
					nextIdx := (i + 1) % len(courseIds)
					rec := core.NewRecord(colReq)
					rec.Set("course", courseId)
					rec.Set("requirement", courseIds[nextIdx])
					rec.Set("deleted", false)
					rec.Set("source", "seed")
					if err := app.Save(rec); err != nil {
						return fmt.Errorf("failed to seed requirement: %w", err)
					}
					reqCount++
				}
				fmt.Println("✅ seeded", reqCount, "requirement(s)")
			}

			// --- 7. Seed preparations linked to courses ---
			colPrep, err := app.FindCollectionByNameOrId("preparation")
			if err != nil {
				return fmt.Errorf("preparation collection not found: %w", err)
			}
			totalPrep, _ := app.CountRecords(colPrep, dbx.NewExp("1=1"))
			if totalPrep == 0 && len(courseIds) > 0 {
				prepStatuses := []string{"geplant", "laufend", "bestanden"}
				prepCount := 0
				for i, courseId := range courseIds {
					rec := core.NewRecord(colPrep)
					rec.Set("course", courseId)
					rec.Set("exam_date", now.AddDate(0, 0, i%20+15).Format("2006-01-02"))
					rec.Set("safety_factor", 1.2+float64(i%3)*0.1)
					rec.Set("hours_per_day", 4+i%3)
					rec.Set("days_per_week", 5-i%2)
					rec.Set("status", prepStatuses[i%3])
					rec.Set("total_hours", 100)
					rec.Set("study_weeks", 4)
					rec.Set("study_start", fmt.Sprintf("%d-04-01", nowYr))
					rec.Set("deleted", false)
					rec.Set("source", "seed")
					if err := app.Save(rec); err != nil {
						return fmt.Errorf("failed to seed preparation: %w", err)
					}
					prepCount++
				}
				fmt.Println("✅ seeded", prepCount, "preparation(s)")
			}
		}

		// --- 8. Seed events ---
		colEvt, err := app.FindCollectionByNameOrId("event")
		if err != nil {
			return fmt.Errorf("event collection not found: %w", err)
		}
		totalEvt, _ := app.CountRecords(colEvt, dbx.NewExp("1=1"))
		if totalEvt == 0 {
			eventDates := []string{
				now.Format("2006-01-02"),
				now.AddDate(0, 0, 7).Format("2006-01-02"),
				now.AddDate(0, 0, 14).Format("2006-01-02"),
				now.AddDate(0, 0, 21).Format("2006-01-02"),
			}
			evCount := 0
			for _, d := range eventDates {
				rec := core.NewRecord(colEvt)
				rec.Set("start_date", d)
				rec.Set("end_date", d)
				rec.Set("description", fmt.Sprintf("Event on %s", d))
				rec.Set("title", fmt.Sprintf("Event %s", d[8:]))
				rec.Set("status", "planned")
				rec.Set("url", fmt.Sprintf("https://example.com/events/%s", d))
				rec.Set("deleted", false)
				rec.Set("source", "seed")
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed event: %w", err)
				}
				evCount++
			}
			fmt.Println("✅ seeded", evCount, "event(s)")
		}

		// --- 6. Seed chapters (independent of course seeding) ---
		colChap, err := app.FindCollectionByNameOrId("chapter")
		if err != nil {
			return fmt.Errorf("chapter collection not found: %w", err)
		}
		totalChap, _ := app.CountRecords(colChap, dbx.NewExp("1=1"))
		if totalChap == 0 {
			// Fetch existing courses to relate chapters to
			courses, err := app.FindAllRecords("course", dbx.NewExp("1=1"))
			if err != nil {
				return fmt.Errorf("failed to find courses: %w", err)
			}
			chapCount := 0
			for i, course := range courses {
				rec := core.NewRecord(colChap)
				rec.Set("course", course.Id)
				rec.Set("level", i%2+1)
				rec.Set("index", i%3+1)
				rec.Set("relevance", 3)
				rec.Set("number", fmt.Sprintf("%d.1", i+1))
				rec.Set("title", fmt.Sprintf("Chapter %d.1: Basics", i+1))
				rec.Set("code", fmt.Sprintf("CH-%03d", i+1))
				rec.Set("document_position", fmt.Sprintf("pos-%d", i+1))
				rec.Set("importance", []string{"Hoch", "Mittel", "Niedrig"}[i%3])
				rec.Set("confidence", 3)
				rec.Set("deleted", false)
				rec.Set("source", "seed")
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed chapter: %w", err)
				}
				chapCount++
			}
			fmt.Println("✅ seeded", chapCount, "chapter(s)")
		}

		// --- 9. Seed documents ---
		colDoc, err := app.FindCollectionByNameOrId("document")
		if err != nil {
			return fmt.Errorf("document collection not found: %w", err)
		}
		totalDoc, _ := app.CountRecords(colDoc, dbx.NewExp("1=1"))
		if totalDoc == 0 {
			// Fetch existing courses to relate documents to
			courses, err := app.FindAllRecords("course", dbx.NewExp("1=1"))
			if err != nil {
				return fmt.Errorf("failed to find courses: %w", err)
			}
			docs := []struct {
				title, description, url string
				size                    int
			}{
				{title: "Syllabus", description: "Course syllabus document", url: "https://example.com/docs/syllabus.pdf", size: 1024},
				{title: "Reading List", description: "Recommended reading list", url: "https://example.com/docs/reading-list.pdf", size: 512},
			}
			docCount := 0
			for i, d := range docs {
				rec := core.NewRecord(colDoc)
				if len(courses) > 0 {
					rec.Set("course", courses[i%len(courses)].Id)
				}
				rec.Set("title", d.title)
				rec.Set("description", d.description)
				rec.Set("url", d.url)
				rec.Set("size", d.size)
				f, err := filesystem.NewFileFromBytes([]byte(d.description), fmt.Sprintf("%s.txt", d.title))
				if err != nil {
					return fmt.Errorf("failed to create document file: %w", err)
				}
				rec.Set("content", f)
				rec.Set("deleted", false)
				rec.Set("source", "seed")
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed document: %w", err)
				}
				docCount++
			}
			fmt.Println("✅ seeded", docCount, "document(s)")
		}

		// --- 10. Seed review ---
		colRev, err := app.FindCollectionByNameOrId("review")
		if err != nil {
			return fmt.Errorf("review collection not found: %w", err)
		}
		totalRev, _ := app.CountRecords(colRev, dbx.NewExp("1=1"))
		if totalRev == 0 {
			// Fetch chapters for the required relation
			chapters, err := app.FindAllRecords("chapter", dbx.NewExp("1=1"))
			if err != nil {
				return fmt.Errorf("failed to find chapters: %w", err)
			}
			reviews := []struct {
				number int
				date   string
			}{
				{number: 1, date: now.AddDate(0, 0, 15).Format("2006-01-02")},
				{number: 2, date: now.AddDate(0, 0, 45).Format("2006-01-02")},
			}
			revCount := 0
			for i, r := range reviews {
				rec := core.NewRecord(colRev)
				if len(chapters) > 0 {
					rec.Set("chapter", chapters[i%len(chapters)].Id)
				}
				rec.Set("number", r.number)
				rec.Set("date", r.date)
				rec.Set("deleted", false)
				rec.Set("source", "seed")
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed review: %w", err)
				}
				revCount++
			}
			fmt.Println("✅ seeded", revCount, "review(s)")
		}

		// --- 11. Seed sessions ---
		colSess, err := app.FindCollectionByNameOrId("session")
		if err != nil {
			return fmt.Errorf("session collection not found: %w", err)
		}
		totalSess, _ := app.CountRecords(colSess, dbx.NewExp("1=1"))
		if totalSess == 0 {
			// Fetch seeded chapter IDs so sessions can reference a real chapter
			var chapterIDs []string
			chapters, _ := app.FindAllRecords("chapter", dbx.NewExp("1=1"))
			for _, ch := range chapters {
				chapterIDs = append(chapterIDs, ch.Id)
			}

			sessionDates := []struct {
				start, end string
				hours      int
				note       string
				rating     int
				work_type  string
			}{
				{start: now.AddDate(0, 0, 1).Format("2006-01-02"), end: now.AddDate(0, 0, 7).Format("2006-01-02"), hours: 10, note: "Intro session", rating: 5, work_type: "reading_script"},
				{start: now.AddDate(0, 0, 8).Format("2006-01-02"), end: now.AddDate(0, 0, 14).Format("2006-01-02"), hours: 8, note: "Basics review", rating: 4, work_type: "past_papers"},
				{start: now.AddDate(0, 0, 15).Format("2006-01-02"), end: now.AddDate(0, 0, 21).Format("2006-01-02"), hours: 6, note: "Exam prep", rating: 5, work_type: "exercise_calc"},
			}
			sessCount := 0
			for _, s := range sessionDates {
				rec := core.NewRecord(colSess)
				chapterRef := ""
				if len(chapterIDs) > 0 {
					chapterRef = chapterIDs[0]
				}
				rec.Set("chapter", chapterRef)
				rec.Set("start_date", s.start)
				rec.Set("end_date", s.end)
				rec.Set("hours", s.hours)
				rec.Set("note", s.note)
				rec.Set("rating", s.rating)
				rec.Set("work_type", s.work_type)
				rec.Set("deleted", false)
				rec.Set("source", "seed")
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed session: %w", err)
				}
				sessCount++
			}
			fmt.Println("✅ seeded", sessCount, "session(s)")
		}

		// --- 10. Seed rotation_slots ---
		colRot, err := app.FindCollectionByNameOrId("rotation_slot")
		if err != nil {
			return fmt.Errorf("rotation_slot collection not found: %w", err)
		}
		totalRot, _ := app.CountRecords(colRot, dbx.NewExp("1=1"))
		if totalRot == 0 {
			rotationSlots := []struct {
				datum    string
				slot     int
				courseId string
				gesperrt bool
			}{
				{datum: now.AddDate(0, 0, 1).Format("2006-01-02"), slot: 1, courseId: "", gesperrt: true},
				{datum: now.AddDate(0, 0, 8).Format("2006-01-02"), slot: 2, courseId: "", gesperrt: true},
				{datum: now.AddDate(0, 0, 15).Format("2006-01-02"), slot: 1, courseId: "", gesperrt: true},
			}
			rotCount := 0
			for _, r := range rotationSlots {
				rec := core.NewRecord(colRot)
				rec.Set("datum", r.datum)
				rec.Set("slot", r.slot)
				rec.Set("course", r.courseId)
				rec.Set("gesperrt", r.gesperrt)
				rec.Set("deleted", false)
				rec.Set("source", "seed")
				if err := app.Save(rec); err != nil {
					return fmt.Errorf("failed to seed rotation_slot: %w", err)
				}
				rotCount++
			}
			fmt.Println("✅ seeded", rotCount, "rotation_slot(s)")
		}

		// --- Seed default user ---
		usersCol, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return fmt.Errorf("users collection not found: %w", err)
		}
		totalUsers, _ := app.CountRecords(usersCol, dbx.NewExp("1=1"))
		if totalUsers == 0 {
			rec := core.NewRecord(usersCol)
			rec.Set("email", "user@example.com")
			rec.Set("password", "1234567890")
			rec.Set("emailVisibility", false)
			rec.Set("deleted", false)
			rec.Set("source", "seed")
			if err := app.Save(rec); err != nil {
				return fmt.Errorf("failed to seed user: %w", err)
			}
			fmt.Println("✅ seeded default user")
		}

		fmt.Println("\n🌱 All hardcoded seed data completed!")
		return nil
	}, func(app core.App) error {
		// Down-migration: drop all seeded collections
		collections := []string{
			"flashcard_action", "flashcard", "event", "session", "rotation_slot",
			"constant", "review", "checkpoint", "preparation", "chapter", "document",
			"exam_date", "requirement", "curriculum",
		}
		for _, name := range collections {
			col, err := app.FindCollectionByNameOrId(name)
			if err == nil {
				if err := app.Delete(col); err != nil {
					fmt.Printf("⚠️ failed to delete collection %s: %v\n", name, err)
				} else {
					fmt.Println("🗑️ cleared collection:", name)
				}
			}
		}
		return nil
	})
}
