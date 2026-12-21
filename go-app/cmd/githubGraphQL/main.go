package main

import (
	"arc42-status/internal/github"
	"arc42-status/internal/types"
)

func main() {

	var stats4Repos = make([]types.RepoStatsType, len(types.Arc42properties))

	github.StatsForRepo(types.DEFAULT_REPO_OWNER, "faq.arc42.org-site", &stats4Repos[0])
	github.StatsForRepo(types.DEFAULT_REPO_OWNER, "arc42.org-site", &stats4Repos[1])
}
