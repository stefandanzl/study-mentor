package hooks

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// RegisterStudyEndpoints registers custom API endpoints for study planning.
// These handle heavy processing: workload calculation, backward planning,
// and checkpoint generation.
func RegisterStudyEndpoints(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		g := se.Router.Group("/api/study")
		g.Bind(apis.RequireAuth())

		g.POST("/workload", calcWorkload)
		g.POST("/plan", backwardPlan)

		return se.Next()
	})
}

// calcWorkload computes the total study hours for a preparation using the
// formula: total_hours = ects * ects_stunden * safety_factor
func calcWorkload(e *core.RequestEvent) error {
	type req struct {
		Preparation string  `json:"preparation"`
		Ects        float64 `json:"ects"`
		Safety      float64 `json:"safety_factor"`
	}

	var data req
	if err := e.BindBody(&data); err != nil {
		return e.BadRequestError("Invalid request body", err)
	}

	if data.Ects <= 0 {
		return e.BadRequestError("ECTS must be > 0", nil)
	}
	if data.Safety <= 0 {
		return e.BadRequestError("Safety factor must be > 0", nil)
	}

	const ectsStunden = 25 // hours per ECTS (seed default)

	totalHours := data.Ects * ectsStunden * data.Safety

	if data.Preparation != "" {
		prep, err := e.App.FindRecordById("preparation", data.Preparation)
		if err != nil {
			return e.NotFoundError("Preparation not found", err)
		}
		prep.Set("total_hours", totalHours)
		if err := e.App.Save(prep); err != nil {
			return e.InternalServerError("Failed to save preparation", err)
		}
	}

	return e.JSON(http.StatusOK, map[string]any{
		"total_hours": totalHours,
	})
}

// backwardPlan plans study backward from the exam date:
// study_start = exam_date - study_weeks * 7 days
// study_weeks = total_hours / (days_per_week * hours_per_day)
func backwardPlan(e *core.RequestEvent) error {
	type req struct {
		Preparation string  `json:"preparation"`
		ExamDate    string  `json:"exam_date"`
		Ects        float64 `json:"ects"`
		Safety      float64 `json:"safety_factor"`
		HoursPerDay float64 `json:"hours_per_day"`
		DaysPerWeek float64 `json:"days_per_week"`
	}

	var data req
	if err := e.BindBody(&data); err != nil {
		return e.BadRequestError("Invalid request body", err)
	}

	exam, err := time.Parse(time.RFC3339, data.ExamDate)
	if err != nil {
		return e.BadRequestError("Invalid exam_date (use RFC3339)", err)
	}

	const ectsStunden = 25

	totalHours := data.Ects * ectsStunden * data.Safety

	hoursPerDay := data.HoursPerDay
	if hoursPerDay <= 0 {
		hoursPerDay = 4
	}
	daysPerWeek := data.DaysPerWeek
	if daysPerWeek <= 0 {
		daysPerWeek = 5
	}

	capacityPerWeek := daysPerWeek * hoursPerDay
	if capacityPerWeek <= 0 {
		return e.BadRequestError("Weekly study capacity must be > 0", nil)
	}

	studyWeeks := totalHours / capacityPerWeek

	studyStart := exam.Add(-time.Duration(studyWeeks*7*24) * time.Hour)

	type checkpoint struct {
		TargetPercent int       `json:"target_percent"`
		Datum         string    `json:"datum"`
	}

	percentages := []int{20, 40, 60, 80}
	checkpoints := make([]checkpoint, 0, len(percentages))
	for _, p := range percentages {
		d := studyStart.Add(time.Duration(float64(studyWeeks*7*24) * float64(p) / 100.0 * float64(time.Hour)))
		checkpoints = append(checkpoints, checkpoint{
			TargetPercent: p,
			Datum:         d.Format(time.RFC3339),
		})
	}

	if data.Preparation != "" {
		prep, err := e.App.FindRecordById("preparation", data.Preparation)
		if err != nil {
			return e.NotFoundError("Preparation not found", err)
		}
		prep.Set("total_hours", totalHours)
		prep.Set("study_weeks", strconv.FormatFloat(studyWeeks, 'f', 2, 64))
		prep.Set("study_start", studyStart.Format("2006-01-02"))
		prep.Set("hours_per_day", hoursPerDay)
		prep.Set("days_per_week", daysPerWeek)
		prep.Set("status", "laufend")
		if err := e.App.Save(prep); err != nil {
			return e.InternalServerError("Failed to save preparation", err)
		}

		// remove existing checkpoints and regenerate
		existing, err := e.App.FindRecordsByFilter("checkpoint", fmt.Sprintf("preparation = '%s'", data.Preparation), "", -1, 0)
		if err == nil {
			for _, rec := range existing {
				e.App.Delete(rec)
			}
		}
		checkpointCol, err := e.App.FindCollectionByNameOrId("checkpoint")
		if err != nil {
			return e.InternalServerError("Checkpoint collection not found", err)
		}
		for _, c := range checkpoints {
			rec := core.NewRecord(checkpointCol)
			rec.Set("preparation", data.Preparation)
			rec.Set("target_percent", c.TargetPercent)
			rec.Set("datum", c.Datum)
			rec.Set("achieved", false)
			if err := e.App.Save(rec); err != nil {
				return e.InternalServerError("Failed to create checkpoint", err)
			}
		}
	}

	return e.JSON(http.StatusOK, map[string]any{
		"total_hours":  totalHours,
		"study_weeks":  studyWeeks,
		"study_start":  studyStart.Format(time.RFC3339),
		"checkpoints":  checkpoints,
		"capacity_wk":  capacityPerWeek,
	})
}
