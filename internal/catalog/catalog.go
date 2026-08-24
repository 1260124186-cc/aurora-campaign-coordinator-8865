package catalog

import "sort"

type Entry struct {
	Name            string  `json:"name"`
	RightAscension  float64 `json:"right_ascension"`
	Declination     float64 `json:"declination"`
	Magnitude       float64 `json:"magnitude"`
	RecommendedBand string  `json:"recommended_band"`
}
type Catalog struct{ entries map[string]Entry }

func New() *Catalog {
	return &Catalog{entries: map[string]Entry{"vega": {Name: "vega", RightAscension: 279.2347, Declination: 38.7837, Magnitude: 0.03, RecommendedBand: "g"}, "sirius": {Name: "sirius", RightAscension: 101.2872, Declination: -16.7161, Magnitude: -1.46, RecommendedBand: "r"}, "betelgeuse": {Name: "betelgeuse", RightAscension: 88.7929, Declination: 7.4071, Magnitude: 0.42, RecommendedBand: "i"}, "rigel": {Name: "rigel", RightAscension: 78.6345, Declination: -8.2016, Magnitude: 0.13, RecommendedBand: "u"}, "antares": {Name: "antares", RightAscension: 247.3519, Declination: -26.432, Magnitude: 1.06, RecommendedBand: "z"}}}
}
func (c *Catalog) List() []Entry {
	result := make([]Entry, 0, len(c.entries))
	for _, entry := range c.entries {
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}
func (c *Catalog) Lookup(name string) (Entry, bool) { entry, ok := c.entries[name]; return entry, ok }
func (c *Catalog) FilterBand(band string) []Entry {
	var result []Entry
	for _, entry := range c.entries {
		if entry.RecommendedBand == band {
			result = append(result, entry)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Magnitude < result[j].Magnitude })
	return result
}
