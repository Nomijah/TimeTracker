package service

import "time"

// Week is one Monday-to-Sunday week of logged time. Days holds the seven
// dates; every slice of minutes lines up with it.
type Week struct {
	Start        string        `json:"start"` // Monday
	End          string        `json:"end"`   // Sunday
	Days         []string      `json:"days"`
	Projects     []WeekProject `json:"projects"` // only projects with time this week
	DayTotals    []int         `json:"dayTotals"`
	TotalMinutes int           `json:"totalMinutes"`
}

// WeekProject is one project's minutes on each day of a Week.
type WeekProject struct {
	ProjectID    int64  `json:"projectId"`
	ProjectName  string `json:"projectName"`
	ProjectColor string `json:"projectColor"`
	Minutes      []int  `json:"minutes"`
	TotalMinutes int    `json:"totalMinutes"`
}

// ListWeek returns the totals per project and day for the week (Monday to
// Sunday) containing date ("YYYY-MM-DD"). Projects are listed by name,
// archived ones included, and projects without time that week are left out.
func (s *EntryService) ListWeek(date string) (Week, error) {
	if err := checkDate(date); err != nil {
		return Week{}, err
	}
	d, _ := time.Parse(dateLayout, date)
	d = d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7)) // back to Monday
	w := Week{Days: make([]string, 7), DayTotals: make([]int, 7)}
	index := map[string]int{}
	for i := range w.Days {
		w.Days[i] = d.AddDate(0, 0, i).Format(dateLayout)
		index[w.Days[i]] = i
	}
	w.Start, w.End = w.Days[0], w.Days[6]

	rows, err := s.db.Query(entrySelect+
		" WHERE substr(e.start_at, 1, 10) BETWEEN ? AND ? ORDER BY p.name COLLATE NOCASE, p.id, e.start_at", w.Start, w.End)
	if err != nil {
		return Week{}, err
	}
	defer func() { _ = rows.Close() }()
	byProject := map[int64]int{}
	w.Projects = []WeekProject{}
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return Week{}, err
		}
		i, ok := byProject[e.ProjectID]
		if !ok {
			i = len(w.Projects)
			byProject[e.ProjectID] = i
			w.Projects = append(w.Projects, WeekProject{
				ProjectID: e.ProjectID, ProjectName: e.ProjectName, ProjectColor: e.ProjectColor,
				Minutes: make([]int, 7),
			})
		}
		col := index[e.Date]
		w.Projects[i].Minutes[col] += e.Minutes
		w.Projects[i].TotalMinutes += e.Minutes
		w.DayTotals[col] += e.Minutes
		w.TotalMinutes += e.Minutes
	}
	if err := rows.Err(); err != nil {
		return Week{}, err
	}
	return w, nil
}
