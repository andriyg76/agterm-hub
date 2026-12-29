package forge

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var monthNow = time.Date(2026, 12, 27, 15, 0, 0, 0, time.Local) //nolint:gosmopolitan // the days are those of the user

func at(month time.Month, day, hour int) string {
	return utc(float64(time.Date(2026, month, day, hour, 0, 0, 0, time.Local).Unix())) //nolint:gosmopolitan // as above
}

// fakeMonth answers the searches of a month.
type fakeMonth struct {
	hub     *fakeHub
	found   map[string][]object // by what is searched for
	repos   map[string]object
	ahead   map[string]int
	trouble string
	days    []string // asked for one by one
}

func newFakeMonth() *fakeMonth {
	m := &fakeMonth{hub: newFakeHub(), found: map[string][]object{}, repos: map[string]object{}, ahead: map[string]int{}, trouble: "NOT_FOUND"}
	m.hub.month = m.answer
	return m
}

var (
	searchedFor = regexp.MustCompile(`^repo:.*?((?:is:\w+ )?\w+):(\S+Z)\.\.(\S+Z)$`)
	oneDay      = regexp.MustCompile(`(d\d+): search\(type: ISSUE, query: "repo:[^"]*is:pr merged:(\S+Z)\.\.(\S+Z)"\)`)
)

func (m *fakeMonth) between(what, start, end string) []object {
	res := []object{}
	for _, one := range m.found[what] {
		if when, ok := one["mergedAt"].(string); !ok || seconds(start) <= seconds(when) && seconds(when) <= seconds(end) {
			res = append(res, one)
		}
	}
	return res
}

func (m *fakeMonth) answer(line, q, after string) (any, error) {
	if days := oneDay.FindAllStringSubmatch(line, -1); len(days) > 0 {
		res := object{}
		for _, one := range days {
			m.days = append(m.days, one[2])
			res[one[1]] = object{"issueCount": len(m.between("is:pr merged", one[2], one[3]))}
		}
		return res, nil
	}
	if q == "" {
		res := object{}
		for _, one := range aliased.FindAllStringSubmatch(line, -1) {
			name := one[2] + "/" + one[3]
			switch {
			case m.repos[name] == nil && m.trouble != "NOT_FOUND":
				return nil, errors.New(m.trouble)
			case m.repos[name] == nil:
				res[one[1]] = nil
			case strings.Contains(line, "aheadBy"):
				res[one[1]] = object{"ref": object{"compare": object{"aheadBy": m.ahead[name]}}}
			default:
				res[one[1]] = m.repos[name]
			}
		}
		return res, nil
	}
	what := searchedFor.FindStringSubmatch(q)
	nodes := m.between(what[1], what[2], what[3])
	first, _ := strconv.Atoi(after)
	last := min(len(nodes), first+2)
	return object{"viewer": who("me"), "search": object{"issueCount": len(nodes), "nodes": nodes[first:last],
		"pageInfo": object{"hasNextPage": last < len(nodes), "endCursor": strconv.Itoa(last)}}}, nil
}

func (m *fakeMonth) add(what, when, login, kind, item string) {
	one := object{"__typename": item, "mergedAt": when, "author": nil}
	if login != "" {
		one["author"] = object{"login": login, "__typename": kind}
	}
	m.found[what] = append(m.found[what], one)
}

func (m *fakeMonth) repo(name string, ahead int, released string, runs map[string]int) object {
	counts := make([]object, 0, len(runs))
	for _, state := range sorted(runs) {
		counts = append(counts, object{"state": state, "count": runs[state]})
	}
	var release any
	if released != "" {
		release = object{"tagName": "v1/x", "publishedAt": released}
	}
	m.ahead[name] = ahead
	m.repos[name] = object{"isArchived": false, "latestRelease": release,
		"defaultBranchRef": object{"name": "master", "target": object{"statusCheckRollup": object{"contexts": object{"checkRunCountsByState": counts}}}}}
	return m.repos[name]
}

func (m *fakeMonth) read(t *testing.T, last *Year, names ...string) *Month {
	t.Helper()
	folders := map[string]string{}
	for _, name := range append(names, "owner/app") {
		folders[name] = "/dev/" + strings.TrimPrefix(name, "owner/")
	}
	res, err := hubMonth{run: m.hub, folders: folders}.read(t.Context(), monthNow, last)
	require.NoError(t, err)
	return res
}

