package report

type (
	SitCsvInfo struct {
		Title     string
		StartTime string
		EndTime   string
		Sits      map[string]Sit
	}
	Sit struct {
		Item     string
		Duration string
		Result   string
		Error    string
	}
)
