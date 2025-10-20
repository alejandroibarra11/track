package core

import (
	"sort"
	"time"

	database "github.com/alejandroibarra11/learn-tracker/internal/db"
)

type Tracker struct {
	store *database.DB
}

type LastSessionInfo struct {
	Topic    string
	Duration time.Duration
	EndedAt  time.Time
}

type MenuTimes struct {
	TodaySessions      map[string]time.Duration
	WeekSessions       map[string]time.Duration
	TotalTodayDuration time.Duration
	TotalWeekDuration  time.Duration
	WeekStreak         int
	WeekTopics         []string
	LastSession        *LastSessionInfo
}

func NewTracker() (*Tracker, error) {
	store, err := database.InitDB()
	if err != nil {
		return nil, err
	}
	return &Tracker{store: store}, nil
}

func (t *Tracker) Close() {
	t.store.Close()
}

func (t *Tracker) StartSession(topic string, notes string, expectedDuration time.Duration) error {
	return t.store.StartSession(topic, notes, expectedDuration)
}

func (t *Tracker) StopLastSession() {
	t.store.StopLastSession()
}

func (t *Tracker) GetAllSessions() []database.Session {
	sessions, err := t.store.GetAllSessions()
	if err != nil {
		panic(err)
	}
	return sessions
}

func (t *Tracker) GetActiveSession() (*database.Session, error) {
	return t.store.GetActiveSession()
}

func (t *Tracker) AddTopic(name string, skill string) error {
	return t.store.AddTopic(name, skill, "none", 0)
}

func (t *Tracker) GetTopics() ([]database.Topic, error) {
	return t.store.GetTopics()
}

func (t *Tracker) SeedDatabase() error {
	return t.store.SeedDatabase()
}

func (t *Tracker) GetTotalWeekSummaryByDay() ([]time.Duration, error) {
	return t.store.GetTotalWeekSummaryByDay()
}

func (t *Tracker) GetMenuTimes() (MenuTimes, error) {
	menuTimes, err := t.store.GetMenuTimes()
	if err != nil {
		return MenuTimes{}, err
	}
	lastSession, err := t.store.GetLastCompletedSession()
	if err != nil {
		return MenuTimes{}, err
	}
	var lastSessionInfo *LastSessionInfo
	if lastSession != nil {
		duration := lastSession.ActualDuration
		if duration == 0 && !lastSession.EndAt.IsZero() && !lastSession.StartAt.IsZero() {
			duration = lastSession.EndAt.Sub(lastSession.StartAt)
		}
		lastSessionInfo = &LastSessionInfo{
			Topic:    lastSession.Topic,
			Duration: duration,
			EndedAt:  lastSession.EndAt,
		}
	}
	totalTodayDuration := time.Duration(0)
	for _, duration := range menuTimes.TodaySessions {
		totalTodayDuration += duration
	}
	totalWeekDuration := time.Duration(0)
	for _, duration := range menuTimes.WeekSessions {
		totalWeekDuration += duration
	}
	weekTopics := make([]string, 0)
	for topic := range menuTimes.WeekSessions {
		weekTopics = append(weekTopics, topic)
	}
	sort.Strings(weekTopics)
	return MenuTimes{
		TodaySessions:      menuTimes.TodaySessions,
		WeekSessions:       menuTimes.WeekSessions,
		TotalTodayDuration: totalTodayDuration,
		TotalWeekDuration:  totalWeekDuration,
		WeekStreak:         menuTimes.WeekStreak,
		WeekTopics:         weekTopics,
		LastSession:        lastSessionInfo,
	}, nil
}
