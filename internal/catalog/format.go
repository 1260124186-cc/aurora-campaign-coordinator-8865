package catalog

import (
	"fmt"
	"strings"
)

func Format(entry Entry) string {
	return fmt.Sprintf("%s ra=%.4f dec=%.4f band=%s", entry.Name, entry.RightAscension, entry.Declination, entry.RecommendedBand)
}
func Names(entries []Entry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	return names
}
func Contains(entries []Entry, name string) bool {
	for _, entry := range entries {
		if strings.EqualFold(entry.Name, name) {
			return true
		}
	}
	return false
}
func Brightest(entries []Entry) (Entry, bool) {
	if len(entries) == 0 {
		return Entry{}, false
	}
	best := entries[0]
	for _, entry := range entries[1:] {
		if entry.Magnitude < best.Magnitude {
			best = entry
		}
	}
	return best, true
}
