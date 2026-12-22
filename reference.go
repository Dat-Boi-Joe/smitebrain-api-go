package smitebrain

// PatchesOptions holds the optional settings for [Client.Patches].
type PatchesOptions struct {
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// Patches lists the game's patches, newest first: when each started and
// ended, and which of them the release holds stats and kept builds for.
func (c *Client) Patches(options *PatchesOptions) *Request[Response[[]Patch]] {
	o := orDefault(options)
	var q query
	q.text("release", o.Release)
	return newDataRequest[[]Patch](c, "/v1/patches", q)
}

// Patch is a game patch.
type Patch struct {
	// ID is the patch ID, such as "ob50". Use it wherever the API takes a
	// patch.
	ID string `json:"id"`
	// Name is the display name, such as "Open Beta 50".
	Name string `json:"name"`
	// StartsAt is when the patch started, as an RFC 3339 timestamp in UTC.
	StartsAt string `json:"startsAt"`
	// EndsAt is when the next patch started, or nil if none is scheduled,
	// which is the case for the live patch.
	EndsAt *string `json:"endsAt"`
	// StatsWindow says whether stats for this patch are published in the
	// release, so that its ID can be used as a [StatsWindow].
	StatsWindow bool `json:"statsWindow"`
	// RecentBuilds says whether the release keeps recent builds for this
	// patch.
	RecentBuilds bool `json:"recentBuilds"`
}

// RanksOptions holds the optional settings for [Client.Ranks].
type RanksOptions struct {
	// Release pins the request to a release ID read from the manifest.
	Release string
	// SR returns only the ladder ranks that contain this Skill Rating. Nil
	// returns the whole ladder.
	SR *int
}

// Ranks reads the ranked ladder from the lowest rank to the highest, or the
// ranks that contain one Skill Rating (SR).
//
// An SR usually matches one rank, but Demigod and Deity share a range, so a
// high one can match both: Deity also needs a leaderboard place, which
// TopPlayers gives. StatsRank is the [Rank] to ask stats for.
func (c *Client) Ranks(options *RanksOptions) *Request[Response[[]LadderRank]] {
	o := orDefault(options)
	var q query
	q.text("release", o.Release)
	q.number("sr", o.SR)
	return newDataRequest[[]LadderRank](c, "/v1/ranks", q)
}

// LadderRank is one rank of the ranked ladder: a division such as Gold 2, or
// an undivided tier such as Demigod. It is not the rank floor a stats request
// takes, which is [Rank].
type LadderRank struct {
	// ID is the ladder rank ID, such as "gold-2" or "demigod".
	ID string `json:"id"`
	// Name is the display name, such as "Gold 2".
	Name string `json:"name"`
	// Tier is the tier that contains this rank, such as "gold".
	Tier string `json:"tier"`
	// Division is the number within the tier, or nil for an undivided rank.
	Division *int `json:"division"`
	// Order is the position on the ladder counted from the lowest SR, starting
	// at 1.
	Order int `json:"order"`
	// MinSR is the lowest Skill Rating of this rank.
	MinSR int `json:"minSr"`
	// MaxSR is the highest SR of this rank, or nil if it has no upper bound.
	MaxSR *int `json:"maxSr"`
	// TopPlayers is the lowest leaderboard place that still qualifies for a
	// rank with such a rule, as Deity has, or nil otherwise.
	TopPlayers *int `json:"topPlayers"`
	// StatsRank is the narrowest stats rank floor that includes this rank, or
	// nil below Obsidian, where the API has no stats.
	StatsRank *Rank `json:"statsRank"`
	// Description explains ranks that overlap, where SR alone does not decide
	// placement. It is nil for the others.
	Description *string `json:"description"`
}
