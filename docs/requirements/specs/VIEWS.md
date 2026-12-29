## Curriculum

### All Curricula

List of all curricula in the system with their basic metadata (title, code, status). Shows every curriculum ever created, including those that are no longer active.

### Current Curriculum

#### Current Curriculum Full

Displays the complete curriculum detail for the user's currently active curriculum. Includes all fields: title, code, description, type, status, and all associated courses with full information.

#### Current Curriculum Remaining

Lists the courses within the active curriculum that still need to be completed, filtered by status (not yet passed/attempted). Shows progress toward degree completion.

---

## Course View

### Basic Information

Displays general course information including:
- Course name and title
- Institute and professor information
- Course code and number
- Type (VO, UE, VU, KU, LU, PT)
- ECTS and SWS credits
- Difficulty rating (1-5)
- Status (geplant / laufend / bestanden / abgebrochen)
- Semester number and season (SS/WS)
- Curriculum association
- URL

### Exam Information

Free-form section for exam-related notes including:
- Types of help used during exams
- Tips from previous students
- Exam date overview (see Exam Dates subsection)
- Any additional exam-related information

### Exam Dates

Overview of all (or only remaining future) exam dates for that course.
- Users can add, edit, delete exam dates
- Each exam date includes: course reference, start date, end date, registration deadline, drop deadline, location, details
- Calendar integration: exam dates appear in the calendar view

---

## Calendar

### Table

Calendar displaying study-related events in table format:

- **Date**: Date indication (YYYY-MM-DD format)
- **Events**: Actual events imported from calendar sources like Google Calendar
- **Slots**: Determined by highest priority goal in a time era — urgency ranks high but also big workload. Each slot represents a focused study period.
- **Exams**: Exam dates associated with courses
- **Checkpoints**: Dedicated events that mark certain points in a study phase (0%, 25%, 50%, 75%, 100% of available study duration). Each has its own event with a reminder, showing how far along in study progress you should be at each stage.

#### Infinite scroll

Calendar loads data in 30-day windows. User can scroll to load more periods. Initial load shows current month plus 30 days forward.

#### Week

Regular 1 Week Calendar view like in Google Calendar. By scrolling, users skip into the next/previous week's view. Shows 7 days at a time with day headers.

#### Semester

Shows 15 weeks for current (or coming) semester, starting at its beginning and ending at the next semester's beginning. Displays the full semester duration with week-by-week breakdown.


#### Month View

Displays calendar for a specific month. User can select a month, and the calendar shows all days in that month with events/slots/checkpoints/exams.

### Edit masks

#### Course

Fields for creating/editing a course:
- Name
- Title
- Curriculum association
- Institute
- Professors
- Code
- Number
- Type (VO, UE, VU, KU, LU, PT)
- ECTS
- SWS
- Difficulty rating (1-5)
- Status (geplant / laufend / bestanden / abgebrochen)
- Semester number
- Season (SS/WS)
- URL

#### Event

Fields for creating/editing an event:
- Title
- Start date/time
- End date/time
- Description
- Status (planned / ongoing / completed / cancelled)
- URL (optional)
- Source (optional)

---

## Routing Map

Main top-level tabs and sub-routes (per EDIT_MASKS.md entity hierarchy):

| Tab | Slug | Purpose |
|-----|------|---------|
| Calendar | `/calendar` | Daily planning — events, slots, checkpoints, exams |
| Sessions | `/sessions` | Granular session time bookkeeping |
| Courses | `/courses` | Curriculum, courses, exam date maintenance |

### Calendar (`/calendar`)

| Route | View / Mask | Notes |
|-------|-------------|-------|
| `/calendar` | Calendar default view (opens the scroll table) | Opens the infinite-scroll table by default |
| `/calendar/scroll` | Calendar table (infinite scroll, 30-day windows) | Initial load shows current month + 30 days forward |
| `/calendar/week` | Week view (7 days, scroll to next/prev week) | Shows 7 days at a time with day headers |
| `/calendar/month` | Month view (`?month=YYYY-MM` selectable) | Displays all days in selected month |
| `/calendar/semester` | Semester view (15 weeks) | Full semester duration breakdown |
| `/calendar/events` | **Event list** (overview table) | Per edit-mask pattern: Add button → opens event mask |
| `/calendar/events/new` | **Event edit mask (empty)** | Fields: Title, Start date/time, End date/time, Description, Status, URL, Source |
| `/calendar/events/[id]` | **Event edit mask (edit)** | Same fields; inside mask: Save, Cancel, Delete (soft, `deleted=true`) |
| `/calendar/slots` | **Rotation Slot list** | Overview table |
| `/calendar/slots/new` | **Rotation Slot edit mask (empty)** | Fields: Datum, Slot, Course, Gesperrt |
| `/calendar/slots/[id]` | **Rotation Slot edit mask (edit)** | Same; soft-delete inside mask |
| `/calendar/exams` | **Exam Date list** (course-linked) | Same as existing `/exam_dates` route; per edit-mask pattern |
| `/calendar/exams/new` | **Exam Date edit mask (empty)** | Fields: Course, Start date, End date, Register before, Drop before, Location, Details |
| `/calendar/exams/[id]` | **Exam Date edit mask (edit)** | Same; soft-delete inside mask |
| `/calendar/checkpoints` | **Checkpoint list** | Filtered by preparation range; derived from preparation data |
| `/calendar/checkpoints/[id]` | **Checkpoint edit mask** | Fields: Preparation, Target percent, Datum, Achieved |

