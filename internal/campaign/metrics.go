package campaign

type Metrics struct {
	TargetCount     int `json:"target_count"`
	ExposureSeconds int `json:"exposure_seconds"`
	SuccessfulRuns  int `json:"successful_runs"`
	EventCount      int `json:"event_count"`
}

func (c *Campaign) Metrics() Metrics {
	m := Metrics{TargetCount: len(c.Targets), EventCount: len(c.Events)}
	for _, t := range c.Targets {
		m.ExposureSeconds += t.ExposureSeconds
	}
	for _, r := range c.Runs {
		if r.Status == "success" {
			m.SuccessfulRuns++
		}
	}
	return m
}
func (c *Campaign) IsTerminal() bool        { return c.Status == Completed || c.Status == Sealed }
func (c *Campaign) RequiresAttention() bool { return c.Status == Running && len(c.Runs) < len(c.Plan) }