func TestHubMonth_EachMergeCountsOnItsDayAndForWhoMadeIt(t *testing.T) {
	m := newFakeMonth()
	for _, one := range [][3]string{{at(12, 27, 0), "me", "User"}, {at(12, 27, 1), "alice", "User"}, {at(12, 27, 2), "dependabot", "Bot"}, {at(12, 27, 3), "", ""},
		{at(12, 26, 23), "me", "User"}, {at(11, 28, 0), "me", "User"}, {at(11, 27, 23), "me", "User"}} {
		m.add("is:pr merged", one[0], one[1], one[2], "PullRequest")
	}
	got := m.read(t, nil)
	require.Len(t, got.Days, monthDays)
	require.Len(t, got.Merged, monthDays)
	assert.Equal(t, []int{1, 0, 0}, got.Merged[0])
	assert.Equal(t, [][]int{{1, 0, 0}, {1, 2, 1}}, got.Merged[28:])
	assert.Equal(t, []int{1, 1}, got.Year.Done[len(got.Year.Done)-31:len(got.Year.Done)-29])
	assert.Equal(t, 4, got.Year.Done[len(got.Year.Done)-1])

	m.days = nil
	again := m.read(t, got.Year)
	assert.Empty(t, m.days)
	assert.Equal(t, got, again)
	m.read(t, got.Year, "owner/site")
	assert.Len(t, m.days, len(got.Year.Done)-monthDays)
}

func TestHubMonth_WhoTookPartIsCountedOnce(t *testing.T) {
	m := newFakeMonth()
	for _, one := range [][4]string{{at(12, 3, 1), "alice", "User", "Issue"}, {at(12, 20, 1), "alice", "User", "PullRequest"}, {at(12, 20, 1), "bob", "User", "Issue"},
		{at(12, 20, 1), "me", "User", "Issue"}, {at(12, 21, 1), "dependabot", "Bot", "PullRequest"}, {at(12, 21, 1), "", "", "PullRequest"}} {
		m.add("created", one[0], one[1], one[2], one[3])
	}
	for range 7 {
		m.add("is:issue closed", at(12, 20, 1), "", "", "Issue")
	}
	got := m.read(t, nil)
	assert.Equal(t, []int{2, 3, 7}, []int{got.People, got.Opened, got.Closed})
}

func TestHubMonth_WhatWaitsForAReleaseAndWhatFails(t *testing.T) {
	m := newFakeMonth()
	m.repo("owner/app", 5, day1, map[string]int{"SUCCESS": 3})
	m.repo("owner/lib", 9, day1, map[string]int{"FAILURE": 1, "SUCCESS": 2})
	m.repo("owner/same", 0, day1, nil)
	m.repo("owner/never", 4, "", nil)
	m.repo("owner/old", 400, "2020-01-01T00:00:00Z", nil)
	m.repo("owner/shut", 4, day1, map[string]int{"FAILURE": 1})["isArchived"] = true
	m.repo("owner/cover", 1, day1, map[string]int{"FAILURE": 0})
	m.repo("owner/empty", 1, day1, nil)["defaultBranchRef"] = nil
	names := append(sorted(m.repos), "owner/gone")
	got := m.read(t, nil, names...)
	assert.Equal(t, []Release{
		{Repo: "owner/lib", Cwd: "/dev/lib", Commits: 9, Tag: "v1/x", At: seconds(day1), URL: "https://github.com/owner/lib/compare/v1%2Fx...master"},
		{Repo: "owner/app", Cwd: "/dev/app", Commits: 5, Tag: "v1/x", At: seconds(day1), URL: "https://github.com/owner/app/compare/v1%2Fx...master"},
		{Repo: "owner/cover", Cwd: "/dev/cover", Commits: 1, Tag: "v1/x", At: seconds(day1), URL: "https://github.com/owner/cover/compare/v1%2Fx...master"},
	}, got.Releases)
	assert.Equal(t, []Failed{{Repo: "owner/lib", Cwd: "/dev/lib", URL: "https://github.com/owner/lib/actions?query=branch%3Amaster"}}, got.Failed)
}

func TestHubMonth_AFailureIsNoMonthOfZeros(t *testing.T) {
	m := newFakeMonth()
	run := func(folders map[string]string) error {
		_, err := hubMonth{run: m.hub, folders: folders}.read(t.Context(), monthNow, nil)
		return err
	}
	require.ErrorIs(t, run(nil), errNoRepos)
	assert.Empty(t, m.hub.calls)
	_, err := hubMonth{run: m.hub}.repos(t.Context(), monthNow)
	require.ErrorIs(t, err, errNoRepos)
	m.trouble = "RESOURCE_LIMITS_EXCEEDED"
	require.ErrorIs(t, run(map[string]string{"owner/app": ""}), errGitHub)
	m.hub.month = func(string, string, string) (any, error) { return object{}, nil }
	require.ErrorIs(t, run(map[string]string{"owner/app": ""}), errGitHub)
	assert.True(t, slices.ContainsFunc(m.hub.calls, func(line string) bool { return strings.Contains(line, "repo:owner/app") }))
}
