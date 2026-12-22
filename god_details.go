package smitebrain

// GodStatsDetailOptions holds the optional filters for
// [Client.GodStatsDetail].
type GodStatsDetailOptions struct {
	// Role counts only games played in this role, or in the god's main role.
	// The API default is all roles.
	Role RoleFilter
	// Window is the time window. The API default is the current patch.
	Window StatsWindow
	// MinGames keeps only rows with at least this many games in the aspect,
	// item and matchup lists, from 0 to 100,000. The API default is 0.
	MinGames *int
	// Limit returns at most this many rows in each aspect, item and matchup
	// list, from 1 to 500. The API default is 10.
	Limit *int
	// IncludeComponents says whether the core item list includes items below
	// tier 3, which are components of finished items. The API default is
	// false.
	IncludeComponents *bool
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// GodStatsDetail fetches one god's detailed stats for a ranked Conquest
// cohort: its totals, role breakdown and averages, plus its results by aspect,
// by item (starters, relics, curios and core items) and against enemy gods.
//
// god identifies the god as in [Client.God]. The embedded matchups are the
// most played enemies, not the best or worst ones; for those use
// [Client.GodMatchups]. A god without games in scope comes back with zero
// counts and nil rates, not as an error.
func (c *Client) GodStatsDetail(god string, rank Rank, options *GodStatsDetailOptions) *Request[Response[GodStatsDetail]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	q.flag("includeComponents", o.IncludeComponents)
	q.text("release", o.Release)
	type meta struct {
		releaseMeta
		ComputedAt *string           `json:"computedAt"`
		Sample     *StatsSample      `json:"sample"`
		Count      *GodDetailCounts  `json:"count"`
		Names      map[string]string `json:"names" api:"optional"`
	}
	return newRequest(c, "/v1/stats/gods/"+pathSegment(god), q, func(god GodDetail, m meta) GodStatsDetail {
		return GodStatsDetail{God: god, ComputedAt: m.ComputedAt, Sample: m.Sample, Count: m.Count, Names: m.Names}
	})
}

// BulkGodDetailsOptions holds the optional filters for
// [Client.BulkGodDetails].
type BulkGodDetailsOptions struct {
	// Role counts only games played in this role. The API default is all
	// roles.
	Role Role
	// Window is the time window. The API default is the current patch.
	Window StatsWindow
	// MinGames keeps only rows with at least this many games in each god's
	// aspect, item and matchup lists, from 0 to 100,000. It does not remove
	// gods. The API default is 0.
	MinGames *int
	// Limit returns at most this many rows in each aspect, item and matchup
	// list of each god, from 1 to 500. It does not limit the number of gods.
	// The API default is every row.
	Limit *int
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// BulkGodDetails fetches the detailed stats of every god in one call: what
// [Client.GodStatsDetail] returns for one god, for each god with games in the
// cohort. Unlike there, the core item lists keep items of every tier.
//
// This is a large response (several megabytes) and counts toward the bulk
// limit of 30 requests per minute, so keep the result, and check it with
// [Request.IfNoneMatch] rather than downloading it again.
func (c *Client) BulkGodDetails(rank Rank, options *BulkGodDetailsOptions) *Request[Response[GodDetailsList]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	q.text("release", o.Release)
	return newRequest(c, "/v1/stats/god-details", q, func(gods []GodDetail, m statsMeta) GodDetailsList {
		return GodDetailsList{Gods: gods, ComputedAt: m.ComputedAt, Sample: m.Sample, Count: m.Count, Names: m.Names}
	})
}

// GodStatsDetail is one god's detailed stats.
type GodStatsDetail struct {
	// God holds the god's totals and its aspect, item and matchup lists.
	God GodDetail `json:"god"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort the god's games are drawn from.
	Sample *StatsSample `json:"sample"`
	// Count says, for each list, how many rows passed the filters and how many
	// were returned.
	Count *GodDetailCounts `json:"count"`
	// Names holds the display names of the god, item and aspect IDs in this
	// response, keyed by ID.
	Names map[string]string `json:"names" api:"optional"`
}

// GodDetailsList holds detailed stats for every god of one ranked Conquest
// cohort.
type GodDetailsList struct {
	// Gods has one entry per god with games in scope, most played first.
	Gods []GodDetail `json:"gods"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort the gods are drawn from.
	Sample *StatsSample `json:"sample"`
	// Count says how many gods have games in scope and how many were returned.
	Count *RowCount `json:"count"`
	// Names holds the display names of the god, item and aspect IDs in this
	// response, keyed by ID.
	Names map[string]string `json:"names" api:"optional"`
}

// GodDetail is a god's totals with its aspect, item and matchup lists. Each
// list is sorted by games, most first.
type GodDetail struct {
	// GodStats is the god's ID, overall record, role breakdown and averages:
	// the same row [Client.GodStats] lists.
	GodStats
	// Aspects holds results with each aspect, and with confirmed no aspect.
	Aspects []GodAspectStats `json:"aspects" api:"optional"`
	// UnknownAspectGames counts games in which the player's aspect choice is
	// unknown. They are in no row of Aspects.
	UnknownAspectGames int `json:"unknownAspectGames" api:"optional"`
	// Starters holds starter items. A starter and its upgrade share one row.
	Starters []GodStarterStats `json:"starters" api:"optional"`
	// Relics holds relics.
	Relics []GodItemStats `json:"relics" api:"optional"`
	// Curios holds curios.
	Curios []GodItemStats `json:"curios" api:"optional"`
	// Core holds items in the six main inventory slots at match end. Relic
	// upgrades count as core items.
	Core []GodCoreItemStats `json:"core" api:"optional"`
	// Matchups holds results against enemy gods, most played first. Each row's
	// Delta is measured against the god's overall win rate.
	Matchups []MatchupStats `json:"matchups" api:"optional"`
}

// GodAspectStats is a god's results with one aspect, or with confirmed no
// aspect.
type GodAspectStats struct {
	// Aspect is the aspect ID, such as "aspect_27". It is nil in the row for
	// games played with confirmed no aspect.
	Aspect *string `json:"aspect"`
	WinRecord
	// UseRate is the share of the god's games played with this aspect, from 0
	// to 1.
	UseRate *float64 `json:"useRate"`
}

// GodItemStats is a god's results with one item in one slot.
type GodItemStats struct {
	// Item is the item ID, such as "item_101".
	Item string `json:"item"`
	WinRecord
	// UseRate is the share of the god's games with this item in the slot, from
	// 0 to 1.
	UseRate *float64 `json:"useRate"`
}

// GodStarterStats is a god's results with one starter item, under the base
// starter's ID. The starter's upgrade is folded into the same row, because an
// upgrade only shows up in longer games.
type GodStarterStats struct {
	GodItemStats
	// UpgradesTo is the item ID of the upgraded starter, or nil if it has no
	// upgrade.
	UpgradesTo *string `json:"upgradesTo"`
	// UpgradedGames is how many of the games ended holding the upgraded
	// starter.
	UpgradedGames int `json:"upgradedGames" api:"optional"`
}

// GodCoreItemStats is a god's results with one item in its main inventory.
type GodCoreItemStats struct {
	GodItemStats
	// Type says what the catalogue says the item is.
	Type ItemType `json:"type"`
	// Tier is the shop tier. Tier 3 items are finished; lower tiers are
	// components. It is nil if the shop assigns the item no tier.
	Tier *int `json:"tier"`
}

// MatchupStats is a god's results against one enemy god.
type MatchupStats struct {
	// Opponent is the god ID of the enemy, such as "god_83". The record counts
	// games with that god on the enemy team, whatever the enemy's own rank or
	// role.
	Opponent string `json:"opponent"`
	WinRecord
	// Delta is the matchup's win rate minus the god's own win rate in the same
	// scope, from -1 to 1. It is nil with no games.
	Delta *float64 `json:"delta"`
	// OpponentRole is the enemy god's most played role at this rank and window,
	// across all its games. It is nil if no role is known, and in counter-pick
	// results.
	OpponentRole *Role `json:"opponentRole"`
}

// GodDetailCounts holds row counts for each list of a [GodDetail].
type GodDetailCounts struct {
	// Aspects counts rows of GodDetail.Aspects.
	Aspects RowCount `json:"aspects"`
	// Starters counts rows of GodDetail.Starters.
	Starters RowCount `json:"starters"`
	// Relics counts rows of GodDetail.Relics.
	Relics RowCount `json:"relics"`
	// Curios counts rows of GodDetail.Curios.
	Curios RowCount `json:"curios"`
	// Core counts rows of GodDetail.Core.
	Core RowCount `json:"core"`
	// Matchups counts rows of GodDetail.Matchups.
	Matchups RowCount `json:"matchups"`
}
