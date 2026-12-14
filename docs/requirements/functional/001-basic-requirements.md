# Study Mentor Requirements

2026-12-09

This is a simple list of features that could be implemented. It is not well though out and only servers as a simple brain storming record.

## 1 Scope

- R1.1 The system must be a study mentor with a proactive AI.
- R1.2 The target group is people with ADHD.
- R1.3 The system must have user accounts for persons and for agents.
- R1.4 A permission hierarchy must control each account.

## 2 Platform

- R2.1 PocketBase must hold the data from the start.
- R2.2 Development of the SvelteKit frontend must run in parallel with the LLM tools, or shortly after.
- R2.3 Open WebUI must supply all LLM functions.

## 3 Study Functions

- R3.1 The system must record courses, ECTS credits, and exam dates.
- R3.2 The system must calculate the study workload with the existing formula.
- R3.3 The user must be able to adjust the formula constants for each course.
- R3.4 The system must plan backward from the exam date.
- R3.5 The user must be able to set the study buffer for each course.
- R3.6 The system must create checkpoints as calendar events.
- R3.7 The system must store chapters and literature as records.
- R3.8 Each activity must have a time span.
- R3.9 An activity must link to chapters and literature, or to the course in general.
- R3.10 The system must have a timer.
- R3.11 The system must track progress and workload.
- R3.12 The system must find gaps in the plan.

## 4 Data

- R4.1 Each record must show the source of its changes.
- R4.2 A delete operation must set a deletion mark.

## 5 AI Integration

- R5.1 Development must start with general tool functions and continue with specific tool functions.
- R5.2 Skills must describe the workflows.
- R5.3 Each tool call must include the agent identity.
- R5.4 Data queries must return only filtered, relevant data.
- R5.5 Data queries must have default limits.
- R5.6 A system prompt must define the agent behavior.

## 6 Reminders

- R6.1 The user must be able to change cron jobs at any time.
- R6.2 Agents must be able to change cron jobs through a dedicated endpoint.
- R6.3 PocketBase must have an ntfy endpoint.
- R6.4 Cron jobs, the AI, and functions must be able to trigger this endpoint.
- R6.5 A notification must contain a link to the chat.

## 7 Calendar

- R7.1 The frontend must have its own calendar view from the start.
- R7.2 A Google sub-calendar integration must follow the calendar view.

## 8 Operation

- R8.1 Project files and personal data must be in separate repositories.
- R8.2 A deployment process must transfer tools and skills to Open WebUI.
- R8.3 Backups must be in a protected location.