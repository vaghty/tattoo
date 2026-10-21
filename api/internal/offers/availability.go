package offers

import (
	"encoding/json"
	"time"
)

func workingInterval(raw []byte, start, end time.Time) (bool, error) {
	var doc struct {
		Week []struct {
			Day       int          `json:"day"`
			Intervals []TimeWindow `json:"intervals"`
		} `json:"week"`
		Exceptions []struct {
			Date      string       `json:"date"`
			Intervals []TimeWindow `json:"intervals"`
		} `json:"exceptions"`
	}
	if e := json.Unmarshal(raw, &doc); e != nil {
		return false, e
	}
	start, end = start.In(Tehran), end.In(Tehran)
	if start.Format("2006-01-02") != end.Format("2006-01-02") {
		return false, nil
	}
	var intervals []TimeWindow
	for _, d := range doc.Week {
		if d.Day == int(start.Weekday()) {
			intervals = d.Intervals
		}
	}
	for _, ex := range doc.Exceptions {
		if ex.Date == start.Format("2006-01-02") {
			intervals = ex.Intervals
		}
	}
	a, b := start.Hour()*60+start.Minute(), end.Hour()*60+end.Minute()
	for _, in := range intervals {
		x, _ := clockMinutes(in.Start)
		y, _ := clockMinutes(in.End)
		if a >= x && b <= y {
			return true, nil
		}
	}
	return false, nil
}