### Courses (`/courses`)

| Route | View / Mask |
|-------|-------------|
| `/courses` | **Course overview list** (All Curricula / Current) |
| `/courses/new` | **Course edit mask (empty)** | Fields: Name, Title, Curriculum, Institute, Professors, Code, Number, Type, ECTS, SWS, Difficulty, Status, Semester, Season, URL |
| `/courses/[id]` | **Course detail view + edit mask** | Same fields as new; breadcrumb: Curriculum > Course |
| `/courses/[id]/exam-dates` | **Exam Dates list** for course | Breadcrumbs: Curriculum > Course > Exam Dates |
| `/courses/[id]/exam-dates/new` | **Exam Date edit mask (empty)** | Breadcrumbs: Curriculum > Course > Exam Dates > Add |
| `/courses/[id]/exam-dates/[exId]` | **Exam Date edit mask (edit)** | Same; inside mask: Save/Cancel/Delete |
| `/courses/[id]/preparations` | **Preparations list** for course | Breadcrumbs: Curriculum > Course > Preparation |
| `/courses/[id]/preparations/new` | **Preparation edit mask (empty)** | Fields: Course, Exam date, Safety factor, Total hours, Study weeks, Study start, Hours/day, Days/week, Status |
| `/courses/[id]/preparations/[pid]` | **Preparation edit mask (edit)** | Same; auto-calculates total_hours from ECTS × 25 × safety_factor |
| `/courses/[id]/preparations/[pid]/checkpoints` | **Checkpoints list** for preparation | Breadcrumbs: Curriculum > Course > Preparation > Checkpoints |
| `/courses/[id]/preparations/[pid]/checkpoints/new` | **Checkpoint edit mask (empty)** | Fields: Preparation, Target percent, Datum, Achieved |
| `/courses/[id]/preparations/[pid]/checkpoints/[cpId]` | **Checkpoint edit mask (edit)** | Same; inside mask: Save/Cancel/Delete |
| `/courses/[id]/documents` | **Documents list** for course | Breadcrumbs: Curriculum > Course > Document |
| `/courses/[id]/documents/new` | **Document edit mask (empty)** | Fields: URL, Title, Size, Description |
| `/courses/[id]/documents/[docId]` | **Document edit mask (edit)** | Same |
| `/courses/[id]/documents/[docId]/chapters` | **Chapters list** for document | Breadcrumbs: Curriculum > Course > Document > Chapter |
| `/courses/[id]/documents/[docId]/chapters/new` | **Chapter edit mask (empty)** | Fields: Course, Level, Number, Code, Index, Title, Importance, Confidence, Document, Relevance |
| `/courses/[id]/documents/[docId]/chapters/[chId]` | **Chapter edit mask (edit)** | Same; inside mask: Save/Cancel/Delete; also self-referential parent field |
| `/courses/[id]/sessions` | **Sessions list** for course (via chapters) | Breadcrumbs: Curriculum > Course > Sessions |
| `/courses/[id]/sessions/new` | **Session tracking mask (empty)** | Fields: Chapter, Start date/time, End date/time, Hours (auto-calc), Note, Rating (1-5), Work type |
| `/courses/[id]/sessions/[sId]` | **Session tracking mask (edit)** | Same; inside mask: Save/Cancel/Delete |

### Curriculum (`/curriculum`)

| Route | View / Mask |
|-------|-------------|
| `/curriculum` | **Current Curriculum** overview | Shows active curriculum + progress |
| `/curriculum/full` | **Current Curriculum Full** | Complete detail + all associated courses |
| `/curriculum/remaining` | **Current Curriculum Remaining** | Courses not yet passed/attempted, progress toward degree |
| `/curriculum/curricula` | **All Curricula list** | All curricula ever created; rarely used |
| `/curriculum/curricula/new` | **Curriculum edit mask (empty)** | Fields: Title, Code, URL, Type, Status, Description, Source |
| `/curriculum/curricula/[id]` | **Curriculum edit mask (edit)** | Same fields as new |

### Sessions (`/sessions`)

| Route | View / Mask |
|-------|-------------|
| `/sessions` | **Sessions overview list** | Daily use; granular time bookkeeping per chapter |
| `/sessions/new` | **Session tracking mask (empty)** | Fields: Chapter, Start date/time, End date/time, Hours (auto-calculated from start/end, editable), Note, Rating (1-5), Work type (reading_script, past_papers, reading_summary, writing_summary, chatting_llm, exercise_calc, reading_book, flashcards, teaching) |
| `/sessions/[id]` | **Session tracking mask (edit)** | Same fields; inside mask: Save, Cancel, Delete (soft, `deleted=true`) |

**Mask Legend:** All edit masks follow the unified pattern from EDIT_MASKS.md: same fields shown for create and edit; save commits changes and returns to list view; cancel discards changes; delete soft-deletes (`deleted=true`) buried inside the edit mask; breadcrumbs show hierarchy (e.g., Curriculum > Course > Exam Dates).

## Implementation Priority

Details will follow — the routing map above defines the complete navigation hierarchy and mask assignments per the EDIT_MASKS.md and VIEWS.md specs.