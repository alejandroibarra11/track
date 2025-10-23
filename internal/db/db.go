package database

import (
	sql "database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

// DATABASE TABLES

type Topic struct {
	ID         int
	Name       string
	Kind       string
	Unit       string
	TotalUnits int
}

type Session struct {
	ID               int
	Topic            string
	TopicID          int
	StartAt          time.Time
	EndAt            time.Time
	ExpectedDuration time.Duration
	ActualDuration   time.Duration
	Notes            string
}

type Milestone struct {
	ID          int
	TopicID     int
	Title       string
	TargetDate  string
	DoneAt      string
	UnitsTarget int
	UnitsDone   int
}

type ProgressLog struct {
	ID        int
	TopicID   int
	Topic     string
	Date      time.Time
	UnitsDone int
}

// COMPUTED DATA
type MenuTimes struct {
	TodaySessions map[string]time.Duration
	WeekSessions  map[string]time.Duration
	WeekStreak    int
}

func InitDB() (*DB, error) {
	conn, err := sql.Open("sqlite", "learn-tracker.db")

	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	db := &DB{conn: conn}
	err = db.CreateDatabase()

	if err != nil {
		return nil, fmt.Errorf("failed to create database: %w", err)
	}
	return db, nil
}

func (db *DB) CreateDatabase() error {

	const seedQuery = `

CREATE TABLE IF NOT EXISTS topics (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,
  kind TEXT DEFAULT "skill",           -- book|course|project|skill
  unit TEXT DEFAULT "none",                    -- pages|chapters|exercises|none
  total_units INTEGER DEFAULT 0,
  color TEXT DEFAULT "#000000",
  created_at TEXT DEFAULT CURRENT_TIMESTAMP,
  updated_at TEXT DEFAULT CURRENT_TIMESTAMP,
  is_archived INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS sessions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  topic_id INTEGER NOT NULL,
  start_at TEXT NOT NULL,
  end_at TEXT,
  minutes INTEGER,
  expected_duration INTEGER,
  notes TEXT,
  tags TEXT,                    -- JSON (["parser","chapter2"])
  interruptions INTEGER DEFAULT 0,
  rating INTEGER,               -- 1..5
  FOREIGN KEY(topic_id) REFERENCES topics(id) ON DELETE CASCADE
);


CREATE TABLE IF NOT EXISTS milestones (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  topic_id INTEGER NOT NULL,
  title TEXT NOT NULL,
  target_date TEXT NOT NULL,
  done_at TEXT,
  units_target INTEGER,
	units_done INTEGER,
  FOREIGN KEY(topic_id) REFERENCES topics(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS progress_logs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  topic_id INTEGER NOT NULL,
  date TEXT NOT NULL,           -- YYYY-MM-DD
  units_done INTEGER NOT NULL,  -- p.ej. páginas
  FOREIGN KEY(topic_id) REFERENCES topics(id) ON DELETE CASCADE,
  UNIQUE(topic_id, date)        -- 1 fila por día/tema
);

	`
	_, err := db.conn.Exec(seedQuery)
	if err != nil {
		fmt.Println("Error creating database:", err)
		return err
	}
	return nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) GetMenuTimes() (MenuTimes, error) {
	todaySessions, err := db.GetDailySummary()
	if err != nil {
		return MenuTimes{}, err
	}
	weekSessions, err := db.GetWeeklySummary()
	if err != nil {
		return MenuTimes{}, err
	}
	weekStreak, err := db.GetWeekStreak()
	if err != nil {
		return MenuTimes{}, err
	}
	return MenuTimes{
		TodaySessions: todaySessions,
		WeekSessions:  weekSessions,
		WeekStreak:    weekStreak,
	}, nil
}

func (db *DB) GetLastCompletedSession() (*Session, error) {
	row := db.conn.QueryRow(`
		SELECT s.id, t.name, s.start_at, s.end_at, s.notes, s.expected_duration
		FROM sessions s
		JOIN topics t ON t.id = s.topic_id
		WHERE s.end_at IS NOT NULL
		ORDER BY s.end_at DESC
		LIMIT 1
	`)

	var (
		session          Session
		startStr, endStr string
		expectedMinutes  sql.NullInt64
	)

	if err := row.Scan(&session.ID, &session.Topic, &startStr, &endStr, &session.Notes, &expectedMinutes); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return nil, err
	}
	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		return nil, err
	}

	session.StartAt = start
	session.EndAt = end
	if expectedMinutes.Valid {
		session.ExpectedDuration = time.Duration(expectedMinutes.Int64) * time.Minute
	}
	session.ActualDuration = end.Sub(start)

	return &session, nil
}

