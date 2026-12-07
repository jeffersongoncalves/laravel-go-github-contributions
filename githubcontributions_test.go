package githubcontributions_test

import (
	"errors"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	gc "github.com/jeffersongoncalves/laravel-go-github-contributions"
)

var calendarBody = map[string]any{"data": map[string]any{"user": map[string]any{"contributionsCollection": map[string]any{"contributionCalendar": map[string]any{
	"totalContributions": 12,
	"weeks": []any{
		map[string]any{"contributionDays": []any{
			map[string]any{"weekday": 5, "contributionLevel": "FIRST_QUARTILE"},
			map[string]any{"weekday": 6, "contributionLevel": "FOURTH_QUARTILE"},
		}},
		map[string]any{"contributionDays": []any{
			map[string]any{"weekday": 0, "contributionLevel": "SECOND_QUARTILE"},
		}},
	},
}}}}}

func newApp(t *testing.T, token string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{gc.New()}},
		laraveltest.Env(map[string]string{"GITHUB_TOKEN": token}))
}

func TestLevels(t *testing.T) {
	if gc.Level("THIRD_QUARTILE") != 3 || gc.Level("NONE") != 0 {
		t.Error("levels")
	}
}

func TestFetchesMapsAndCaches(t *testing.T) {
	client := newApp(t, "tok")
	fake := httpclienttest.New(client).Respond("https://api.github.com/graphql", httpclienttest.JSON(calendarBody))
	ctx := client.Context()

	calendar, err := gc.From(ctx).Fetch(ctx, "octocat")
	if err != nil || calendar.Total != 12 || !slices.Equal(calendar.Cells, []int{0, 0, 0, 0, 0, 1, 4, 2, 0, 0, 0, 0, 0, 0}) {
		t.Fatalf("calendar = %+v, %v", calendar, err)
	}
	if again, err := gc.From(ctx).Fetch(ctx, "octocat"); err != nil || !slices.Equal(again.Cells, calendar.Cells) {
		t.Errorf("cached = %+v, %v", again, err)
	}
	fake.AssertSentCount(1)
	if !fake.Sent()[0].HasHeader("Authorization", "Bearer tok") {
		t.Error("missing token")
	}
}

func TestFailuresAreErrorsAndNotCached(t *testing.T) {
	client := newApp(t, "tok")
	fake := httpclienttest.New(client).Respond("https://api.github.com/graphql",
		httpclienttest.JSON(map[string]any{"errors": []any{map[string]any{"type": "RATE_LIMITED", "message": "slow down"}}}))
	ctx := client.Context()

	for range 2 {
		if _, err := gc.From(ctx).Fetch(ctx, "octocat"); err == nil {
			t.Error("want an error")
		}
	}
	fake.AssertSentCount(2)

	noToken := newApp(t, "")
	if _, err := gc.From(noToken.Context()).Fetch(noToken.Context(), "x"); !errors.Is(err, gc.ErrNoToken) {
		t.Errorf("no token = %v", err)
	}
}
