vom [[2026-10-20 Tu]]

https://vibe-schema.com/schema-tool

```sql
Table curriculum {
  id integer [pk, increment]
  title varchar
  code varchar
  url varchar
  type curriculum_type
  description varchar
  status curriculum_status
}

Enum curriculum_type {
  BA
  MA
  custom
}

Enum curriculum_status {
  interested
  none
  trying
  ongoing
  dropped
  completed
}


Table course {
  id integer [pk, increment]
  name varchar
  title varchar
  curriculum_id integer [ref: > curriculum.id]
  institute varchar
  professors varchar
  code varchar
  number varchar
  type course_types // VO, UE, VU, KU, LU, PR...
  ects decimal
  sws decimal
  difficulty_rating integer // 1-5
  status course_statuses // geplant / laufend / bestanden / abgebrochen
  semester_number integer
  semester_season semester_seasons
  url varchar
}

Table document  {
  id integer [pk, increment]
  url varchar
  title varchar
  size int
  description varchar
  content bytea
  course_id integer [ref: > course.id]
}

Enum document_type {
  script
  slides
  summary
  quiz
  flashcard
  book
  audio
  video

}

Table flashcard {
  id integer [pk, increment]
  front varchar
  back varchar
  course_id integer [ref: > course.id]
  chapter_id integer [ref: > chapter.id]
  level int
  difficulty decimal
}

Table flashcard_action {
  id integer [pk, increment]
  flashcard_id integer [ref: > flashcard.id]
  action_date datetime
  action_type flashcard_actions
}

Enum flashcard_actions {
  correct
  wrong
  skip
}

Table exam_date {
  id integer [pk, increment]
  course_id integer [ref:> course.id]
  start_date datetime
  end_date datetime
  register_before datetime
  drop_before datetime
  location varchar
  details varchar
}

Enum course_statuses {
  done
  failed
  planning
  preparing
  dropped
}

Enum course_types{
  VO
  UE
  PT
}

Enum semester_seasons {
  SS
  WS
}

Table requirement {
  course_id integer [ref: > course.id]
  requirement_id integer [ref: > course.id]
  Note: 'Selbstreferenz für Voraussetzungen/Abhängigkeiten zwischen LVs'
}

Table preparation {
  id integer [pk, increment]
  course_id integer [ref: > course.id]
  exam_date datetime
  safety_factor decimal
  total_hours decimal
  study_weeks decimal
  study_start date
  hours_per_day integer
  days_per_week integer
  status varchar // geplant / laufend / bestanden / abgebrochen
  Note: 'Ein Eintrag pro Antritt, falls mehrere Anläufe'
}

Table checkpoint {
  id integer [pk, increment]
  preparation_id integer [ref: > preparation.id]
  target_percent integer // 20, 40, 60, 80
  datum date
  achieved boolean
}



Table chapter {
  id integer [pk, increment]
  course_id integer [ref: > course.id]
  level int
  number varchar // Gliederungsnummer, z.B. "3.6.3"
  code varchar
  index integer // Position in deiner Liste
  title varchar
  importance varchar // Hoch / Mittel / Niedrig
  confidence integer // 0-5
  document_id integer [ref: > document.id]
  parent_id  integer [ref: > chapter.id]
  relevance integer
  document_position varchar
}

Table review {
  id integer [pk, increment]
  chapter_id integer [ref: > chapter.id]
  number integer // 1-5
  date date
}

Table session {
  id integer [pk, increment]
  chapter_id integer [ref: > chapter.id]
  start_date datetime
  end_date datetime
  hours decimal
  note varchar
  rating integer
  work_type session_types
  Note: 'Ist-h-Tracking'
}

Enum session_types {
  reading_script
  past_papers
  reading_summary
  writing_summary
  chatting_llm
  exercise_calc
  reading_book
  flashcards
  teaching
}

Table event {
  id integer [pk, increment]
  start_date datetime
  end_date datetime
  description varchar
  title varchar
  status varchar
  source varchar
  url varchar
}

Table rotation_slot {
  id integer [pk, increment]
  datum date
  slot integer // 1, 2, 3
  course_id integer [ref: > course.id]
  gesperrt boolean
}

Table constant {
  key varchar [pk] // ects_stunden, semesterwochen, stunden_pro_sst, lerntage_pro_woche, stunden_pro_lerntag
  wert decimal
}

DiagramView "View 1" {
  Tables { * }
  Enums { auto }
}

DiagramView "Exam prep" {
  Tables {
    course
    requirement
    preparation
    checkpoint
  }
  Enums { auto }
}



DiagramView "Priority overview" {
  Tables {
    course
    preparation
    checkpoint
    event
  }
  Enums { auto }
}

DiagramView "Preparation" {
  Tables {
    course
    preparation
    checkpoint

  }
  Enums { auto }
}

DiagramView "Curricula" {
  Tables {
    course
    curriculum


  }
  Enums { auto }
}

DiagramView "My Curriculum" {
  Tables {
    course



  }
  Enums { auto }
}

DiagramView "Remaining Curriculum" {
  Tables {
    course



  }
  Enums { auto }
}

DiagramView "All available exam dates" {
  Tables {
    course
    preparation
    checkpoint

  }
  Enums { auto }
}

DiagramView "My exam dates" {
  Tables {
    course
    preparation
    checkpoint

  }
  Enums { auto }
}

DiagramView "Exam planner" {
  Tables {
    course
    preparation
    checkpoint

  }
  Enums { auto }
}

DiagramView "Priorities" {
  Tables {
    course
    preparation
    checkpoint

  }
  Enums { auto }
}

```