func (db *DB) GetWeekStreak() (int, error) {

	return 0, nil
}

func (db *DB) GetWeekSessions() ([]Session, error) {
	return db.GetSessionsByTimePeriod(time.Now().AddDate(0, 0, -int(time.Now().Weekday())+1), time.Now().AddDate(0, 0, 7))
}

func (db *DB) GetTodaySessions() ([]Session, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayEnd := todayStart.AddDate(0, 0, 1)
	return db.GetSessionsByTimePeriod(todayStart, todayEnd)
}

func (db *DB) GetSessionsByTimePeriod(start time.Time, end time.Time) ([]Session, error) {
	rows, err := db.conn.Query("SELECT id, topic_id, start_at, end_at, notes, expected_duration FROM sessions WHERE start_at >= ? AND start_at < ?", start.Format(time.RFC3339), end.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var session Session
		var startStr, endStr string
		var expectedDuration sql.NullInt64
		err := rows.Scan(&session.ID, &session.TopicID, &startStr, &endStr, &session.Notes, &expectedDuration)
		if err != nil {
			return nil, err
		}
		session.StartAt, _ = time.Parse(time.RFC3339, startStr)
		session.EndAt, _ = time.Parse(time.RFC3339, endStr)
		if expectedDuration.Valid {
			session.ExpectedDuration = time.Duration(expectedDuration.Int64) * time.Minute
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

func (db *DB) AddTopic(name string, kind string, unit string, totalUnits int) error {
	_, err := db.conn.Exec("INSERT INTO topics (name, kind, unit, total_units) VALUES (?, ?, ?, ?)", name, kind, unit, totalUnits)

	if err != nil {
		return fmt.Errorf("failed to add topic: %w", err)
	}
	return nil
}

func (db *DB) GetTopics() ([]Topic, error) {
	rows, err := db.conn.Query("SELECT id, name, kind, unit, total_units FROM topics")
	if err != nil {
		return nil, fmt.Errorf("failed to get topics: %w", err)
	}
	defer rows.Close()
	topics := make([]Topic, 0)
	for rows.Next() {
		var topic Topic
		err := rows.Scan(&topic.ID, &topic.Name, &topic.Kind, &topic.Unit, &topic.TotalUnits)
		if err != nil {
			return nil, fmt.Errorf("failed to get topics: %w", err)
		}
		topics = append(topics, topic)
	}
	return topics, nil
}

func (db *DB) GetOrCreateTopic(name string) (*Topic, error) {
	query := "SELECT id, name, kind, unit, total_units FROM topics WHERE name = ?"
	row := db.conn.QueryRow(query, name)
	var topic Topic
	err := row.Scan(&topic.ID, &topic.Name, &topic.Kind, &topic.Unit, &topic.TotalUnits)
	if err != nil {
		if err == sql.ErrNoRows {
			// Topic doesn't exist, create it
			err = db.AddTopic(name, "skill", "none", 0)
			if err != nil {
				return nil, fmt.Errorf("failed to create topic: %w", err)
			}
			// Get the newly created topic
			row = db.conn.QueryRow(query, name)
			err = row.Scan(&topic.ID, &topic.Name, &topic.Kind, &topic.Unit, &topic.TotalUnits)
			if err != nil {
				return nil, fmt.Errorf("failed to get created topic: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to get topic: %w", err)
		}
	}
	return &topic, nil
}

func (db *DB) StartSession(topicName, notes string, expectedDuration time.Duration) error {
	topic, err := db.GetOrCreateTopic(topicName)
	if err != nil {
		return fmt.Errorf("failed to get or create topic: %w", err)
	}

	var expectedValue any
	if expectedDuration <= 0 {
		expectedValue = nil
	} else {
		expectedValue = int(expectedDuration / time.Minute)
	}
	_, err = db.conn.Exec(
		"INSERT INTO sessions (topic_id, start_at, end_at, notes, expected_duration) VALUES (?, ?, NULL, ?, ?)",
		topic.ID,
		time.Now().Format(time.RFC3339),
		notes,
		expectedValue,
	)
	if err != nil {
		return fmt.Errorf("failed to start session: %w", err)
	}
	return nil
}

func (db *DB) GetAllSessions() ([]Session, error) {
	rows, err := db.conn.Query(`
		SELECT s.id, t.name, s.start_at, s.end_at, s.notes, s.expected_duration 
		FROM sessions s 
		JOIN topics t ON t.id = s.topic_id 
		WHERE s.end_at IS NOT NULL
		ORDER BY s.start_at
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var session Session
		var startStr, endStr string
		var expectedDuration sql.NullInt64
		if err := rows.Scan(&session.ID, &session.Topic, &startStr, &endStr, &session.Notes, &expectedDuration); err != nil {
			return nil, err
		}
		session.StartAt, _ = time.Parse(time.RFC3339, startStr)
		session.EndAt, _ = time.Parse(time.RFC3339, endStr)
		if expectedDuration.Valid {
			session.ExpectedDuration = time.Duration(expectedDuration.Int64) * time.Minute
		}
		if !session.StartAt.IsZero() && !session.EndAt.IsZero() {
			session.ActualDuration = session.EndAt.Sub(session.StartAt)
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

func (db *DB) StopLastSession() (*Session, error) {
	row := db.conn.QueryRow(`SELECT id, topic_id, start_at, notes FROM sessions WHERE end_at IS NULL ORDER BY start_at DESC LIMIT 1`)
	var id, topicID int
	var startStr, notes string
	if err := row.Scan(&id, &topicID, &startStr, &notes); err != nil {
		return nil, err
	}
	end := time.Now().Format(time.RFC3339)
	_, err := db.conn.Exec(`UPDATE sessions SET end_at=? WHERE id=?`, end, id)
	if err != nil {
		return nil, err
	}

	var topicName string
	_ = db.conn.QueryRow(`SELECT name FROM topics WHERE id=?`, topicID).Scan(&topicName)

	start, _ := time.Parse(time.RFC3339, startStr)
	endTime, _ := time.Parse(time.RFC3339, end)
	return &Session{ID: id, Topic: topicName, StartAt: start, EndAt: endTime, Notes: notes}, nil
}

func (db *DB) GetAllProgressLogs() ([]ProgressLog, error) {
	rows, err := db.conn.Query(`
		SELECT pl.id, pl.topic_id, t.name, pl.date, pl.units_done
		FROM progress_logs pl
		JOIN topics t ON t.id = pl.topic_id
		ORDER BY pl.date, t.name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]ProgressLog, 0)
	for rows.Next() {
		var (
			log     ProgressLog
			dateStr string
		)
		if err := rows.Scan(&log.ID, &log.TopicID, &log.Topic, &dateStr, &log.UnitsDone); err != nil {
			return nil, err
		}
		parsedDate, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, err
		}
		log.Date = parsedDate
		logs = append(logs, log)
	}
	return logs, nil
}

func (db *DB) GetTotalWeekSummaryByDay() ([]time.Duration, error) {
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday())+1) // Monday

	rows, err := db.conn.Query(`
		SELECT s.start_at, s.end_at
		FROM sessions s
		WHERE s.start_at >= ?
		AND s.end_at IS NOT NULL
		ORDER BY s.start_at
	`, weekStart.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Initialize array for 7 days (Monday to Sunday)
	days := make([]time.Duration, 7)

	for rows.Next() {
		var startStr, endStr string
		if err := rows.Scan(&startStr, &endStr); err != nil {
			return nil, err
		}

		start, err := time.Parse(time.RFC3339, startStr)
		if err != nil {
			return nil, err
		}
		end, err := time.Parse(time.RFC3339, endStr)
		if err != nil {
			return nil, err
		}

		// Calculate which day of the week (0=Monday, 6=Sunday)
		dayOfWeek := int(start.Weekday()) - 1
		if dayOfWeek < 0 {
			dayOfWeek = 6 // Sunday becomes 6
		}

		// Add duration to the correct day
		sessionDuration := end.Sub(start)
		days[dayOfWeek] += sessionDuration
	}

	return days, nil
}

// Obtener resumen semanal
func (db *DB) GetDailySummary() (map[string]time.Duration, error) {
	now := time.Now()
	nowStartDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	rows, err := db.conn.Query(`
		SELECT t.name, s.start_at, s.end_at
		FROM sessions s
		JOIN topics t ON t.id = s.topic_id
		WHERE s.start_at >= ?
		AND s.start_at < ?
		AND s.end_at IS NOT NULL
	`, nowStartDay.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	totals := make(map[string]time.Duration)
	for rows.Next() {
		var name, startStr, endStr string
		if err := rows.Scan(&name, &startStr, &endStr); err != nil {
			return nil, err
		}
		start, _ := time.Parse(time.RFC3339, startStr)
		end, _ := time.Parse(time.RFC3339, endStr)
		totals[name] += end.Sub(start)
	}
	return totals, nil
}

func (db *DB) GetWeeklySummary() (map[string]time.Duration, error) {
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday())+1) // lunes
	rows, err := db.conn.Query(`
		SELECT t.name, s.start_at, s.end_at
		FROM sessions s
		JOIN topics t ON t.id = s.topic_id
		WHERE date(s.start_at) >= date(?)
		AND s.end_at IS NOT NULL
	`, weekStart.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := make(map[string]time.Duration)
	for rows.Next() {
		var name, startStr, endStr string
		if err := rows.Scan(&name, &startStr, &endStr); err != nil {
			return nil, err
		}
		start, _ := time.Parse(time.RFC3339, startStr)
		end, _ := time.Parse(time.RFC3339, endStr)
		totals[name] += end.Sub(start)
	}
	return totals, nil
}

func (db *DB) GetActiveSession() (*Session, error) {
	row := db.conn.QueryRow(`
		SELECT s.id, t.name, s.start_at, s.notes, s.expected_duration 
		FROM sessions s 
		JOIN topics t ON t.id = s.topic_id 
		WHERE s.end_at IS NULL 
		ORDER BY s.start_at DESC 
		LIMIT 1
	`)
	var id int
	var topicName, startStr, notes string
	var expectedDuration sql.NullInt64
	if err := row.Scan(&id, &topicName, &startStr, &notes, &expectedDuration); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	start, _ := time.Parse(time.RFC3339, startStr)
	var expectedDurationDuration time.Duration
	if expectedDuration.Valid {
		expectedDurationDuration = time.Duration(expectedDuration.Int64) * time.Minute
	}
	return &Session{ID: id, Topic: topicName, StartAt: start, Notes: notes, ExpectedDuration: expectedDurationDuration}, nil
}

// SeedDatabase adds sample data to the database for testing
func (db *DB) SeedDatabase() error {
	// Check if topics already exist
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM topics").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check existing topics: %w", err)
	}

	if count > 0 {
		fmt.Println("Topics already exist, skipping seed")
		return nil
	}

	// Add three topics
	topics := []struct {
		name       string
		kind       string
		unit       string
		totalUnits int
	}{
		{"🐹 Go Programming", "skill", "hours", 0},
		{"🦀 System Design", "course", "chapters", 12},
		{"🧮 Algorithms", "book", "pages", 500},
	}

	topicIDs := make(map[string]int)
	for _, topic := range topics {
		result, err := db.conn.Exec("INSERT INTO topics (name, kind, unit, total_units) VALUES (?, ?, ?, ?)",
			topic.name, topic.kind, topic.unit, topic.totalUnits)
		if err != nil {
			return fmt.Errorf("failed to add %s topic: %w", topic.name, err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("failed to get topic ID for %s: %w", topic.name, err)
		}
		topicIDs[topic.name] = int(id)
	}

	// Create sessions for the past week
	now := time.Now()
	sessions := []struct {
		topicName   string
		daysAgo     int
		startHour   int
		startMinute int
		duration    time.Duration
		notes       string
	}{
		// Go Programming sessions
		{"🐹 Go Programming", 6, 9, 0, 2*time.Hour + 30*time.Minute, "Learning Go basics and syntax"},
		{"🐹 Go Programming", 5, 14, 0, 1*time.Hour + 45*time.Minute, "Working on structs and methods"},
		{"🐹 Go Programming", 4, 10, 30, 3 * time.Hour, "Building a CLI application"},
		{"🐹 Go Programming", 3, 16, 0, 1*time.Hour + 15*time.Minute, "Testing and debugging"},
		{"🐹 Go Programming", 2, 11, 0, 2*time.Hour + 45*time.Minute, "Concurrency patterns"},
		{"🐹 Go Programming", 1, 15, 30, 1*time.Hour + 30*time.Minute, "Working on time tracker project"},
		{"🐹 Go Programming", 0, 9, 0, 2 * time.Hour, "Code review and refactoring"},

		// System Design sessions
		{"🦀 System Design", 6, 11, 0, 1*time.Hour + 30*time.Minute, "Introduction to distributed systems"},
		{"🦀 System Design", 4, 15, 0, 2*time.Hour + 15*time.Minute, "Load balancing strategies"},
		{"🦀 System Design", 3, 13, 0, 1*time.Hour + 45*time.Minute, "Database design patterns"},
		{"🦀 System Design", 1, 17, 0, 1*time.Hour + 20*time.Minute, "Caching mechanisms"},
		{"🦀 System Design", 0, 14, 0, 2*time.Hour + 30*time.Minute, "Microservices architecture"},

		// Algorithms sessions
		{"🧮 Algorithms", 5, 8, 0, 1*time.Hour + 15*time.Minute, "Sorting algorithms review"},
		{"🧮 Algorithms", 4, 19, 0, 1*time.Hour + 45*time.Minute, "Binary search trees"},
		{"🧮 Algorithms", 2, 8, 30, 2*time.Hour + 20*time.Minute, "Dynamic programming problems"},
		{"🧮 Algorithms", 1, 20, 0, 1*time.Hour + 10*time.Minute, "Graph algorithms"},
		{"🧮 Algorithms", 0, 11, 0, 1*time.Hour + 30*time.Minute, "Practice problems"},
	}

	for _, session := range sessions {
		sessionDate := now.AddDate(0, 0, -session.daysAgo)
		startTime := time.Date(sessionDate.Year(), sessionDate.Month(), sessionDate.Day(),
			session.startHour, session.startMinute, 0, 0, sessionDate.Location())
		endTime := startTime.Add(session.duration)

		topicID := topicIDs[session.topicName]
		_, err = db.conn.Exec(`
			INSERT INTO sessions (topic_id, start_at, end_at, notes, expected_duration, minutes) 
			VALUES (?, ?, ?, ?, ?, ?)
		`, topicID, startTime.Format(time.RFC3339), endTime.Format(time.RFC3339),
			session.notes, int(session.duration.Minutes()), int(session.duration.Minutes()))
		if err != nil {
			return fmt.Errorf("failed to add session for %s: %w", session.topicName, err)
		}
	}

	fmt.Println("✅ Database seeded successfully!")
	fmt.Println("   - Added 3 topics: Go Programming, System Design, Algorithms")
	fmt.Println("   - Added 17 sessions across the past week")
	fmt.Println("   - Sessions range from 1h 10m to 3h 0m")
	fmt.Println("   - Total study time: ~32 hours")

	return nil
}
