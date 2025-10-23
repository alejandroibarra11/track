package track

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/alejandroibarra11/learn-tracker/internal/utils"
	"github.com/spf13/cobra"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Show analytics about your learning progress",
	Long: `Generate an analytics report that aggregates all completed sessions.
It includes totals, per-topic breakdowns, streaks, and daily summaries so you
can understand how your learning is trending.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		tracker, err := core.NewTracker()
		if err != nil {
			return err
		}
		defer tracker.Close()

		days, err := cmd.Flags().GetInt("days")
		if err != nil {
			return err
		}
		csvPath, err := cmd.Flags().GetString("csv")
		if err != nil {
			return err
		}
		report, err := tracker.GetAnalyticsReport()
		if err != nil {
			return err
		}

		hasSessions := report.TotalSessions > 0
		hasProgress := len(report.ProgressLogs) > 0

		if !hasSessions && !hasProgress {
			fmt.Println("No historical data found yet. Start tracking sessions or add progress logs.")
			if csvPath != "" {
				if err := exportReportCSV(csvPath, report); err != nil {
					return err
				}
				if csvPath != "-" {
					fmt.Printf("CSV export saved to %s\n", csvPath)
				}
			}
			return nil
		}

		fmt.Println("📊 Learning Analytics Report")
		fmt.Println("----------------------------")

		if hasSessions {
			fmt.Printf("Sessions tracked: %d\n", report.TotalSessions)
			fmt.Printf("Unique topics:    %d\n", report.UniqueTopics)
			fmt.Printf("Total time:       %s\n", utils.FormatDuration(report.TotalDuration))
			fmt.Printf("Average/session:  %s\n", utils.FormatDuration(report.AverageSessionDuration))
			fmt.Printf("Active days:      %d (%.2f sessions/day, %s avg/day)\n",
				report.ActiveDays,
				report.AverageSessionsPerDay,
				utils.FormatDuration(report.AverageDurationPerDay),
			)
			fmt.Printf("Calendar span:    %d days (%s → %s)\n",
				report.TotalCalendarSpanDays,
				report.FirstSession.Format("2006-01-02"),
				report.LastSession.Format("2006-01-02"),
			)
			fmt.Printf("Streaks:          current %d days · best %d days\n", report.CurrentStreak, report.LongestStreak)
			if report.LastSessionOccurredToday {
				fmt.Println("Last session:     Today")
			} else {
				fmt.Printf("Last session:     %s\n", report.LastSession.Format("Mon 2006-01-02 15:04"))
			}
			fmt.Println()
		} else {
			fmt.Println("No completed sessions yet. Use `track start` and `track stop` to measure your learning time.")
			fmt.Println()
		}

		if hasSessions {
			fmt.Println("🎯 Topic Breakdown")
			fmt.Println("------------------")
			for _, topic := range report.TopicSummaries {
				lastSeen := "n/a"
				if !topic.LastSession.IsZero() {
					lastSeen = topic.LastSession.Format("2006-01-02")
				}
				share := math.Round(topic.Share*10) / 10
				fmt.Printf("• %-20s total %s (%d sessions, avg %s, %.1f%%, last %s)\n",
					topic.Name,
					utils.FormatDuration(topic.TotalDuration),
					topic.SessionCount,
					utils.FormatDuration(topic.AverageDuration),
					share,
					lastSeen,
				)
			}
			fmt.Println()

			fmt.Println("⏱️  Longest & Shortest Sessions")
			fmt.Println("-------------------------------")
			fmt.Printf("Longest : %s (%s, %s)\n",
				report.LongestSession.Topic,
				humanSessionRange(report.LongestSession.StartAt, report.LongestSession.EndAt),
				utils.FormatDuration(report.LongestSession.ActualDuration),
			)
			fmt.Printf("Shortest: %s (%s, %s)\n",
				report.ShortestCompletedSession.Topic,
				humanSessionRange(report.ShortestCompletedSession.StartAt, report.ShortestCompletedSession.EndAt),
				utils.FormatDuration(report.ShortestCompletedSession.ActualDuration),
			)
			fmt.Println()

			fmt.Println("🗓️  Daily Summary")
			fmt.Println("-----------------")
			daily := report.DailySummaries
			if days > 0 && len(daily) > days {
				daily = daily[len(daily)-days:]
			}
			sort.Slice(daily, func(i, j int) bool {
				return daily[i].Date.Before(daily[j].Date)
			})
			for _, day := range daily {
				label := day.Date.Format("Mon 02 Jan")
				fmt.Printf("%s  • %d sessions  • %s\n",
					label,
					day.SessionCount,
					utils.FormatDuration(day.TotalDuration),
				)
			}
			fmt.Println()
		}

		fmt.Println("📈 Progress Logs")
		fmt.Println("----------------")
		if !hasProgress {
			fmt.Println("No progress logs recorded yet. Use them to track units (pages, exercises, etc.).")
		} else {
			fmt.Printf("Entries logged:   %d\n", len(report.ProgressLogs))
			fmt.Printf("Total units:      %d\n", report.TotalUnitsLogged)
			fmt.Printf("Average/entry:    %.2f\n", report.AverageUnitsPerLog)
			fmt.Printf("Active days:      %d (%.2f units/day)\n", report.ProgressActiveDays, report.AverageUnitsPerActiveDay)
			fmt.Println()
			fmt.Println("By topic:")
			for _, summary := range report.ProgressTopicSummaries {
				last := "n/a"
				if !summary.LastEntry.IsZero() {
					last = summary.LastEntry.Format("2006-01-02")
				}
				fmt.Printf("• %-20s %d units (%d logs, avg %.1f, last %s)\n",
					summary.Topic,
					summary.TotalUnits,
					summary.EntryCount,
					summary.AveragePerEntry,
					last,
				)
			}
			fmt.Println()
			fmt.Println("Progress by day:")
			progressDaily := report.ProgressDailySummaries
			if days > 0 && len(progressDaily) > days {
				progressDaily = progressDaily[len(progressDaily)-days:]
			}
			for _, day := range progressDaily {
				fmt.Printf("%s  • %d units\n",
					day.Date.Format("Mon 02 Jan"),
					day.TotalUnits,
				)
			}
		}

		if csvPath != "" {
			if err := exportReportCSV(csvPath, report); err != nil {
				return err
			}
			if csvPath != "-" {
				fmt.Println()
				fmt.Printf("CSV export saved to %s\n", csvPath)
			}
		}

		return nil
	},
}

func init() {
	reportCmd.Flags().Int("days", 14, "Limit daily summary to the most recent N days (0 for all)")
	reportCmd.Flags().String("csv", "", "Write a CSV export to the given path (use '-' for stdout)")
	rootCmd.AddCommand(reportCmd)
}

func exportReportCSV(path string, report core.AnalyticsReport) error {
	var (
		writer io.Writer
		file   *os.File
		err    error
	)

	if path == "-" {
		writer = os.Stdout
	} else {
		if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("failed to create directory for %s: %w", path, err)
		}
		file, err = os.Create(path)
		if err != nil {
			return fmt.Errorf("failed to create %s: %w", path, err)
		}
		defer file.Close()
		writer = file
	}

	csvWriter := csv.NewWriter(writer)
	defer csvWriter.Flush()

	header := []string{
		"type",
		"topic",
		"date",
		"start_at",
		"start_at_local",
		"end_at",
		"end_at_local",
		"duration_minutes",
		"expected_minutes",
		"notes",
		"units_done",
	}
	if err := csvWriter.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	for _, session := range report.Sessions {
		durationMinutes := fmt.Sprintf("%.2f", session.ActualDuration.Minutes())
		expectedMinutes := ""
		if session.ExpectedDuration > 0 {
			expectedMinutes = fmt.Sprintf("%.2f", session.ExpectedDuration.Minutes())
		}
		startHuman, endHuman := humanSessionEndpoints(session.StartAt, session.EndAt)
		record := []string{
			"session",
			session.Topic,
			session.StartAt.Format("2006-01-02"),
			session.StartAt.Format(time.RFC3339),
			startHuman,
			session.EndAt.Format(time.RFC3339),
			endHuman,
			durationMinutes,
			expectedMinutes,
			session.Notes,
			"",
		}
		if err := csvWriter.Write(record); err != nil {
			return fmt.Errorf("failed to write session record: %w", err)
		}
	}

	for _, log := range report.ProgressLogs {
		record := []string{
			"progress_log",
			log.Topic,
			log.Date.Format("2006-01-02"),
			"",
			"",
			"",
			"",
			"",
			"",
			"",
			strconv.Itoa(log.UnitsDone),
		}
		if err := csvWriter.Write(record); err != nil {
			return fmt.Errorf("failed to write progress log record: %w", err)
		}
	}

	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil {
		return fmt.Errorf("failed to finish CSV export: %w", err)
	}

	return nil
}

func humanSessionRange(startUTC, endUTC time.Time) string {
	startStr := humanTimestamp(startUTC)
	if startStr == "" {
		return "start time unknown"
	}

	if endUTC.IsZero() {
		return startStr
	}

	end := endUTC.In(time.Local)
	start := startUTC.In(time.Local)
	if sameDay(start, end) {
		return fmt.Sprintf("%s → %s", startStr, end.Format("03:04 PM"))
	}

	return fmt.Sprintf("%s → %s", startStr, end.Format("Mon 02 Jan 03:04 PM"))
}

func humanTimestamp(ts time.Time) string {
	if ts.IsZero() {
		return ""
	}
	return ts.In(time.Local).Format("Mon 02 Jan 03:04 PM")
}

func humanSessionEndpoints(startUTC, endUTC time.Time) (string, string) {
	return humanTimestamp(startUTC), humanTimestamp(endUTC)
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}
