package service

import "time"

type Health struct {
	Status     string    `json:"status"`
	CheckedAt  time.Time `json:"checked_at"`
	Instrument string    `json:"instrument"`
}

func (s *Service) Health() Health {
	return Health{Status: "ready", CheckedAt: time.Now().UTC(), Instrument: s.profile.Name}
}
func (s *Service) Capacity() int     { return s.profile.NightCapacitySeconds }
func (s *Service) Latitude() float64 { return s.latitude }
