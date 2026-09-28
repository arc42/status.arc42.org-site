# 25. drop the rollup

Date: 2026-09-28

## Status

Accepted. Supersedes ADR-0021 and the rollup half of ADR-0023. Follows meta.arc42.org
ADR-0011, which takes `rollup.arc42.com` out of every site's snippet. ADR-0022's
maintainer login stays; the page behind it moves from `/rollup` to `/registrations`.

## Context

The Plausible account reached its 200k events per month. Every page view on a rollup
member is billed twice, once for the site's own dashboard and once for
`rollup.arc42.com`. Over the 30 days to 2026-09-28:

| Site                | Events |
|---------------------|-------:|
| rollup.arc42.com    | 90,106 |
| docs.arc42.org      | 34,171 |
| arc42.org           | 32,329 |
| quality.arc42.org   | 14,057 |
| examples.arc42.org  | 14,035 |
| arc42.de            |  5,034 |
| canvas.arc42.org    |  2,085 |
| faq.arc42.org       |  1,220 |
| trainings.arc42.org |    240 |

The rollup was about 46% of the roughly 195k billable events. It paid for two things:

- **Unique visitors across sites** (ADR-0021): a person who reads two sites counts once.
  Interesting, but no decision depends on it.
- **Where English registrations start** (ADR-0023): the entry page and host of the visits
  that reach trainings.arc42.org's `/registration/`. trainings has a few hundred events a
  month and `/registration/` a handful of visits. That sample cannot show whether a change
  improved conversion, and it would take months to say anything at all.

The German block (ADR-0024) already answers the same question for arc42.de from that
site's own dashboard, which has far more registrations than trainings. trainings'
own dashboard can answer the English question the same way. An arrival from another
arc42 site then shows up as a source (for example `docs.arc42.org`) instead of
continuing the visit. Only the page on the other site where the visit began is lost.

## Decision

- The collector no longer asks for `rollup.arc42.com`. `types.BuildRollup`, the
  `RollupSince`/`RollupPending` roster fields and the rollup figures on the maintainers
  page are removed.
- The English registration block asks trainings.arc42.org's own dashboard, as the German
  block asks arc42.de's. Both use the last 12 months and two cuts, entry page and source.
  The entry-hostname cut is dropped, since every visit in a site's own dashboard enters
  on that site. Both source cuts carry the same note: an arrival from another arc42 site
  is listed as the source, and the page it came from is not recorded.
- The maintainers-only page (ADR-0022) now holds only "Where registrations start". It is
  served at `/registrations`; `/rollup` answers 301 to it. The login cookies are renamed
  from `rollup_*` to `maintainer_*`, which signs everyone out once.
- `PLAUSIBLE_ROLLUP_SHARE_URL` is no longer read.
- The traffic table stays as it is: the sum of each site's own dashboard.

## Consequences

- Three fewer Plausible API calls per collection run. The registration section makes
  four calls instead of five.
- Billable events fall to roughly 105k a month once every site has deployed its new
  snippet.
- Nothing counts cross-site readers once any more. The visitor total in the table
  overstates the number of people by however many read more than one site, as it did
  before ADR-0021.
- The English block's figures mean something different from before: visits that start
  on trainings.arc42.org, over 12 months, instead of rollup visits since 2026-09-15.
  The two blocks now compare like with like.
- The `PLAUSIBLE_ROLLUP_SHARE_URL` fly secret is unused and can be unset. Whether the
  `rollup.arc42.com` site on plausible.io is kept for its history or deleted is decided
  in meta.arc42.org.
