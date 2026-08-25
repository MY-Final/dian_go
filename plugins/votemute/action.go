package votemute

import (
	"strconv"
	"strings"
)

const actionNamespace = "votemute:v1"

func action(kind string, args ...string) string {
	parts := append([]string{actionNamespace, kind}, args...)
	return strings.Join(parts, ":")
}

func parseAction(value string) (string, []string, bool) {
	parts := strings.Split(value, ":")
	if len(parts) < 3 || parts[0]+":"+parts[1] != actionNamespace || parts[2] == "" {
		return "", nil, false
	}
	return parts[2], parts[3:], true
}

func pageAction(kind string, page int) string {
	return action(kind, strconv.Itoa(page))
}

func parsePage(value string) (int, bool) {
	page, err := strconv.Atoi(value)
	return page, err == nil && page >= 0
}
