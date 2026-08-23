package archive

import "time"

type RetentionPolicy struct {
	Days      int  `json:"days"`
	Immutable bool `json:"immutable"`
}

func DefaultRetention() RetentionPolicy { return RetentionPolicy{Days: 365, Immutable: true} }
func ExpiresAt(created time.Time, policy RetentionPolicy) time.Time {
	return created.Add(time.Duration(policy.Days) * 24 * time.Hour)
}
func IsExpired(created, now time.Time, policy RetentionPolicy) bool {
	return now.After(ExpiresAt(created, policy))
}
func Remaining(created, now time.Time, policy RetentionPolicy) time.Duration {
	return ExpiresAt(created, policy).Sub(now)
}
