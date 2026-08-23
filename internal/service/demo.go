package service

import "aurora-campaign-coordinator/internal/campaign"

func (s *Service) DemoCompose() (*campaign.Campaign, error) {
	c, err := s.Create("Aurora deep field")
	if err != nil {
		return nil, err
	}
	for _, t := range []campaign.Target{{Name: "vega", RightAscension: 279.2347, Declination: 38.7837, Priority: 1, ExposureSeconds: 20, Band: "g"}, {Name: "sirius", RightAscension: 101.2872, Declination: -16.7161, Priority: 2, ExposureSeconds: 30, Band: "r"}} {
		c, err = s.AddTarget(c.ID, t)
		if err != nil {
			return nil, err
		}
	}
	return c, nil
}
func (s *Service) DemoCompile() (*campaign.Campaign, error) {
	c, err := s.DemoCompose()
	if err != nil {
		return nil, err
	}
	return s.Compile(c.ID, true)
}
func (s *Service) DemoExecuteSeal() (*campaign.Campaign, string, error) {
	c, err := s.DemoCompile()
	if err != nil {
		return nil, "", err
	}
	if c, err = s.Execute(c.ID); err != nil {
		return nil, "", err
	}
	c, artifact, err := s.Seal(c.ID)
	return c, artifact.Digest, err
}
