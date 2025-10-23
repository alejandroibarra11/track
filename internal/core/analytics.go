package core

import (
	"sort"
	"time"

	database "github.com/alejandroibarra11/learn-tracker/internal/db"
)

type TopicSummary struct {
	Name            string
	SessionCount    int
	TotalDuration   time.Duration
	AverageDuration time.Duration
	LastSession     time.Time
	Share           float64
}

type DailySummary struct {
	Date          time.Time
	SessionCount  int
	TotalDuration time.Duration
}

type ProgressTopicSummary struct {
	Topic           string
	TotalUnits      int
	EntryCount      int
	AveragePerEntry float64
	LastEntry       time.Time
}

type ProgressDailySummary struct {
	Date       time.Time
	TotalUnits int
}

type AnalyticsReport struct {
	TotalSessions            int
	TotalDuration            time.Duration
	UniqueTopics             int
	FirstSession             time.Time
	LastSession              time.Time
	AverageSessionDuration   time.Duration
	ActiveDays               int
	TotalCalendarSpanDays    int
	AverageSessionsPerDay    float64
	AverageDurationPerDay    time.Duration
	CurrentStreak            int
	LongestStreak            int
	TopicSummaries           []TopicSummary
	DailySummaries           []DailySummary
	LongestSession           database.Session
	ShortestCompletedSession database.Session
	LastSessionOccurredToday bool
	Sessions                 []database.Session
	ProgressLogs             []database.ProgressLog
	TotalUnitsLogged         int
	ProgressActiveDays       int
	AverageUnitsPerLog       float64
	AverageUnitsPerActiveDay float64
	ProgressTopicSummaries   []ProgressTopicSummary
	ProgressDailySummaries   []ProgressDailySummary
}

