package smitebrain

// GodStatsSort is the field [Client.GodStats] sorts by, always descending.
type GodStatsSort string

// The fields god stats can be sorted by.
const (
	// GodStatsSortGames puts the most games first. The API's default.
	GodStatsSortGames GodStatsSort = "games"
	// GodStatsSortWinRate puts the highest win rate first.
	GodStatsSortWinRate GodStatsSort = "winRate"
	// GodStatsSortWinRateLowerBound puts the highest lower bound of the win
	// rate's 95% Wilson interval first. It discounts small samples, which makes
	// it the sort for a tier list.
	GodStatsSortWinRateLowerBound GodStatsSort = "winRateLowerBound"
	// GodStatsSortPickRate puts the highest pick rate first.
	GodStatsSortPickRate GodStatsSort = "pickRate"
)

var godStatsSorts = []GodStatsSort{
	GodStatsSortGames, GodStatsSortWinRate, GodStatsSortWinRateLowerBound, GodStatsSortPickRate,
}

// GodStatsOptions holds the optional filters for [Client.GodStats].
type GodStatsOptions struct {
	// Role counts only games played in this role. The API default is all
	// roles.
	Role Role
	// Window is the time window. The API default is the current patch.
	Window StatsWindow
	// Sort is the field to sort by, descending. The API default is games.
	Sort GodStatsSort
	// MinGames keeps only gods with at least this many games, from 0 to
	// 100,000. The API default is 0.
	MinGames *int
	// Limit returns at most this many gods, from 1 to 500. The API default is
	// every god.
	Limit *int
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// GodStats fetches god stats for one ranked Conquest cohort: every god with
// games at rank and above, with its win rate, pick rate, roles and averages.
//
// The API assigns no tier or grade. For a tier list it suggests sorting by
// [GodStatsSortWinRateLowerBound] with a minimum of 50 games.
func (c *Client) GodStats(rank Rank, options *GodStatsOptions) *Request[Response[GodStatsList]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	choice(&q, "sort", o.Sort, godStatsSorts)
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	q.text("release", o.Release)
	return newRequest(c, "/v1/stats/gods", q, func(gods []GodStats, m statsMeta) GodStatsList {
		return GodStatsList{Gods: gods, ComputedAt: m.ComputedAt, Sample: m.Sample, Count: m.Count, Names: m.Names}
	})
}

// statsMeta is the part of meta most stats endpoints share.
type statsMeta struct {
	releaseMeta
	ComputedAt *string           `json:"computedAt"`
	Sample     *StatsSample      `json:"sample"`
	Count      *RowCount         `json:"count"`
	Names      map[string]string `json:"names" api:"optional"`
}

// GodStatsList holds god stats for one ranked Conquest cohort.
type GodStatsList struct {
	// Gods has one entry per god with games in scope, in the requested order.
	Gods []GodStats `json:"gods"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort the gods are drawn from.
	Sample *StatsSample `json:"sample"`
	// Count says how many gods passed the filters and how many were returned.
	Count *RowCount `json:"count"`
	// Names holds the display names of the god IDs in this response, keyed by
	// ID.
	Names map[string]string `json:"names" api:"optional"`
}

// WinRecord is a number of games and how they went. Rows of stats embed it,
// so its fields read as the row's own.
type WinRecord struct {
	// Games counts the player-games that pass the filters.
	Games int `json:"games"`
	// Wins is how many of those games were won.
	Wins int `json:"wins"`
	// WinRate is wins divided by games, from 0 to 1. It is nil with no games.
	WinRate *float64 `json:"winRate"`
	// WinRateLowerBound is the lower end of the win rate's 95% Wilson interval.
	// It discounts small samples. It is nil with no games.
	WinRateLowerBound *float64 `json:"winRateLowerBound"`
	// WinRateUpperBound is the upper end of the win rate's 95% Wilson interval.
	// It is nil with no games.
	WinRateUpperBound *float64 `json:"winRateUpperBound"`
}

// GodStats is how one god performs in a stats cohort.
type GodStats struct {
	// God is the god ID, such as "god_87".
	God string `json:"god"`
	WinRecord
	// PickRate is the estimated share of matches in which a qualifying player
	// picked the god, from 0 to 1.
	PickRate *float64 `json:"pickRate"`
	// Roles holds the god's results in each role it was played in, most played
	// first. The role filter does not narrow this list.
	Roles []GodRoleStats `json:"roles" api:"optional"`
	// Averages holds per-game averages.
	Averages StatAverages `json:"averages" api:"optional"`
}

// GodRoleStats is a god's results in one role.
type GodRoleStats struct {
	// Role is the role.
	Role Role `json:"role"`
	WinRecord
	// Share is this role's share of the god's games with a known role, from 0
	// to 1.
	Share *float64 `json:"share"`
}

// StatAverages holds averages per player-game that reports the metric. A nil
// field means no game reported it.
type StatAverages struct {
	// Kills is the average number of kills.
	Kills *float64 `json:"kills"`
	// Deaths is the average number of deaths.
	Deaths *float64 `json:"deaths"`
	// Assists is the average number of assists.
	Assists *float64 `json:"assists"`
	// Damage is the average damage dealt to players.
	Damage *float64 `json:"damage"`
	// DamageMitigated is the average damage mitigated.
	DamageMitigated *float64 `json:"damageMitigated"`
	// DamageTaken is the average damage taken.
	DamageTaken *float64 `json:"damageTaken"`
}

// StatsSample is the size and overall result of a stats cohort.
type StatsSample struct {
	// Matches counts matches with at least one qualifying player.
	Matches int `json:"matches"`
	// Games counts qualifying player-games.
	Games int `json:"games"`
	// Wins is how many of those games were won.
	Wins int `json:"wins"`
	// WinRate is the cohort's win rate, from 0 to 1. It tends to sit above one
	// half, because players at or above the rank floor also beat players below
	// it.
	WinRate *float64 `json:"winRate"`
	// PlayersPerMatch is the estimated qualifying players per match. Pick rates
	// are scaled by it.
	PlayersPerMatch float64 `json:"playersPerMatch"`
}

// RowCount is how many rows a list matched and how many it returned.
type RowCount struct {
	// Matched counts rows that passed the filters, before the limit.
	Matched int `json:"matched"`
	// Returned counts rows returned, after the limit.
	Returned int `json:"returned"`
}
