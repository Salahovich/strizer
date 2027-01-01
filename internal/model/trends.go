package model

// TrendPoint is one daily storage reading for a drive.
type TrendPoint struct {
	At    int64 `json:"at"`
	Used  int64 `json:"used"`
	Total int64 `json:"total"`
	Free  int64 `json:"free"`
}

// VolumeTrend tracks how a partition is growing and where it is heading.
type VolumeTrend struct {
	Volume string `json:"volume"`
	Name   string `json:"name"`
	Total  int64  `json:"total"`
	Used   int64  `json:"used"`
	Free   int64  `json:"free"`
	Safe   int64  `json:"safe"`
	Look   int64  `json:"look"`
	Points []TrendPoint `json:"points"`
	// DailyRate is net bytes per day (positive = growing, negative = shrinking).
	DailyRate int64 `json:"dailyRate"`
	// RateSource is "snapshots" (multi-day scans), "recent" (recent files), or "none".
	RateSource string `json:"rateSource"`
	WeekChange int64  `json:"weekChange"`
	Since      int64  `json:"since"`
	// DaysToWarn is estimated days until 90% full (-1 if stable/shrinking or >10y, 0 if >=90%).
	DaysToWarn int `json:"daysToWarn"`
	// DaysToFull is estimated days until 100% full (-1 if stable/shrinking or >10y, 0 if full).
	DaysToFull     int      `json:"daysToFull"`
	Projected30    int64    `json:"projected30"`
	Projected90    int64    `json:"projected90"`
	RunwayGainDays int      `json:"runwayGainDays"`
	Grown          []Growth `json:"grown"`
	RecentFiles    []File   `json:"recentFiles"`
}
