package catalog

import "math"

func Visible(entry Entry, latitude float64) bool {
	if latitude < -90 || latitude > 90 {
		return false
	}
	altitude := 90 - math.Abs(latitude-entry.Declination)
	return altitude > 15
}
func Airmass(entry Entry, latitude float64) float64 {
	altitude := 90 - math.Abs(latitude-entry.Declination)
	if altitude <= 0 {
		return 99
	}
	return 1 + (90-altitude)/90
}
func Rank(entries []Entry, latitude float64) []Entry {
	out := append([]Entry(nil), entries...)
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if Airmass(out[j], latitude) < Airmass(out[i], latitude) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}
