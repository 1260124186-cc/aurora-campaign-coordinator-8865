package service

import "fmt"

func errCampaignMissing(id string) error { return fmt.Errorf("campaign %s not found", id) }
