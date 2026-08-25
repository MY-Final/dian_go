package votemute

import (
	"strconv"
	"strings"
	"time"
)

const (
	defaultThreshold    = 3
	defaultVoteWindow   = 5 * time.Minute
	defaultMuteDuration = 10 * time.Minute
	defaultAsyncTimeout = 30 * time.Second
	maxMuteDuration     = 30 * 24 * time.Hour
)

type Config struct {
	Threshold    int
	VoteWindow   time.Duration
	MuteDuration time.Duration
}

func defaultConfig() Config {
	return Config{Threshold: defaultThreshold, VoteWindow: defaultVoteWindow, MuteDuration: defaultMuteDuration}
}

func loadConfig(values map[string]any) Config {
	config := defaultConfig()
	if value, ok := intValue(values["threshold"]); ok && value >= defaultThreshold {
		config.Threshold = value
	}
	if value, ok := durationValue(values["vote_window"]); ok && value > 0 {
		config.VoteWindow = value
	}
	if value, ok := durationValue(values["mute_duration"]); ok && validateDuration(value) == nil {
		config.MuteDuration = value
	}
	return config
}

func intValue(value any) (int, bool) {
	switch value := value.(type) {
	case int:
		return value, true
	case int64:
		return int(value), true
	case float64:
		return int(value), value == float64(int(value))
	case string:
		parsed, err := strconv.Atoi(value)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func durationValue(value any) (time.Duration, bool) {
	text, ok := value.(string)
	if !ok {
		return 0, false
	}
	if strings.HasSuffix(text, "d") {
		number, err := strconv.ParseFloat(strings.TrimSuffix(text, "d"), 64)
		if err != nil {
			return 0, false
		}
		return time.Duration(number * float64(24*time.Hour)), true
	}
	duration, err := time.ParseDuration(text)
	return duration, err == nil
}
