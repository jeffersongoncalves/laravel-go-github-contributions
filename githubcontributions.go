// Package githubcontributions fetches a GitHub contribution calendar for Laravel for Go: one
// GraphQL call mapped to a flat, column-major list of levels (0-4) ready for a heatmap,
// cached per login in the app cache. Failures are returned as errors and never cached.
package githubcontributions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
)

const query = "query($login: String!) { user(login: $login) { contributionsCollection { contributionCalendar { totalContributions weeks { contributionDays { contributionCount contributionLevel weekday } } } } } }"

// ErrNoToken is returned without GITHUB_TOKEN (GitHub's GraphQL API requires one).
var ErrNoToken = errors.New("github-contributions: no API token configured (GITHUB_TOKEN)")

// ErrNoCalendar is returned when the answer has no calendar (unknown login).
var ErrNoCalendar = errors.New("github-contributions: no contribution calendar in the answer")

// Config holds the package settings.
type Config struct {
	Token     string        // GITHUB_TOKEN
	UserAgent string        // GITHUB_CONTRIBUTIONS_USER_AGENT, default "laravel-github-contributions"
	CacheTTL  time.Duration // GITHUB_CONTRIBUTIONS_CACHE_TTL (seconds), default 3600, 0 = off
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{UserAgent: "laravel-github-contributions", CacheTTL: time.Hour}
}

// Calendar is a contribution calendar: levels 0-4, week by week, Sunday → Saturday.
type Calendar struct {
	Cells []int `json:"cells"`
	Total int   `json:"total"`
}

// Contributions is the calendar fetcher.
type Contributions struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Contributions {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Contributions{configure: configure, config: cfg}
}

// Register reads GITHUB_TOKEN and GITHUB_CONTRIBUTIONS_*.
func (c *Contributions) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Token = env.String("GITHUB_TOKEN", "")
	cfg.UserAgent = env.String("GITHUB_CONTRIBUTIONS_USER_AGENT", cfg.UserAgent)
	cfg.CacheTTL = time.Duration(env.Int("GITHUB_CONTRIBUTIONS_CACHE_TTL", 3600)) * time.Second
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered fetcher.
func From(ctx context.Context) *Contributions { return laravel.ServicesOf[*Contributions](ctx) }

// Fetch returns the calendar for login, from the cache when fresh.
func (c *Contributions) Fetch(ctx context.Context, login string) (Calendar, error) {
	if c.config.Token == "" {
		return Calendar{}, ErrNoToken
	}
	if c.config.CacheTTL <= 0 {
		return c.request(ctx, login)
	}
	return cache.Remember(ctx, "github-contributions:"+login, c.config.CacheTTL, func(ctx context.Context) (Calendar, error) {
		return c.request(ctx, login)
	})
}

func (c *Contributions) request(ctx context.Context, login string) (Calendar, error) {
	res, err := httpclient.Token(c.config.Token).UserAgent(c.config.UserAgent).Timeout(10*time.Second).
		JSON(map[string]any{"query": query, "variables": map[string]string{"login": login}}).
		Post(ctx, "https://api.github.com/graphql")
	if err != nil {
		return Calendar{}, err
	}
	if res.Failed() {
		return Calendar{}, fmt.Errorf("github-contributions: request failed (%d)", res.Status)
	}
	var body struct {
		Data struct {
			User *struct {
				ContributionsCollection struct {
					ContributionCalendar json.RawMessage
				}
			}
		}
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return Calendar{}, err
	}
	if len(body.Errors) > 0 {
		return Calendar{}, fmt.Errorf("github-contributions: GraphQL error: %s", body.Errors[0].Message)
	}
	if body.Data.User == nil {
		return Calendar{}, ErrNoCalendar
	}
	return ParseCalendar(body.Data.User.ContributionsCollection.ContributionCalendar)
}

// ParseCalendar maps a contributionCalendar JSON object to column-major levels.
func ParseCalendar(data []byte) (Calendar, error) {
	var calendar struct {
		TotalContributions int
		Weeks              []struct {
			ContributionDays []struct {
				ContributionLevel string
				Weekday           int
			}
		}
	}
	if err := json.Unmarshal(data, &calendar); err != nil || calendar.Weeks == nil {
		return Calendar{}, ErrNoCalendar
	}
	out := Calendar{Cells: make([]int, 0, 7*len(calendar.Weeks)), Total: calendar.TotalContributions}
	for _, week := range calendar.Weeks {
		var byDay [7]int
		for _, day := range week.ContributionDays {
			if day.Weekday >= 0 && day.Weekday < 7 {
				byDay[day.Weekday] = Level(day.ContributionLevel)
			}
		}
		out.Cells = append(out.Cells, byDay[:]...)
	}
	return out, nil
}

// Level maps FIRST_QUARTILE…FOURTH_QUARTILE to 1…4, anything else to 0.
func Level(value string) int {
	switch value {
	case "FIRST_QUARTILE":
		return 1
	case "SECOND_QUARTILE":
		return 2
	case "THIRD_QUARTILE":
		return 3
	case "FOURTH_QUARTILE":
		return 4
	}
	return 0
}
