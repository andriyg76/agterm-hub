package forge

import (
	"context"
	"errors"
	"slices"
	"time"
)

// labMonth counts the user's merge requests of a year and his issues of a month, over all hosts.
type labMonth struct {
	labs []*lab
}

func (m labMonth) read(ctx context.Context, at time.Time, last *Year) (*Month, error) {
	if len(m.labs) == 0 {
		// the last session at one can close before this runs, and zeros would take the place of the last count
		return nil, errors.New("no session is at a GitLab")
	}
	hosts := make([]string, 0, len(m.labs))
	for _, one := range m.labs {
		hosts = append(hosts, one.host)
	}
	slices.Sort(hosts)
	known := knownDays(at, last, hosts)
	year, days := YearDays(at)[len(known):], lastDays(at)
	count := make([]int, len(year)-1)
	res := &Month{Days: days[:monthDays], GitLabMonth: &GitLabMonth{}}
	for _, one := range m.labs {
		if err := one.count(ctx, year, days, count, res); err != nil {
			return nil, err
		}
	}
	for _, n := range count[len(count)-monthDays:] {
		res.Merged = append(res.Merged, []int{n})
	}
	res.Year = yearOf(at, slices.Concat(known, count), hosts)
	return res, nil
}

// count adds what happened at one host: the merges of each day from the first of the year on that is asked for.
func (l *lab) count(ctx context.Context, year, days []float64, merges []int, to *Month) error {
	type request struct {
		MergedAt string `json:"merged_at"`
	}
	merged, err := pages[request](ctx, l, "merge_requests?scope=created_by_me&state=merged&updated_after="+utc(year[0]))
	if err != nil {
		return err
	}
	for _, one := range merged {
		if day := dayIn(year, seconds(one.MergedAt)); day >= 0 {
			merges[day]++
		}
	}
	closed, err := pages[glIssue](ctx, l, "issues?scope=assigned_to_me&state=closed&updated_after="+utc(days[0]))
	if err != nil {
		return err
	}
	for _, one := range closed {
		if dayIn(days, seconds(one.ClosedAt)) >= 0 {
			to.Closed++
		}
	}
	opened, err := pages[glIssue](ctx, l, "issues?scope=assigned_to_me&created_after="+utc(days[0]))
	if err != nil {
		return err
	}
	waiting, err := pages[request](ctx, l, "merge_requests?scope=created_by_me&state=opened")
	if err != nil {
		return err
	}
	to.Opened += len(opened)
	to.Open += len(waiting)
	return nil
}
