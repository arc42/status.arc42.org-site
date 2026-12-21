package main

import (
	"arc42-status/internal/api"
	"arc42-status/internal/database"
	"arc42-status/internal/domain"
	"arc42-status/internal/env"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"os"
	"time"
)

const appVersion = "1.9.0"

// gitCommit is injected at build time:
//
//	go build -ldflags "-X main.gitCommit=<sha>"
//
// go-app/Dockerfile passes the GIT_COMMIT build argument for that; the fly
// workflow and `make fly-deploy` fill it in. A plain local build keeps "dev".
var gitCommit = "dev"

// version history
// 1.9.0: systems42.org and docs.systems42.org join the dashboard as row 6,
//        tiles and traffic table included (issue #125). A property can name
//        the GitHub organisation of its repository (Property.Owner, default
//        arc42); the systems42 repositories live in systems42-org.
// 1.8.0: the rollup is dropped (ADR-0025): it doubled Plausible's billable
//        events. Its queries and figures are gone; both registration blocks
//        now ask the course site's own dashboard over twelve months. The
//        maintainers page moved from /rollup to /registrations (the old
//        address redirects), and the login cookies were renamed.
// 1.7.0: "Where registrations start" covers the German courses too: a second
//        block for arc42.de's /anmeldung/, from its own dashboard over twelve
//        months, since arc42.de is not in the rollup (ADR-0024).
// 1.6.0: the rollup page reports where the visits that reach the trainings
//        registration begin - entry host, entry page and source (ADR-0023),
//        via Plausible's Stats API v2.
// 1.5.0: the rollup is for maintainers only (ADR-0022). /rollup is a complete
//        page behind a GitHub login (push access to arc42/status.arc42.org-site);
//        the public /rollup/ page, the table's "Unique across sites" row and the
//        public fragment are gone.
// 1.4.0: the rollup (ADR-0021). rollup.arc42.com is collected beside the
//        properties; the table gains a second footer row with its unique
//        visitors, and /rollup serves the /rollup/ page's comparison of the
//        rollup with its members' own dashboards. trainings.arc42.org returns
//        to the traffic table.
// 1.3.0: twelve properties, in a declared display order rather than a computed
//        one; arc42-template joins as the first repository with no site of its
//        own, examples.arc42.org as the first planned one. Two new endpoints,
//        /siteDetail and /siteTraffic, serve the per-site pages from the same
//        cached collection run. pdfminion, trainings and meta leave the traffic
//        table; its totals now sum exactly the rows it shows.
// 1.2.0: ten properties (added trainings.arc42.org and meta.arc42.org, the latter
//        without Plausible measurement); tiles list open and recently closed items;
//        the statistics table drops the "Open Tasks" columns.
// 1.1.0: added support for GitHub PRs (pull requests).
// 1.0.0: version bump to 1.0.0 marking first stable release. Number of bugs and issues now fixed.
// 0.6.0: added pdfminion.arc42.org to the list of sites
// 0.5.x rate limit: limit amount of queries to external APIs
//       0.5.2: distinct env package, distinct DB for DEV, handle OPTIONS request
//		 0.5.3: BUG and BUGS are both recognized
// 		 0.5.4: start with empty table on homepage
// 		 0.5.5: caching with zcache
//		 0.5.6: send slack message for important system events, starting with data acquisition
//       0.5.7: performance optimization, initial database insert and Slack message now async
//       0.5.8: updated GitHub security token with longer lifespan
// 		 0.5.9: right-align table footer
// 0.4.7 replace most inline styles by css
// 0.4.6 sortable table (a: initial, b...e: fix layout issues), f: fix #94
// 0.4.5 fix missing separators in large numbers
// 0.4.4 fix bad hyperlink to GitHub issues
// 0.4.3 fix #57 (local svg images for issues and badges)
// 0.4.2 merge repositories (site-statistics and status.arc42.org-site) into one!
// 0.4.1 added links to issue & bug badges
// 0.4.0 first version with Goroutines
// 0.3.4b take log level from environment variable LOGLEVEL
// 0.3.4 removed all fmt.print*, migrated to zerolog
// 0.3.3 fixed issue #46
// 0.3.1 slight refactoring
// 0.2.0 integrated GitHub issues
// 0.1.0 made it work

// init is called AFTER all imported packages have been initialized.
func init() {
	// Configure the global logger to write to console/stdout and add file and line number
	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: zerolog.TimeFormatUnix}
	log.Logger = zerolog.New(output).With().Timestamp().Caller().Logger()

	// check if LOGLEVEL is configured in environment

	// zerolog allows for logging at the following levels (from highest to lowest):
	// panic (zerolog.PanicLevel, 5)
	// fatal (zerolog.FatalLevel, 4)
	// error (zerolog.ErrorLevel, 3)
	// warn (zerolog.WarnLevel, 2)
	// info (zerolog.InfoLevel, 1)
	// debug (zerolog.DebugLevel, 0)
	// trace (zerolog.TraceLevel, -1)

	loglevel := os.Getenv("LOGLEVEL")
	switch loglevel {
	case "":
		// no loglevel has been set, default to warning
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
		loglevel = "WARN"
	case "TRACE":
		zerolog.SetGlobalLevel(zerolog.TraceLevel)
	case "DEBUG":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "INFO":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case "WARN":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "ERROR":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
		loglevel = "WARN"
	}

	log.Info().Msgf("log level set to %s", loglevel)
}

func main() {
	// As the main package cannot be imported, constants defined here
	// cannot directly be used in internal/* packages.
	// Therefore, we set the appVersion via a func.
	domain.SetAppVersion(appVersion)
	domain.SetGitCommit(gitCommit)

	// one moment for both: what the footer reports as "running since" is the
	// same startup this records persistently (ADR-0012)
	startedAt := time.Now()
	domain.SetStartedAt(startedAt)

	// Save the startup metadata persistently, see ADR-0012
	database.SaveStartupTime(startedAt, appVersion, env.GetEnv())

	// log the server details
	api.LogServerDetails(appVersion)

	// Start a server which runs in the background, and waits for http requests
	// to arrive at predefined routes.
	// THIS IS A BLOCKING CALL, therefore server details are printed prior to starting the server

	api.StartAPIServer()
}