func (t *Tracker) GetAnalyticsReport() (AnalyticsReport, error) {
	sessions, err := t.store.GetAllSessions()
	if err != nil {
		return AnalyticsReport{}, err
	}
	report := AnalyticsReport{}
	if len(sessions) == 0 {
		progressLogs, err := t.store.GetAllProgressLogs()
		if err != nil {
			return AnalyticsReport{}, err
		}
		report.ProgressLogs = progressLogs
		report.ProgressTopicSummaries, report.ProgressDailySummaries, report.TotalUnitsLogged,
			report.ProgressActiveDays, report.AverageUnitsPerLog, report.AverageUnitsPerActiveDay = buildProgressSummaries(progressLogs)
		return report, nil
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].StartAt.Before(sessions[j].StartAt)
	})

	normalizeDay := func(ts time.Time) time.Time {
		local := ts.In(time.Local)
		return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	}

	type topicAccumulator struct {
		totalDuration time.Duration
		sessionCount  int
		lastSession   time.Time
	}
	type dayAccumulator struct {
		date         time.Time
		total        time.Duration
		sessionCount int
	}

	topicStats := make(map[string]*topicAccumulator)
	dailyStats := make(map[time.Time]*dayAccumulator)
	totalDuration := time.Duration(0)
	longestSession := sessions[0]
	shortestSession := sessions[0]
	uniqueTopics := make(map[string]struct{})

	for _, session := range sessions {
		duration := session.ActualDuration
		if duration <= 0 && !session.StartAt.IsZero() && !session.EndAt.IsZero() {
			duration = session.EndAt.Sub(session.StartAt)
		}
		session.ActualDuration = duration
		totalDuration += duration

		if duration > longestSession.ActualDuration {
			longestSession = session
		}
		if shortestSession.ActualDuration == 0 || duration < shortestSession.ActualDuration {
			shortestSession = session
		}

		acc, ok := topicStats[session.Topic]
		if !ok {
			acc = &topicAccumulator{}
			topicStats[session.Topic] = acc
		}
		acc.totalDuration += duration
		acc.sessionCount++
		if session.EndAt.After(acc.lastSession) {
			acc.lastSession = session.EndAt
		}
		uniqueTopics[session.Topic] = struct{}{}

		dayKey := normalizeDay(session.StartAt)
		dayAcc, ok := dailyStats[dayKey]
		if !ok {
			dayAcc = &dayAccumulator{date: dayKey}
			dailyStats[dayKey] = dayAcc
		}
		dayAcc.total += duration
		dayAcc.sessionCount++
	}

	report.Sessions = sessions

	// Build topic summaries sorted by total time desc
	topicSummaries := make([]TopicSummary, 0, len(topicStats))
	for name, acc := range topicStats {
		avg := time.Duration(0)
		if acc.sessionCount > 0 {
			avg = time.Duration(int64(acc.totalDuration) / int64(acc.sessionCount))
		}
		share := 0.0
		if totalDuration > 0 {
			share = float64(acc.totalDuration) / float64(totalDuration) * 100
		}
		topicSummaries = append(topicSummaries, TopicSummary{
			Name:            name,
			SessionCount:    acc.sessionCount,
			TotalDuration:   acc.totalDuration,
			AverageDuration: avg,
			LastSession:     acc.lastSession,
			Share:           share,
		})
	}
	sort.Slice(topicSummaries, func(i, j int) bool {
		if topicSummaries[i].TotalDuration == topicSummaries[j].TotalDuration {
			return topicSummaries[i].Name < topicSummaries[j].Name
		}
		return topicSummaries[i].TotalDuration > topicSummaries[j].TotalDuration
	})

	// Build daily summaries sorted asc
	dailySummaries := make([]DailySummary, 0, len(dailyStats))
	dayKeys := make([]time.Time, 0, len(dailyStats))
	for day, acc := range dailyStats {
		dailySummaries = append(dailySummaries, DailySummary{
			Date:          acc.date,
			SessionCount:  acc.sessionCount,
			TotalDuration: acc.total,
		})
		dayKeys = append(dayKeys, day)
	}
	sort.Slice(dailySummaries, func(i, j int) bool {
		return dailySummaries[i].Date.Before(dailySummaries[j].Date)
	})
	sort.Slice(dayKeys, func(i, j int) bool {
		return dayKeys[i].Before(dayKeys[j])
	})

	longestStreak := 0
	currentStreak := 0
	if len(dayKeys) > 0 {
		// Longest streak
		tempStreak := 0
		prevDay := time.Time{}
		for _, day := range dayKeys {
			if tempStreak == 0 {
				tempStreak = 1
			} else if day.Equal(prevDay.AddDate(0, 0, 1)) {
				tempStreak++
			} else if day.After(prevDay) {
				tempStreak = 1
			}
			if tempStreak > longestStreak {
				longestStreak = tempStreak
			}
			prevDay = day
		}
		// Current streak (ending on most recent session day)
		currentStreak = 1
		for i := len(dayKeys) - 1; i > 0; i-- {
			if dayKeys[i].Equal(dayKeys[i-1].AddDate(0, 0, 1)) {
				currentStreak++
			} else {
				break
			}
		}
	}

	activeDays := len(dayKeys)
	totalSessions := len(sessions)
	avgSessionDuration := time.Duration(int64(totalDuration) / int64(totalSessions))
	avgDurationPerDay := time.Duration(0)
	avgSessionsPerDay := 0.0
	if activeDays > 0 {
		avgDurationPerDay = time.Duration(int64(totalDuration) / int64(activeDays))
		avgSessionsPerDay = float64(totalSessions) / float64(activeDays)
	}

	firstSession := sessions[0].StartAt
	lastSession := sessions[len(sessions)-1].EndAt
	firstDay := normalizeDay(firstSession)
	lastDay := normalizeDay(lastSession)
	calendarSpanDays := 1
	if !firstDay.IsZero() && !lastDay.IsZero() {
		calendarSpanDays = int(lastDay.Sub(firstDay).Hours()/24) + 1
	}

	report.TotalSessions = totalSessions
	report.TotalDuration = totalDuration
	report.UniqueTopics = len(uniqueTopics)
	report.FirstSession = firstSession
	report.LastSession = lastSession
	report.AverageSessionDuration = avgSessionDuration
	report.ActiveDays = activeDays
	report.TotalCalendarSpanDays = calendarSpanDays
	report.AverageSessionsPerDay = avgSessionsPerDay
	report.AverageDurationPerDay = avgDurationPerDay
	report.CurrentStreak = currentStreak
	report.LongestStreak = longestStreak
	report.TopicSummaries = topicSummaries
	report.DailySummaries = dailySummaries
	report.LongestSession = longestSession
	report.ShortestCompletedSession = shortestSession
	report.LastSessionOccurredToday = normalizeDay(time.Now()).Equal(lastDay)

	progressLogs, err := t.store.GetAllProgressLogs()
	if err != nil {
		return AnalyticsReport{}, err
	}
	report.ProgressLogs = progressLogs
	progressTopics, progressDaily, totalUnits, progressActiveDays, avgPerLog, avgPerDay := buildProgressSummaries(progressLogs)
	report.ProgressTopicSummaries = progressTopics
	report.ProgressDailySummaries = progressDaily
	report.TotalUnitsLogged = totalUnits
	report.ProgressActiveDays = progressActiveDays
	report.AverageUnitsPerLog = avgPerLog
	report.AverageUnitsPerActiveDay = avgPerDay

	return report, nil
}

