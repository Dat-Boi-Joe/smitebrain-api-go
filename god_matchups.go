package smitebrain

// MatchupOrder is how [Client.GodMatchups] picks and orders its rows.
type MatchupOrder string

// The orders matchups can be asked for in.
const (
	// MatchupOrderWorst returns only enemies the god does worse against than
	// usual, with the lowest upper bound of the win rate's 95% Wilson interval
	// first: the god's counters. The API's default.
	MatchupOrderWorst MatchupOrder = "worst"
	// MatchupOrderBest returns only enemies the god does better against than
	// usual, with the highest lower bound of the win rate's 95% Wilson interval
	// first.
	MatchupOrderBest MatchupOrder = "best"
	// MatchupOrderMostPlayed returns every enemy, most games first.
	MatchupOrderMostPlayed MatchupOrder = "most-played"
)

var matchupOrders = []MatchupOrder{MatchupOrderWorst, MatchupOrderBest, MatchupOrderMostPlayed}

// GodMatchupsOptions holds the optional filters for [Client.GodMatchups].
type GodMatchupsOptions struct {
	// Role counts only games the god played in this role, or in its main role.
	// The API default is all roles.
	Role RoleFilter
	// Window is the time window. The API default is the last 30 days, not the
	// current patch, because one patch gives few games per pair.
	Window StatsWindow
	// Opponent is an enemy god, by ID, slug or name, whose pair is returned
	// even if it has fewer games than MinGames.
	Opponent string
	// OpponentRole keeps only enemy gods whose most played role, at this rank
	// and window, is this one. Each pair still counts every game against that
	// god, in any role.
	OpponentRole Role
	// MinGames keeps only pairs with at least this many games, from 0 to
	// 100,000. The API default is 30.
	MinGames *int
	// Limit returns at most this many matchups, from 1 to 500. The API default
	// is 5.
	Limit *int
	// Order says which matchups to return and in what order. The API default
	// is [MatchupOrderWorst].
	Order MatchupOrder
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// GodMatchups fetches one god's matchups: its results against enemy gods,
// measured against its own win rate in the same scope. Use it for a god's best
// and worst matchups, or for "who do I ban when I play this god?".
//
// god identifies the god as in [Client.God].
func (c *Client) GodMatchups(god string, rank Rank, options *GodMatchupsOptions) *Request[Response[GodMatchups]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	q.text("opponent", o.Opponent)
	q.text("opponentRole", string(o.OpponentRole))
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	choice(&q, "order", o.Order, matchupOrders)
	q.text("release", o.Release)
	type data struct {
		God      string          `json:"god"`
		Baseline MatchupBaseline `json:"baseline"`
		Matchups []MatchupStats  `json:"matchups" api:"optional"`
	}
	return newRequest(c, "/v1/stats/gods/"+pathSegment(god)+"/matchups", q, func(d data, m statsMeta) GodMatchups {
		return GodMatchups{
			God: d.God, Baseline: d.Baseline, Matchups: d.Matchups,
			ComputedAt: m.ComputedAt, Sample: m.Sample, Count: m.Count, Names: m.Names,
		}
	})
}

// GodMatchups is one god's matchups.
type GodMatchups struct {
	// God is the god ID of the god that answered, such as "god_18".
	God string `json:"god"`
	// Baseline is the god's own record in the same rank, role and window. Each
	// matchup's Delta is measured against its win rate.
	Baseline MatchupBaseline `json:"baseline"`
	// Matchups holds the god's results against enemy gods, in the requested
	// order.
	Matchups []MatchupStats `json:"matchups" api:"optional"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort the god's games are drawn from.
	Sample *StatsSample `json:"sample"`
	// Count says how many matchups passed the filters and how many were
	// returned.
	Count *RowCount `json:"count"`
	// Names holds the display names of the god IDs in this response, keyed by
	// ID.
	Names map[string]string `json:"names" api:"optional"`
}

// MatchupBaseline is a god's overall record in the scope its matchups are
// measured in.
type MatchupBaseline struct {
	// Games counts the god's player-games in scope, against any enemy.
	Games int `json:"games"`
	// Wins is how many of those games were won.
	Wins int `json:"wins"`
	// WinRate is wins divided by games, from 0 to 1. It is nil with no games.
	WinRate *float64 `json:"winRate"`
}
