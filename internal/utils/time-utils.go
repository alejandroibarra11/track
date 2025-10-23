package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func FormatDuration(duration time.Duration) string {
	if duration.Minutes() < 60 {
		return fmt.Sprintf("%d minutes %d seconds", int(duration.Minutes()), int(duration.Seconds())%60)
	}
	if duration.Hours() < 24 {
		return fmt.Sprintf("%d hours %d minutes", int(duration.Hours()), int(duration.Minutes())%60)
	}
	return fmt.Sprintf("%d days %d hours %d minutes", int(duration.Hours())/24, int(duration.Hours())%24, int(duration.Minutes())%60)
}

// ParseExpectedDurationInput interprets user input for expected session duration.
// It accepts plain minute values (e.g. "25"), values with an optional trailing
// "m" (e.g. "25m"), and keywords such as "manual"/"indefinite" to indicate
// a session that should continue until it is manually stopped.
func ParseExpectedDurationInput(input string) (duration time.Duration, manual bool, err error) {
	normalized := strings.TrimSpace(strings.ToLower(input))
	if normalized == "" {
		return 0, true, nil
	}

	switch normalized {
	case "manual", "indefinite", "infinite", "open", "sin limite", "manual-stop", "manual_stop", "none":
		return 0, true, nil
	}

	if strings.HasSuffix(normalized, "m") {
		normalized = strings.TrimSuffix(normalized, "m")
	}

	minutes, convErr := strconv.Atoi(normalized)
	if convErr != nil {
		return 0, false, fmt.Errorf("invalid duration %q: enter minutes or 'manual'", input)
	}
	if minutes < 0 {
		return 0, false, fmt.Errorf("invalid duration %q: minutes cannot be negative", input)
	}
	if minutes == 0 {
		return 0, true, nil
	}

	return time.Duration(minutes) * time.Minute, false, nil
}
