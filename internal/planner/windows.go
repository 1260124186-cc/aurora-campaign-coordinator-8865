package planner

import (
	"fmt"
	"time"

	"aurora-campaign-coordinator/internal/campaign"
)

type Window struct {
	TargetName string    `json:"target_name"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Sequence   int       `json:"sequence"`
}

func BuildWindows(segments []campaign.ObservationSegment, start time.Time) []Window {
	windows := make([]Window, 0, len(segments))
	cursor := start.UTC()
	for _, segment := range segments {
		duration := time.Duration(segment.ExposureSeconds) * time.Second
		window := Window{TargetName: segment.TargetName, Start: cursor, End: cursor.Add(duration), Sequence: segment.Sequence}
		windows = append(windows, window)
		cursor = window.End.Add(5 * time.Second)
	}
	return windows
}

func WindowDuration(windows []Window) time.Duration {
	if len(windows) == 0 {
		return 0
	}
	return windows[len(windows)-1].End.Sub(windows[0].Start)
}

func ValidateWindows(windows []Window) error {
	for index, window := range windows {
		if !window.End.After(window.Start) {
			return fmt.Errorf("window %d has invalid duration", index+1)
		}
		if index > 0 && window.Start.Before(windows[index-1].End) {
			return fmt.Errorf("window %d overlaps previous window", index+1)
		}
	}
	return nil
}

func WindowForTarget(windows []Window, target string) (Window, bool) {
	for _, window := range windows {
		if window.TargetName == target {
			return window, true
		}
	}
	return Window{}, false
}
