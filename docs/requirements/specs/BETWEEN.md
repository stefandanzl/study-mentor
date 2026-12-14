Für alle diese unterschiedlichen Ansichten musst du **nur den `WHERE`-Filter** (also den Zeitraum) anpassen. Die Kalender-Tabelle und der `LEFT JOIN` bleiben exakt gleich.

Hier sind die passenden SQL-Abfragen für die drei gewünschten Ansichten in SQLite:

### 1. Monatsansicht

Für einen festen Monat (z. B. November 2026) oder dynamisch über SQLite-Funktionen für den aktuellen Monat:

**Statisch (z. B. per Code übergeben):**

SQL

```
SELECT c.date_value, c.day_of_week, e.titel
FROM calendar c
LEFT JOIN events e ON e.start_datum = c.date_value
WHERE c.date_value BETWEEN '2026-11-01' AND '2026-11-30'
ORDER BY c.date_value, e.start_zeit;
```

**Dynamisch (immer der aktuelle Monat in SQLite):**

SQL

```
SELECT c.date_value, c.day_of_week, e.titel
FROM calendar c
LEFT JOIN events e ON e.start_datum = c.date_value
WHERE c.date_value BETWEEN strftime('%Y-%m-01', 'now')
                       AND date(strftime('%Y-%m-01', 'now'), '+1 month', '-1 day')
ORDER BY c.date_value, e.start_zeit;
```

### 2. Semesteransicht (15 Wochen / 105 Tage)

Ein Semester hat typischerweise 15 Wochen (= 105 Tage). Ausgehend von einem bestimmten Startdatum (z. B. Semesterbeginn am 1. Oktober 2026):

SQL

```
SELECT c.date_value, c.day_of_week, e.titel
FROM calendar c
LEFT JOIN events e ON e.start_datum = c.date_value
-- Startdatum bis genau 104 Tage später (105 Tage gesamt)
WHERE c.date_value BETWEEN '2026-10-01' AND date('2026-10-01', '+104 days')
ORDER BY c.date_value, e.start_zeit;
```

_(Wenn du das Startdatum dynamisch halten willst, ersetzt du `'2026-10-01'` im Code einfach durch einen Parameter oder eine Variable deiner Wahl)._

### 3. +X Tage Ansicht (ausgehend vom aktuellen Datum)

Wenn du z. B. eine Ansicht für die nächsten 14 Tage ab heute haben möchtest, nutzt du die integrierten `date('now')`-Funktionen von SQLite:

SQL

```
SELECT c.date_value, c.day_of_week, e.titel
FROM calendar c
LEFT JOIN events e ON e.start_datum = c.date_value
-- Beispiel: Heute bis in 14 Tage (+14 days)
WHERE c.date_value BETWEEN date('now') AND date('now', '+14 days')
ORDER BY c.date_value, e.start_zeit;
```

Du kannst das `+14 days` im Backend natürlich flexibel als Variable einbauen (`'+' || :tage || ' days'`), sodass der User im UI per Klick z. B. zwischen 7, 14 oder 30 Tagen umschalten kann.
