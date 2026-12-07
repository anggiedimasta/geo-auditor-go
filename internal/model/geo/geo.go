package geo


type GeoCheck struct {
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Weight   int    `json:"weight"`
	Detail   string `json:"detail"`
	Category string `json:"category"`
	Priority string `json:"priority"`
	HowToFix string `json:"howToFix,omitempty"`
}

type GeoCategory struct {
	Name       string     `json:"name"`
	Score      int        `json:"score"`
	MaxScore   int        `json:"maxScore"`
	Percentage int        `json:"percentage"`
	Checks     []GeoCheck `json:"checks"`
}

type GeoReport struct {
	URL         string        `json:"url"`
	Score       int           `json:"score"`
	MaxScore    int           `json:"maxScore"`
	Percentage  int           `json:"percentage"`
	Grade       string        `json:"grade"`
	Categories  []GeoCategory `json:"categories"`
	Checks      []GeoCheck    `json:"checks"`
	Fixes       []string      `json:"fixes"`
}

type AuditRequest struct {
	URL string `json:"url" query:"url" form:"url"`
}

type AuditResponse struct {
	GeoReport
}
