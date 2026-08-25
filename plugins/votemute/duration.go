package votemute

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func parseDuration(content, command string, fallback time.Duration) (time.Duration, error) {
	rest := strings.TrimSpace(strings.TrimPrefix(content, command))
	if rest == "" {
		return fallback, nil
	}
	fields := strings.Fields(rest)
	value := fields[len(fields)-1]
	if strings.HasPrefix(value, "@") {
		return fallback, nil
	}
	if number, err := strconv.ParseInt(value, 10, 64); err == nil {
		if number > int64(maxMuteDuration/time.Minute) {
			return 0, fmt.Errorf("mute duration out of range")
		}
		duration := time.Duration(number) * time.Minute
		return duration, validateDuration(duration)
	}
	if strings.HasSuffix(value, "d") {
		number, err := strconv.ParseFloat(strings.TrimSuffix(value, "d"), 64)
		if err != nil {
			return 0, err
		}
		duration := time.Duration(number * float64(24*time.Hour))
		return duration, validateDuration(duration)
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}
	return duration, validateDuration(duration)
}

func validateDuration(duration time.Duration) error {
	if duration <= 0 || duration > maxMuteDuration {
		return fmt.Errorf("mute duration out of range")
	}
	return nil
}

func formatDuration(duration time.Duration) string {
	if duration%(24*time.Hour) == 0 {
		return strconv.Itoa(int(duration/(24*time.Hour))) + "天"
	}
	if duration%time.Hour == 0 {
		return strconv.Itoa(int(duration/time.Hour)) + "小时"
	}
	if duration%time.Minute == 0 {
		return strconv.Itoa(int(duration/time.Minute)) + "分钟"
	}
	return duration.String()
}
