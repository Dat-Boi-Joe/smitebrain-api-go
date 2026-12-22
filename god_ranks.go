package smitebrain

// GodRankStatsOptions holds the optional filters for [Client.GodRankStats].
type GodRankStatsOptions struct {
	// Role counts only games played in this role, or in the god's main role.
	// The API default is all roles.
	Role RoleFilter
	// Window is the time window. The API default is the current patch. One
	// patch can hold few games per band, so consider [WindowDays30].
	Window StatsWindow
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// GodRankStats fetches one god's results by rank: in each exclusive SR band,
// and at each rank floor. It takes no rank, because it answers for all of
// them.
//
// god identifies the god as in [Client.God].
func (c *Client) GodRankStats(god string, options *GodRankStatsOptions) *Request[Response[GodRankStats]] {
	o := orDefault(options)
	var q query
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	q.text("release", o.Release)
	type meta struct {
		releaseMeta
		ComputedAt *string           `json:"computedAt"`
		Sample     *RankFloorSamples `json:"sample"`
		Names      map[string]string `json:"names" api:"optional"`
	}
	return newRequest(c, "/v1/stats/gods/"+pathSegment(god)+"/ranks", q, func(d RankTrend, m meta) GodRankStats {
		return GodRankStats{RankTrend: d, ComputedAt: m.ComputedAt, Sample: m.Sample, Names: m.Names}
	})
}

// GodRankStats is one god's results by rank.
type GodRankStats struct {
	// RankTrend holds the god's ID and its results in each SR band and at each
	// rank floor. BandDelta needs 50 games in each end band.
	RankTrend
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort at each rank floor.
	Sample *RankFloorSamples `json:"sample"`
	// Names holds the display names of the god IDs in this response, keyed by
	// ID.
	Names map[string]string `json:"names" api:"optional"`
}

// RankBand is an exclusive SR band: one rank's range of SR without the ranks
// above it, so that it overlaps no other band. A band this version does not
// know is kept as the API sent it.
type RankBand string

// The SR bands.
const (
	// RankBandObsidianOnly is Obsidian, below Master.
	RankBandObsidianOnly RankBand = "obsidian-only"
	// RankBandMasterOnly is Master, below Demigod.
	RankBandMasterOnly RankBand = "master-only"
	// RankBandDemigodPlus is Demigod and everything above it, Deity included.
	RankBandDemigodPlus RankBand = "demigod-plus"
)

// RankBandStats is a god's results in one exclusive SR band.
type RankBandStats struct {
	// Band says which band this is.
	Band RankBand `json:"band"`
	// MinSR is the lowest SR in the band.
	MinSR int `json:"minSr"`
	// MaxSR is the highest SR in the band. It is nil for the top band, which
	// has no upper limit.
	MaxSR *int `json:"maxSr"`
	WinRecord
}

// RankFloorStats is a god's results at one rank floor, which includes every
// higher rank.
type RankFloorStats struct {
	// Rank is the rank floor.
	Rank RankFloor `json:"rank"`
	WinRecord
	// PickRate is the estimated share of matches in which a player at or above
	// the floor picked the god, from 0 to 1.
	PickRate *float64 `json:"pickRate"`
}

// RankFloorSamples is the whole cohort at each rank floor: every god's games,
// not only one god's.
type RankFloorSamples struct {
	// Obsidian is Obsidian and above.
	Obsidian StatsSample `json:"obsidian"`
	// Master is Master and above.
	Master StatsSample `json:"master"`
	// Demigod is Demigod and above.
	Demigod StatsSample `json:"demigod"`
}

// ForRank returns the cohort at rank and above. ok is false if rank is not one
// of the constants.
func (s RankFloorSamples) ForRank(rank Rank) (sample StatsSample, ok bool) {
	switch rank {
	case RankObsidian:
		return s.Obsidian, true
	case RankMaster:
		return s.Master, true
	case RankDemigod:
		return s.Demigod, true
	default:
		return StatsSample{}, false
	}
}
