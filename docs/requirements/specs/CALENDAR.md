### 1. Empfohlene Tabellen-Struktur (Spalten)

In SQLite speichert man Datumsangaben am besten im ISO-Format als `TEXT` (`YYYY-MM-DD`), da SQLite native Datumsfunktionen darauf anwenden kann und Vergleiche (`>=`, `BETWEEN`) perfekt funktionieren.
Sinnvolle Spalten für eine SQLite-Kalendertabelle:

| **Spalte**    | **Datentyp**         | **Beschreibung**                        | **Beispiel**   |
| ------------- | -------------------- | --------------------------------------- | -------------- |
| `date_value`  | `TEXT` (Primary Key) | Das Datum im Format `YYYY-MM-DD`        | `'2026-06-01'` |
| `year`        | `INTEGER`            | Das Jahr                                | `2026`         |
| `month`       | `INTEGER`            | Der Monat (1–12)                        | `6`            |
| `day`         | `INTEGER`            | Der Tag des Monats (1–31)               | `1`            |
| `day_of_week` | `INTEGER`            | Wochentag (0 = Sonntag bis 6 = Samstag) | `1` (Montag)   |
| `is_weekend`  | `INTEGER`            | Ob es Wochenende ist (0 = Nein, 1 = Ja) | `0`            |

### Angepasster SQLite-Befehl für ISO-Wochentage (Montag = 1 bis Sonntag = 7)

Hier ist die aktualisierte Version für das Erstellen und Befüllen deiner Tabelle:

```SQL
-- 1. Tabelle erstellen
CREATE TABLE IF NOT EXISTS calendar (
    date_value TEXT PRIMARY KEY,
    year INTEGER,
    month INTEGER,
    day INTEGER,
    day_of_week INTEGER, -- 1 = Montag bis 7 = Sonntag
    is_weekend INTEGER   -- 0 = Werktag, 1 = Wochenende
);

-- 2. Tabelle für das Jahr 2026 mit europäischem Wochenstart befüllen
WITH RECURSIVE dates(dt) AS (
    SELECT '2026-01-01'
    UNION ALL
    SELECT date(dt, '+1 day')
    FROM dates
    WHERE dt < '2026-12-31'
)
INSERT OR IGNORE INTO calendar (date_value, year, month, day, day_of_week, is_weekend)
SELECT
    dt,
    CAST(strftime('%Y', dt) AS INTEGER),
    CAST(strftime('%m', dt) AS INTEGER),
    CAST(strftime('%d', dt) AS INTEGER),
    -- SQLite %w liefert 0 für Sonntag, 1 für Montag ... 6 für Samstag.
    -- Wir mappen das um: Montag = 1, ..., Sonntag = 7
    CASE
        WHEN strftime('%w', dt) = '0' THEN 7
        ELSE CAST(strftime('%w', dt) AS INTEGER)
    END AS day_of_week,
    -- Wochenende ist jetzt Samstag (6) und Sonntag (7)
    CASE WHEN strftime('%w', dt) IN ('0', '6') THEN 1 ELSE 0 END
FROM dates;
```

### So sehen die Daten jetzt aus (Beispiel Januar 2026):

| **date_value** | **year** | **month** | **day** | **day_of_week** | **is_weekend** | **Bedeutung** |
| -------------- | -------- | --------- | ------- | --------------- | -------------- | ------------- |
| **2026-01-01** | 2026     | 1         | 1       | **4**           | 0              | Donnerstag    |
| **2026-01-02** | 2026     | 1         | 2       | **5**           | 0              | Freitag       |
| **2026-01-03** | 2026     | 1         | 3       | **6**           | 1              | Samstag       |
| **2026-01-04** | 2026     | 1         | 4       | **7**           | 1              | **Sonntag**   |
| **2026-01-05** | 2026     | 1         | 5       | **1**           | 0              | **Montag**    |

Damit läuft die Nummerierung sauber von **1 (Montag) bis 7 (Sonntag)**, und das Wochenende (Samstag = 6, Sonntag = 7) liegt logisch am Ende der Woche.

