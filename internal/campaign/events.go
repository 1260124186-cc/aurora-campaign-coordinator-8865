package campaign

import (
	"sort"
	"time"
)

type EventLog struct {
	Events []Event   `json:"events"`
	Count  int       `json:"count"`
	Latest time.Time `json:"latest"`
}

func (c *Campaign) EventLog() EventLog {
	events := append([]Event(nil), c.Events...)
	sort.SliceStable(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	log := EventLog{Events: events, Count: len(events)}
	if len(events) > 0 {
		log.Latest = events[len(events)-1].At
	}
	return log
}
func (c *Campaign) HasEvent(kind string) bool {
	for _, event := range c.Events {
		if event.Kind == kind {
			return true
		}
	}
	return false
}
func (c *Campaign) LastEventDetail() string {
	if len(c.Events) == 0 {
		return ""
	}
	return c.Events[len(c.Events)-1].Detail
}
