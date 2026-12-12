package newrelic

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const maxTelemetryDurationDays = 90
const maxTailLogsLimit = 200

var telemetryDurationPattern = regexp.MustCompile(`^([1-9][0-9]*) (minute|minutes|hour|hours|day|days|week|weeks)$`)

func telemetryDuration(value, defaultValue string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = defaultValue
	}
	matches := telemetryDurationPattern.FindStringSubmatch(value)
	if len(matches) != 3 {
		return "", fmt.Errorf("duration must be a positive number of minutes, hours, days, or weeks")
	}
	amount, err := strconv.ParseInt(matches[1], 10, 32)
	if err != nil {
		return "", fmt.Errorf("duration is too large")
	}
	unit := strings.ToLower(matches[2])
	minutes := amount
	switch unit {
	case "hour", "hours":
		minutes *= 60
	case "day", "days":
		minutes *= 24 * 60
	case "week", "weeks":
		minutes *= 7 * 24 * 60
	}
	if minutes > maxTelemetryDurationDays*24*60 {
		return "", fmt.Errorf("duration must not exceed %d days", maxTelemetryDurationDays)
	}
	return fmt.Sprintf("%d %s", amount, unit), nil
}

func tailLogsLimit(args map[string]interface{}) (int, error) {
	value, exists := args["limit"]
	if !exists || value == nil {
		return 50, nil
	}
	var limit float64
	switch value := value.(type) {
	case float64:
		limit = value
	case int:
		limit = float64(value)
	default:
		return 0, fmt.Errorf("limit must be a positive integer")
	}
	if math.IsNaN(limit) || math.IsInf(limit, 0) || limit < 1 || math.Trunc(limit) != limit {
		return 0, fmt.Errorf("limit must be a positive integer")
	}
	if limit > maxTailLogsLimit {
		limit = maxTailLogsLimit
	}
	return int(limit), nil
}
