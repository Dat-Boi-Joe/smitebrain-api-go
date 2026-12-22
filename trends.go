package smitebrain

// RankTrendsOrder is the order [Client.RankTrends] returns gods in.
type RankTrendsOrder string

// The orders rank trends can be asked for in.
const (
	// RankTrendsOrderGames puts the most games at Obsidian and above first. The
	// API's default.
	RankTrendsOrderGames RankTrendsOrder = "games"
	// RankTrendsOrderRise puts the largest BandDelta first: the gods that win
	// more the higher the rank. Gods without a band delta are left out.
	RankTrendsOrderRise RankTrendsOrder = "rise"
	// RankTrendsOrderFall puts the smallest BandDelta first: the gods that win
	// less the higher the rank. Gods without a band delta are left out.
	RankTrendsOrderFall RankTrendsOrder = "fall"
)

var rankTrendsOrders = []RankTrendsOrder{RankTrendsOrderGames, RankTrendsOrderRise, RankTrendsOrderFall}

// RankTrendsOptions holds the optional filters for [Client.RankTrends].
type RankTrendsOptions struct {
	// Role counts only games played in this role. The API default is all
	// roles.
	Role Role
	// Window is the time window. The API default for this endpoint is the last
	// 30 days, not the current patch.
	Window StatsWindow
	// MinGames is how many games the Obsidian-only band and the Demigod+ band
	// must each have for a god to get a BandDelta, from 0 to 100,000. The API
	// default is 50.
	MinGames *int
	// Limit returns at most this many gods, from 1 to 500. The API default is
	// every god.
	Limit *int
	// Order is the order of the gods. The API default is most games first.
	Order RankTrendsOrder
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// RankTrends fetches rank trends: how each god's results change from the
// lowest SR band to the highest, for finding the gods that rise or fall with
// rank. The endpoint takes no rank.
func (c *Client) RankTrends(options *RankTrendsOptions) *Request[Response[RankTrends]] {
	o := orDefault(options)
	var q query
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	choice(&q, "order", o.Order, rankTrendsOrders)
	q.text("release", o.Release)
	type meta struct {
		releaseMeta
		ComputedAt *string           `json:"computedAt"`
		Scope      *RankTrendsScope  `json:"scope"`
		Sample     *RankFloorSamples `json:"sample"`
		Count      *RowCount         `json:"count"`
		Names      map[string]string `json:"names" api:"optional"`
	}
	return newRequest(c, "/v1/stats/ranks", q, func(gods []RankTrend, m meta) RankTrends {
		return RankTrends{
			Gods: gods, ComputedAt: m.ComputedAt, Scope: m.Scope,
			Samples: m.Sample, Count: m.Count, Names: m.Names,
		}
	})
}

// RankTrends is how each god's results move up the ranks.
type RankTrends struct {
	// Gods has one entry per god with games in scope, in the requested order.
	Gods []RankTrend `json:"gods"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Scope is the role, window and minimum games the API applied.
	Scope *RankTrendsScope `json:"scope"`
	// Samples is the whole cohort at each rank floor.
	Samples *RankFloorSamples `json:"samples"`
	// Count says how many gods passed the filters and how many were returned.
	Count *RowCount `json:"count"`
	// Names holds the display names of the god IDs in this response, keyed by
	// ID.
	Names map[string]string `json:"names" api:"optional"`
}

// RankTrendsScope is what a rank trends response covers.
type RankTrendsScope struct {
	// Role is the role counted, or nil for all roles.
	Role *Role `json:"role"`
	// Window is the time window.
	Window WindowScope `json:"window"`
	// MinGames is how many games each end band needed for a BandDelta: the
	// request's MinGames, or the API's default.
	MinGames int `json:"minGames"`
}

// RankTrend is one god's results by SR band and by rank floor.
type RankTrend struct {
	// God is the god ID, such as "god_87".
	God string `json:"god"`
	// Bands holds the god's results in each SR band, lowest band first. Bands
	// do not overlap: a game counts in exactly one.
	Bands []RankBandStats `json:"bands" api:"optional"`
	// BandDelta is the Demigod+ band's win rate minus the Obsidian-only band's,
	// from -1 to 1: positive when the god wins more at the top. It is nil
	// unless both bands have a win rate and the minimum number of games.
	BandDelta *float64 `json:"bandDelta"`
	// Floors holds the god's results at each rank floor, lowest floor first.
	// Each floor includes every higher rank.
	Floors []RankFloorStats `json:"floors" api:"optional"`
}

// PatchTrendsOrder is the order [Client.PatchTrends] returns gods in.
type PatchTrendsOrder string

// The orders patch trends can be asked for in.
const (
	// PatchTrendsOrderRise puts the biggest win-rate gains first. The API's
	// default.
	PatchTrendsOrderRise PatchTrendsOrder = "rise"
	// PatchTrendsOrderFall puts the biggest win-rate drops first.
	PatchTrendsOrderFall PatchTrendsOrder = "fall"
	// PatchTrendsOrderMostPlayed puts the most games on the current patch
	// first.
	PatchTrendsOrderMostPlayed PatchTrendsOrder = "most-played"
)

var patchTrendsOrders = []PatchTrendsOrder{PatchTrendsOrderRise, PatchTrendsOrderFall, PatchTrendsOrderMostPlayed}

// PatchTrendsOptions holds the optional filters for [Client.PatchTrends]. The
// endpoint always compares the previous patch with the current one, so there
// is no window to choose.
type PatchTrendsOptions struct {
	// Role counts only games played in this role, or in the god's main role.
	// The API default is all roles. The API accepts [RoleFilterMain] only
	// together with God.
	Role RoleFilter
	// God returns only this god, by name, slug or ID, even when it has fewer
	// games than the minimum. The API default is every god.
	God string
	// MinGames keeps only gods with at least this many games on each of the two
	// patches, from 0 to 100,000. The API default is 100. The API ignores it
	// when God is set.
	MinGames *int
	// Limit returns at most this many gods, from 1 to 500. The API default is
	// every god.
	Limit *int
	// Order is the order of the gods. The API default is the biggest win-rate
	// gains first.
	Order PatchTrendsOrder
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// PatchTrends fetches patch trends: how each god's win rate and pick rate
// changed from the previous patch to the current one, for finding the risers
// and fallers of a patch.
//
// When the previous patch has no stats the list is empty. While the current
// patch's stats are not computed yet, the request fails with
// [ErrorCodeStatsPending].
func (c *Client) PatchTrends(rank Rank, options *PatchTrendsOptions) *Request[Response[PatchTrends]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("god", o.God)
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	choice(&q, "order", o.Order, patchTrendsOrders)
	q.text("release", o.Release)
	type meta struct {
		statsMeta
		Scope          *PatchTrendsScope `json:"scope"`
		PreviousSample *StatsSample      `json:"previousSample"`
	}
	return newRequest(c, "/v1/stats/patches", q, func(gods []PatchTrend, m meta) PatchTrends {
		return PatchTrends{
			Gods: gods, ComputedAt: m.ComputedAt, Scope: m.Scope, Sample: m.Sample,
			PreviousSample: m.PreviousSample, Count: m.Count, Names: m.Names,
		}
	})
}

// PatchTrends is how each god's results changed from the previous patch to the
// current one. A change is not a patch note: it can come from the patch, from
// who plays the god, or from chance.
type PatchTrends struct {
	// Gods has one entry per god that passed the filters, in the requested
	// order. It is empty when the previous patch has no stats.
	Gods []PatchTrend `json:"gods"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Scope is the rank, role and two patch windows the API compared.
	Scope *PatchTrendsScope `json:"scope"`
	// Sample is the whole cohort on the current patch.
	Sample *StatsSample `json:"sample"`
	// PreviousSample is the whole cohort on the previous patch, or nil when
	// that patch has no stats.
	PreviousSample *StatsSample `json:"previousSample"`
	// Count says how many gods passed the filters and how many were returned.
	Count *RowCount `json:"count"`
	// Names holds the display names of the god IDs in this response, keyed by
	// ID.
	Names map[string]string `json:"names" api:"optional"`
}

// PatchTrend is one god's results on the previous and the current patch.
type PatchTrend struct {
	// God is the god ID, such as "god_87".
	God string `json:"god"`
	// Previous is the god's record on the previous patch.
	Previous PatchTrendRecord `json:"previous"`
	// Current is the god's record on the current patch.
	Current PatchTrendRecord `json:"current"`
	// WinRateDelta is the current win rate minus the previous one, from -1 to
	// 1. It is nil if either patch has no games.
	WinRateDelta *float64 `json:"winRateDelta"`
	// PickRateDelta is the current pick rate minus the previous one, from -1 to
	// 1. It is nil if either patch has no games.
	PickRateDelta *float64 `json:"pickRateDelta"`
}

// PatchTrendRecord is one god's record on one patch.
type PatchTrendRecord struct {
	// Patch is the patch's ID, such as "ob50".
	Patch string `json:"patch"`
	WinRecord
	// PickRate is the estimated share of matches in which a qualifying player
	// picked the god, from 0 to 1.
	PickRate *float64 `json:"pickRate"`
}

// PatchTrendsScope is what a patch trends response covers.
type PatchTrendsScope struct {
	// Rank is the rank floor.
	Rank RankFloor `json:"rank"`
	// Role is the role counted, or nil for all roles. After a request for the
	// god's main role, this is the role that resolved to.
	Role *Role `json:"role"`
	// Window is the current patch's window.
	Window WindowScope `json:"window"`
	// PreviousWindow is the previous patch's window, or nil when that patch has
	// no stats.
	PreviousWindow *WindowScope `json:"previousWindow"`
}
