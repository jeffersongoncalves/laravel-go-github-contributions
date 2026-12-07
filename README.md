![Laravel Go GitHub Contributions](banners/laravel-go-github-contributions.png)

# Laravel Go GitHub Contributions

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-github-contributions?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-github-contributions/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-github-contributions/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-github-contributions/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-github-contributions?style=flat-square)](LICENSE.md)

GitHub contribution calendar for [Laravel for Go](https://go.laravel.com):

- one GraphQL call per login;
- mapped to a flat, column-major list of levels (0-4), ready for a heatmap;
- cached per login in the app cache;
- failures come back as an `error` and are never cached.

Go port of [jeffersongoncalves/laravel-github-contributions](https://github.com/jeffersongoncalves/laravel-github-contributions). The PHP package returns an empty calendar on failure; this one returns an error, so you decide what to render.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-github-contributions
```

```go
import githubcontributions "github.com/jeffersongoncalves/laravel-go-github-contributions"

laravel.Options{
	Packages: []laravel.Package{githubcontributions.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `GITHUB_TOKEN` | — | Required by GitHub's GraphQL API |
| `GITHUB_CONTRIBUTIONS_USER_AGENT` | `laravel-github-contributions` | `User-Agent` header |
| `GITHUB_CONTRIBUTIONS_CACHE_TTL` | `3600` | Seconds; `0` = no cache |

## Usage

```go
calendar, err := githubcontributions.From(r).Fetch(r, "octocat")
if err != nil {
	calendar = githubcontributions.Calendar{} // render an empty grid
}

calendar.Total // 1234
calendar.Cells // [0 1 4 2 ...]: 7 cells per week, Sunday → Saturday
```

Levels: `NONE` → 0, `FIRST_QUARTILE` … `FOURTH_QUARTILE` → 1 … 4.

Errors: `ErrNoToken` (no `GITHUB_TOKEN`), `ErrNoCalendar` (unknown login), a failed request, or a GraphQL error (rate limit...).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
