## Edit Mask Pattern

### Core Principle

One unified mask for **both creating and editing** any data entity (course, exam date, preparation, event, checkpoint, curriculum, chapter, session). The same fields are shown regardless of whether the entry is new or existing.

### Navigation Flow

1. **Overview list first** — every data level shows an overview table/list of all entries.
2. **Click on entry** — opens the edit view for that specific entry (e.g. click on a course → see all its fields and modify them).
3. **Add/Create button** — every list has an "Add" / "Create" / "New" button at the top of the list header that opens the same edit view, pre-filled with empty/default values.
4. **Delete** — not a list-level action; buried inside the edit mask as a "Delete" button that soft-deletes (`deleted = true`).

Alternative for actions: context menu on list rows offering Edit / Delete, if preferred over the header Add button + mask Delete button approach.

---

### Main Top-Level Tabs

Three main tabs for daily use:

- **Calendar** — future planning (immediate future + long-term). Daily use.
- **Sessions** — active work progress tracking, granular time bookkeeping per study session. Daily use.
- **Courses** — maintenance (curriculum, courses, exam dates). Not modified often; everything else is based on this data.

### Breadcrumbs

When drilling down into related entities, breadcrumbs show the hierarchy:

- Curriculum > Course > Exam Dates
- Curriculum > Course > Document > Chapter > Sessions
- Curriculum > Course > Preparation > Sessions

### Drill-Down Pattern

Each area follows the same hierarchy:

1. **Overview list** — all entries of that type
2. **Add button** (top of list header) → opens edit view with empty fields
3. **Click on entry** → opens edit view for that entry
4. **Edit mask** — all data fields + Save / Cancel buttons + Delete button
5. **Breadcrumbs** — show path back (e.g. Curriculum > Course > Exam Dates)

### Edit Mask Structure

Each edit view contains:
- All data fields of the entity (as defined in the schema)
- **Save** button — commits changes and returns to list view
- **Cancel** button — discards changes and returns to list view
- **Delete** button — soft-deletes the entry (sets `deleted = true`)

### Apply To

| Entity | List View | Edit Mask Fields |
|--------|-----------|------------------|
| Curriculum | All Curricula | Title, Code, URL, Type, Status, Description |
| Course | Course View | Name, Title, Curriculum, Institute, Professors, Code, Number, Type, ECTS, SWS, Difficulty, Status, Semester, Season, URL |
| Exam Date | Exam Dates | Course, Start date, End date, Register before, Drop before, Location, Details |
| Preparation | Preparations | Course, Exam date, Safety factor, Total hours, Study weeks, Study start, Hours/day, Days/week, Status |
| Event | Calendar / Events | Title, Start date/time, End date/time, Description, Status, URL, Source |
| Chapter | Chapters | Course, Level, Number, Code, Index, Title, Importance, Confidence, Document, Relevance |
| Session | Sessions | Chapter, Start date, End date, Hours, Note, Rating, Work type |
| Checkpoint | Checkpoints | Preparation, Target percent, Datum, Achieved |
| Rotation Slot | Rotation Slots | Datum, Slot, Course, Gesperrt |

### Session Tracking Mask (Daily Use)

The Sessions tab requires its own mask for granular time bookkeeping:

- Chapter (link to study chapter)
- Start date/time
- End date/time
- Hours (auto-calculated from start/end, editable)
- Note
- Rating (1-5)
- Work type (reading_script, past_papers, reading_summary, writing_summary, chatting_llm, exercise_calc, reading_book, flashcards, teaching)

### Things To Discuss

1. **Save vs. Auto-save** — recommended explicit Save/Cancel for academic data entry (deliberate, structured input).
2. **Context menu vs. header Add + mask Delete** — context menu offers Edit/Delete on row click; alternative is single Add button at top of list header with Delete buried in edit mask.
3. **Navigation after Save** — return to list view vs. stay on edit view.
4. **Validation** — server-side PocketBase rules vs. client-side validation before Save.
5. **Cancel confirmation** — warn if unsaved changes exist when navigating away?
6. **Breadcrumb depth** — how many levels deep before truncation or ellipsis?
7. **Sessions mask UI** — specific layout for granular time tracking and self-optimization review.