func buildProgressSummaries(logs []database.ProgressLog) (
	[]ProgressTopicSummary,
	[]ProgressDailySummary,
	int,
	int,
	float64,
	float64,
) {
	if len(logs) == 0 {
		return nil, nil, 0, 0, 0, 0
	}
	topicStats := make(map[string]*ProgressTopicSummary)
	dailyTotals := make(map[time.Time]int)
	totalUnits := 0

	for _, log := range logs {
		totalUnits += log.UnitsDone

		topicSummary, exists := topicStats[log.Topic]
		if !exists {
			topicSummary = &ProgressTopicSummary{Topic: log.Topic}
			topicStats[log.Topic] = topicSummary
		}
		topicSummary.TotalUnits += log.UnitsDone
		topicSummary.EntryCount++
		if log.Date.After(topicSummary.LastEntry) {
			topicSummary.LastEntry = log.Date
		}

		day := time.Date(log.Date.Year(), log.Date.Month(), log.Date.Day(), 0, 0, 0, 0, time.UTC)
		dailyTotals[day] += log.UnitsDone
	}

	progressTopics := make([]ProgressTopicSummary, 0, len(topicStats))
	for _, summary := range topicStats {
		if summary.EntryCount > 0 {
			summary.AveragePerEntry = float64(summary.TotalUnits) / float64(summary.EntryCount)
		}
		progressTopics = append(progressTopics, *summary)
	}
	sort.Slice(progressTopics, func(i, j int) bool {
		if progressTopics[i].TotalUnits == progressTopics[j].TotalUnits {
			return progressTopics[i].Topic < progressTopics[j].Topic
		}
		return progressTopics[i].TotalUnits > progressTopics[j].TotalUnits
	})

	progressDaily := make([]ProgressDailySummary, 0, len(dailyTotals))
	for day, total := range dailyTotals {
		progressDaily = append(progressDaily, ProgressDailySummary{
			Date:       day,
			TotalUnits: total,
		})
	}
	sort.Slice(progressDaily, func(i, j int) bool {
		return progressDaily[i].Date.Before(progressDaily[j].Date)
	})

	progressActiveDays := len(dailyTotals)
	avgPerLog := 0.0
	avgPerDay := 0.0
	if len(logs) > 0 {
		avgPerLog = float64(totalUnits) / float64(len(logs))
	}
	if progressActiveDays > 0 {
		avgPerDay = float64(totalUnits) / float64(progressActiveDays)
	}

	return progressTopics, progressDaily, totalUnits, progressActiveDays, avgPerLog, avgPerDay
}
