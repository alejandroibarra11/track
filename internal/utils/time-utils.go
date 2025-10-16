package utils

import (
	"fmt"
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
