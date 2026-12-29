# Study Mentor Database Schema

Derived from `docs/requirements/specs/TABLES.md` (2026-10-20) and `docs/requirements/functional/001-basic-requirements.md`.

## Conventions

- Every record gets `created` / `updated` (PocketBase automatic) and `collectionId` / `collectionName` / `id` / `expand`.
- Soft delete per **R4.2**: every table gets a `deleted` boolean default `false`; deletes set the mark instead of removing rows.
- Change source per **R4.1**: every table gets `source` (text, default `"system"`) recording who/what changed the record last.

---

## Enums

| Enum | Values | Notes |
|------|--------|-------|
| `curriculum_type` | `BA`, `MA`, `custom` | |
| `curriculum_status` | `interested`, `none`, `trying`, `ongoing`, `dropped`, `completed` | |
| `course_type` | `VO`, `UE`, `VU`, `KU`, `LU`, `PR` | from TABLES.md `course_types` + spec list |
| `course_status` | `done`, `failed`, `planning`, `preparing`, `dropped` | |
| `semester_season` | `SS`, `WS` | |
| `flashcard_action` | `correct`, `wrong`, `skip` | |
| `session_type` | `reading_script`, `past_papers`, `reading_summary`, `writing_summary`, `chatting_llm`, `exercise_calc`, `reading_book`, `flashcards`, `teaching` | |
| `prep_status` | `geplant`, `laufend`, `bestanden`, `abgebrochen` | |
| `event_status` | `planned`, `ongoing`, `completed`, `cancelled` | |

---

## Tables

### `curriculum`

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `title` | text | `""` | |
| `code` | text | `""` | |
| `url` | url | `""` | |
| `type` | select `curriculum_type` | `custom` | |
| `description` | text | `""` | |
| `status` | select `curriculum_status` | `interested` | |
| `deleted` | bool | `false` | R4.2 soft delete |
| `source` | text | `"system"` | R4.1 change source |

### `course`

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `name` | text | `""` | |
| `title` | text | `""` | |
| `curriculum` | relation → `curriculum` | none | optional |
| `institute` | text | `""` | |
| `professors` | text | `""` | |
| `code` | text | `""` | |
| `number` | text | `""` | |
| `type` | select `course_type` | `VO` | |
| `ects` | number | `0` | R3.1 ECTS credits |
| `sws` | number | `0` | semester weeks hours |
| `difficulty_rating` | number | `0` | 1-5 |
| `status` | select `course_status` | `planning` | |
| `semester_number` | number | `0` | |
| `semester_season` | select `semester_season` | `SS` | |
| `url` | url | `""` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `document`

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `url` | url | `""` | |
| `title` | text | `""` | |
| `size` | number | `0` | |
| `description` | text | `""` | |
| `content` | file | none | |
| `course` | relation → `course` | required | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `chapter`

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `course` | relation → `course` | required | R3.7 |
| `level` | number | `1` | |
| `number` | text | `""` | Gliederungsnummer, e.g. "3.6.3" |
| `code` | text | `""` | |
| `index` | number | `0` | position in list |
| `title` | text | `""` | |
| `importance` | select `high/medium/low` | `medium` | |
| `confidence` | number | `0` | 0-5 |
| `document` | relation → `document` | optional | |
| `parent` | relation → `chapter` | optional | self-reference |
| `relevance` | number | `0` | |
| `document_position` | text | `""` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `exam_date`

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `course` | relation → `course` | required | R3.1 |
| `start_date` | datetime | now | |
| `end_date` | datetime | now | |
| `register_before` | datetime | none | |
| `drop_before` | datetime | none | |
| `location` | text | `""` | |
| `details` | text | `""` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `requirement` (course prerequisites, self-ref)

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `course` | relation → `course` | required | |
| `requirement` | relation → `course` | required | prerequisite course |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `preparation` (one entry per exam attempt)

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `course` | relation → `course` | required | R3.2-R3.5 |
| `exam_date` | datetime | none | |
| `safety_factor` | number | `1.2` | buffer factor |
| `total_hours` | number | `0` | calculated workload |
| `study_weeks` | number | `0` | |
| `study_start` | date | none | planned backward from exam (R3.4) |
| `hours_per_day` | number | `2` | |
| `days_per_week` | number | `5` | |
| `status` | select `prep_status` | `geplant` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `checkpoint` (calendar events, R3.6)

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `preparation` | relation → `preparation` | required | |
| `target_percent` | number | `20` | 20, 40, 60, 80 |
| `datum` | date | none | |
| `achieved` | bool | `false` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `review` (chapter review, spaced repetition)

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `chapter` | relation → `chapter` | required | |
| `number` | number | `1` | 1-5 |
| `date` | date | none | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `session` (Ist-h tracking, timer R3.10)

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `chapter` | relation → `chapter` | required | R3.9 |
| `start_date` | datetime | now | |
| `end_date` | datetime | none | |
| `hours` | number | `0` | |
| `note` | text | `""` | |
| `rating` | number | `0` | |
| `work_type` | select `session_type` | `reading_script` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `event` (calendar, R7.1)

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `start_date` | datetime | now | |
| `end_date` | datetime | now | |
| `description` | text | `""` | |
| `title` | text | `""` | |
| `status` | select `event_status` | `planned` | |
| `source` | text | `"system"` | who/what created it (cron, AI, user) R6.4 |
| `url` | url | `""` | link to chat (R6.5) |
| `deleted` | bool | `false` | R4.2 |

### `rotation_slot`

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `datum` | date | none | |
| `slot` | number | `1` | 1, 2, 3 |
| `course` | relation → `course` | optional | |
| `gesperrt` | bool | `false` | locked |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `constant` (workload formula constants, R3.3)

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `key` | text | (primary) | `ects_stunden`, `semesterwochen`, `stunden_pro_sst`, `lerntage_pro_woche`, `stunden_pro_lerntag` |
| `wert` | number | `0` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `flashcard`

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `front` | text | `""` | |
| `back` | text | `""` | |
| `course` | relation → `course` | required | |
| `chapter` | relation → `chapter` | optional | |
| `level` | number | `1` | |
| `difficulty` | number | `0` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

### `flashcard_action`

| Column | Type | Default | Notes |
|--------|------|---------|-------|
| `flashcard` | relation → `flashcard` | required | |
| `action_date` | datetime | now | |
| `action_type` | select `flashcard_action` | `correct` | |
| `deleted` | bool | `false` | R4.2 |
| `source` | text | `"system"` | R4.1 |

---

## Default workload formula constants (seed)

| key | wert | Meaning |
|-----|------|---------|
| `ects_stunden` | `25` | hours per ECTS |
| `semesterwochen` | `15` | weeks per semester |
| `stunden_pro_sst` | `1` | hours per SWS unit |
| `lerntage_pro_woche` | `5` | study days per week |
| `stunden_pro_lerntag` | `4` | study hours per day |

Workload total_hours ≈ `ects * ects_stunden * safety_factor` distributed over `study_weeks * days_per_week * hours_per_day` capacity.

---

## Relations summary

- `curriculum` 1:N `course`
- `course` 1:N `document`, `chapter`, `exam_date`, `preparation`, `session`, `rotation_slot`
- `course` ↔ `course` via `requirement` (self-ref, prerequisites)
- `preparation` 1:N `checkpoint`
- `chapter` 1:N `review`, `session`, `flashcard`
- `document` 1:N `chapter`
- `chapter` ↔ `chapter` via `parent` (self-ref, hierarchy)
- `flashcard` 1:N `flashcard_action`
