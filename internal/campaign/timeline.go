package campaign

import (
	"fmt"
	"strings"
	"time"
)

type TimelineEntry struct {
	Kind    string `json:"kind"`
	Detail  string `json:"detail"`
	Elapsed string `json:"elapsed"`
}

func (c *Campaign) Timeline(reference time.Time) []TimelineEntry {
	entries := make([]TimelineEntry, 0, len(c.Events))
	for _, event := range c.Events {
		elapsed := reference.Sub(event.At).Round(time.Millisecond)
		entries = append(entries, TimelineEntry{Kind: event.Kind, Detail: event.Detail, Elapsed: elapsed.String()})
	}
	return entries
}

func (c *Campaign) DescribeState() string {
	parts := []string{string(c.Status), fmt.Sprintf("targets=%d", len(c.Targets)), fmt.Sprintf("segments=%d", len(c.Plan))}
	if len(c.Runs) > 0 {
		parts = append(parts, fmt.Sprintf("runs=%d", len(c.Runs)))
	}
	return strings.Join(parts, " ")
}

func (c *Campaign) EventKinds() []string {
	seen := map[string]bool{}
	kinds := make([]string, 0)
	for _, event := range c.Events {
		if !seen[event.Kind] {
			seen[event.Kind] = true
			kinds = append(kinds, event.Kind)
		}
	}
	return kinds
}
