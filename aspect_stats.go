package smitebrain

// AspectStatsOrder is the order [Client.AspectStats] lists aspects in.
type AspectStatsOrder string

// The orders aspect stats can be asked for in.
const (
	// AspectStatsOrderMostUsed puts the highest use rate first. The API's
	// default.
	AspectStatsOrderMostUsed AspectStatsOrder = "most-used"
	// AspectStatsOrderBest puts the aspects that gain the most over the god's
	// no-aspect win rate first. Both sides need at least 50 games unless
	// MinGames says otherwise.
	AspectStatsOrderBest AspectStatsOrder = "best"
	// AspectStatsOrderWorst puts the aspects that lose the most against the
	// god's no-aspect win rate first, with the same games threshold.
	AspectStatsOrderWorst AspectStatsOrder = "worst"
)

var aspectStatsOrders = []AspectStatsOrder{AspectStatsOrderMostUsed, AspectStatsOrderBest, AspectStatsOrderWorst}

// AspectStatsOptions holds the optional filters for [Client.AspectStats].
type AspectStatsOptions struct {
	// Role counts only games played in this role. The API default is all roles.
	// The API accepts [RoleFilterMain] only together with God.
	Role RoleFilter
	// Window is the time window. The API default is the current patch.
	Window StatsWindow
	// God returns only this god's aspect: a god ID, slug or name. The API
	// default is every god.
	God string
	// Order is the order of the list. The API default is most used first.
	Order AspectStatsOrder
	// MinGames keeps only aspects with at least this many games, from 0 to
	// 100,000. For the best and worst orders the no-aspect side needs as many
	// too. The API default is 0 for most used and 50 for best and worst;
	// [AspectStatsList].MinGames reports the threshold it used.
	MinGames *int
	// Limit returns at most this many aspects, from 1 to 500. The API default
	// is every aspect.
	Limit *int
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// AspectStats fetches aspect stats: how each god performs with its aspect,
// next to how the same god performs without it, to show whether the aspect is
// worth taking.
//
// Check the games on both sides before quoting a Delta: an aspect few players
// take makes for a small sample.
func (c *Client) AspectStats(rank Rank, options *AspectStatsOptions) *Request[Response[AspectStatsList]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	q.text("god", o.God)
	choice(&q, "order", o.Order, aspectStatsOrders)
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	q.text("release", o.Release)
	type meta struct {
		statsMeta
		Scope *struct {
			MinGames *int `json:"minGames"`
		} `json:"scope"`
	}
	return newRequest(c, "/v1/stats/aspects", q, func(aspects []AspectStats, m meta) AspectStatsList {
		list := AspectStatsList{Aspects: aspects, ComputedAt: m.ComputedAt, Sample: m.Sample, Count: m.Count, Names: m.Names}
		if m.Scope != nil {
			list.MinGames = m.Scope.MinGames
		}
		return list
	})
}

// AspectStatsList holds aspect stats for one ranked Conquest cohort.
type AspectStatsList struct {
	// Aspects has one entry per aspect with games in scope, in the requested
	// order.
	Aspects []AspectStats `json:"aspects"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort the aspects are drawn from.
	Sample *StatsSample `json:"sample"`
	// Count says how many aspects passed the filters and how many were
	// returned.
	Count *RowCount `json:"count"`
	// MinGames is the games threshold the API applied: the one asked for, or
	// its default for the order.
	MinGames *int `json:"minGames"`
	// Names holds the display names of the aspect and god IDs in this response,
	// keyed by ID.
	Names map[string]string `json:"names" api:"optional"`
}

// AspectStats is how a god performs with an aspect, next to how the same god
// performs in games with confirmed no aspect.
type AspectStats struct {
	// Aspect is the aspect ID, such as "aspect_27".
	Aspect string `json:"aspect"`
	// God is the god ID of the god the aspect belongs to, such as "god_18".
	God string `json:"god"`
	WinRecord
	// UseRate is the share of the god's games played with the aspect, from 0 to
	// 1.
	UseRate *float64 `json:"useRate"`
	// WithoutAspect is the same god's results in games played with confirmed no
	// aspect.
	WithoutAspect WinRecord `json:"withoutAspect"`
	// Delta is the win rate with the aspect minus the win rate without it, from
	// -1 to 1: positive when the aspect does better. It is nil if either side
	// has no games.
	Delta *float64 `json:"delta"`
	// Excerpt is the line of the aspect's text that matched an effect filter,
	// which no endpoint that returns this row offers yet, so expect nil.
	Excerpt *string `json:"excerpt"`
}