### Empfohlener Aufbau der `events`-Tabelle

SQL

```sql
CREATE TABLE IF NOT EXISTS events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    titel TEXT NOT NULL,
    -- Das Datum MUSS im Format 'YYYY-MM-DD' vorliegen!
    start_datum TEXT NOT NULL,
    -- Optional: End-Datum für mehrtägige Events
    end_datum TEXT,
    -- Optional: Uhrzeit extra als 'HH:MM:SS' oder 'HH:MM'
    start_zeit TEXT
);
```

### Warum genau dieses Format (`TEXT` als `'YYYY-MM-DD'`)?

1. **Perfekter Join:** Wenn `c.date_value` in der Kalender-Tabelle `'2026-11-09'` ist und `e.start_datum` in deiner Event-Tabelle ebenfalls `'2026-11-09'`, greift der `ON e.start_datum = c.date_value`-Vergleich direkt, ohne dass du umständlich Datumskonvertierungen in SQL machen musst.
2. **Natürliche Sortierung & Vergleiche:** Text-Daten im Format `YYYY-MM-DD` lassen sich alphabetisch und chronologisch exakt gleich sortieren. Ein `WHERE datum >= '2026-01-01'` funktioniert in SQLite völlig fehlerfrei.
3. **SQLite-Datumsfunktionen:** SQLite hat eingebaute Funktionen wie `date('now')` oder `date(start_datum, '+1 day')`, die genau dieses Format (`YYYY-MM-DD`) als Standard erwarten und ausgeben.

### Wichtig bei Uhrzeiten:

Trenn das Datum am besten sauber von der Uhrzeit:

- **Datum:** Speichere es als `TEXT` (`YYYY-MM-DD`) in einer eigenen Spalte (`start_datum`), damit der Join mit der Kalendertabelle sauber klappt.
- **Uhrzeit:** Speichere sie in einer separaten Spalte (z. B. `start_zeit` als `TEXT` im Format `HH:MM`). So kannst du nach dem Join aller Tage ganz entspannt per `ORDER BY c.date_value, e.start_zeit` sortieren.

Es gibt eigentlich nur noch **drei kleine Stolpersteine aus der Praxis**, die man im Hinterkopf behalten sollte:

### 1. Mehrtägige Events (z. B. Blockveranstaltungen / Prüfungsphasen)

Wenn ein Event über mehrere Tage geht (z. B. von Mittwoch bis Freitag), reicht ein einfacher Join auf `e.start_datum = c.date_value` nicht aus, weil das Event dann nur am Mittwoch auftaucht.

Dafür nutzt man im Join eine Bereichsprüfung (`BETWEEN`):

SQL

```
SELECT
    c.date_value,
    e.titel
FROM calendar c
LEFT JOIN events e ON c.date_value BETWEEN e.start_datum AND COALESCE(e.end_datum, e.start_datum)
WHERE c.date_value BETWEEN '2026-11-01' AND '2026-11-30'
ORDER BY c.date_value;
```

_(Mit `COALESCE(e.end_datum, e.start_datum)` fängst du ab, dass `end_datum` bei eintägigen Events einfach `NULL` sein kann)._

### 2. Der richtige Index für die Performance

Damit der Join auch bei Tausenden von Events in Millisekunden durchrauscht, solltest du deiner `events`-Tabelle einen Index auf die Datumsspalte verpassen:

SQL

```
CREATE INDEX idx_events_start ON events(start_datum);
```

Das beschleunigt den `LEFT JOIN` massiv, weil SQLite nicht jede Zeile einzeln durchsuchen muss.

### 3. Wie das Ergebnis im Code verarbeitet wird

Da ein SQL-Join flache Zeilen auswirft (wenn ein Tag 3 Events hat, kriegst du 3 Zeilen für denselben Tag; hat ein Tag kein Event, kriegst du 1 Zeile mit `NULL` für die Event-Spalten), musst du das im Backend oder Frontend nur noch kurz strukturieren.

Du iterierst einfach über die Tage und gruppierst die Events pro Datum in ein Array – fertig ist deine saubere Kalenderstruktur.
