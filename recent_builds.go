package smitebrain

// BuildResult is how a match ended for the god's team. Builds report it and
// can be filtered by it.
//
// A result this version does not know is kept as the API sent it. A request
// accepts only the constants.
type BuildResult string

// The match results.
const (
	// BuildResultWin: the god's team won.
	BuildResultWin BuildResult = "win"
	// BuildResultLoss: the god's team lost.
	BuildResultLoss BuildResult = "loss"
)

var buildResults = []BuildResult{BuildResultWin, BuildResultLoss}

// BulkRecentBuildsOptions holds the optional filters for
// [Client.BulkRecentBuilds].
type BulkRecentBuildsOptions struct {
	// Role keeps only builds played in this role. The API default is all roles.
	Role Role
	// Window is the time window the matches were played in. The API default is
	// the last 30 days, which is also the longest: builds are not kept longer.
	// A patch ID works only for a patch that still has kept builds.
	Window StatsWindow
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// BulkRecentBuilds fetches the recent builds of every god in one call: what
// players ended real ranked Conquest matches holding, grouped by god.
//
// This is a large response (about 12 MB at Master and above) and counts toward
// the bulk limit of 30 requests per minute, so keep the result, and check it
// with [Request.IfNoneMatch] rather than downloading it again. For one god,
// use [Client.GodRecentBuilds].
//
// Before the builds of a release are published, the request fails with
// [ErrorCodeBuildsPending].
func (c *Client) BulkRecentBuilds(rank Rank, options *BulkRecentBuildsOptions) *Request[Response[RecentBuildsList]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	q.text("release", o.Release)
	return newRequest(c, "/v1/recent-builds", q, func(gods []GodBuilds, m buildsMeta) RecentBuildsList {
		return RecentBuildsList{Gods: gods, ComputedAt: m.ComputedAt, Scope: m.Scope, Count: m.Count, Names: m.Names}
	})
}

// GodRecentBuildsOptions holds the optional filters for
// [Client.GodRecentBuilds].
type GodRecentBuildsOptions struct {
	// Role keeps only builds played in this role, or in the god's main role.
	// The API default is all roles.
	Role RoleFilter
	// Window is the time window the matches were played in. The API default is
	// the last 30 days, which is also the longest: builds are not kept longer.
	// A patch ID works only for a patch that still has kept builds.
	Window StatsWindow
	// Result keeps only builds from wins, or only from losses. The API default
	// is both.
	Result BuildResult
	// Limit returns at most this many builds, newest first, from 1 to 500. The
	// API default is every build.
	Limit *int
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// GodRecentBuilds fetches one god's recent builds: what players ended real
// ranked Conquest matches holding on that god, newest first. The API keeps
// only the newest builds per god, rank and role, and none older than 30 days.
//
// god identifies the god as in [Client.God]. Before the builds of a release
// are published, the request fails with [ErrorCodeBuildsPending].
func (c *Client) GodRecentBuilds(god string, rank Rank, options *GodRecentBuildsOptions) *Request[Response[GodRecentBuilds]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	choice(&q, "result", o.Result, buildResults)
	q.number("limit", o.Limit)
	q.text("release", o.Release)
	return newRequest(c, "/v1/recent-builds/"+pathSegment(god), q, func(d GodBuilds, m buildsMeta) GodRecentBuilds {
		return GodRecentBuilds{GodBuilds: d, ComputedAt: m.ComputedAt, Scope: m.Scope, Count: m.Count, Names: m.Names}
	})
}

// buildsMeta is the part of meta the recent-builds endpoints send.
type buildsMeta struct {
	releaseMeta
	ComputedAt *string           `json:"computedAt"`
	Scope      *BuildScope       `json:"scope"`
	Count      *BuildCount       `json:"count"`
	Names      map[string]string `json:"names" api:"optional"`
}

// GodRecentBuilds is one god's recent builds.
type GodRecentBuilds struct {
	// GodBuilds holds the god's ID and its builds, newest first.
	GodBuilds
	// ComputedAt is when the builds were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Scope is the rank, role, window and result the builds were selected by.
	Scope *BuildScope `json:"scope"`
	// Count says how many builds matched the filters and how many were
	// returned.
	Count *BuildCount `json:"count"`
	// Names holds the display names of the god, item and aspect IDs in this
	// response, keyed by ID.
	Names map[string]string `json:"names" api:"optional"`
}

// RecentBuildsList holds the recent builds of every god.
type RecentBuildsList struct {
	// Gods has one entry per god with kept builds.
	Gods []GodBuilds `json:"gods"`
	// ComputedAt is when the builds were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Scope is the rank, role and window the builds were selected by.
	Scope *BuildScope `json:"scope"`
	// Count says how many builds matched the filters and how many were
	// returned. The counts are of builds across all gods, not of gods.
	Count *BuildCount `json:"count"`
	// Names holds the display names of the god, item and aspect IDs in this
	// response, keyed by ID.
	Names map[string]string `json:"names" api:"optional"`
}

// GodBuilds holds the recent builds of one god.
type GodBuilds struct {
	// God is the god ID, such as "god_83".
	God string `json:"god"`
	// Builds lists the god's builds.
	Builds []RecentBuild `json:"builds"`
}

// RecentBuild is what one player ended one finished ranked Conquest match
// holding, and who they played against. Builds carry no player name, match ID,
// exact time or SR.
type RecentBuild struct {
	// PlayedOn is the UTC date the match started, such as "2026-12-17".
	PlayedOn string `json:"playedOn"`
	// Patch is the ID of the patch the match was played on, such as "ob50". It
	// is nil outside known patch dates.
	Patch *string `json:"patch"`
	// Role is the role the god was played in.
	Role Role `json:"role"`
	// Result says whether the god's team won.
	Result BuildResult `json:"result"`
	// Aspect is the aspect ID, such as "aspect_27". Nil means no aspect when
	// AspectKnown is true, and an unknown one when it is false.
	Aspect *string `json:"aspect"`
	// AspectKnown is false when the aspect was not reported or could not be
	// identified.
	AspectKnown bool `json:"aspectKnown"`
	// Equipment is what was held at the end of the match, in display order: the
	// aspect if one was played, the starter, the relic, the main inventory by
	// position, then curios. Unknown slots come last. This is not the order the
	// items were bought in, which the API does not know.
	Equipment []BuildEquipment `json:"equipment" api:"optional"`
	// Opponents lists the god IDs of the known enemy gods, lowest ID number
	// first.
	Opponents []string `json:"opponents" api:"optional"`
}

// BuildEquipment is one equipment slot of a [RecentBuild] and the item in it.
type BuildEquipment struct {
	// Slot is the slot the equipment was held in.
	Slot BuildSlot `json:"slot"`
	// Position is the display position within the inventory: main items start at
	// 1; Vulcan mods and curios follow at 7, or after the last main item. It is
	// nil for the starter, relic and aspect slots, for unknown slots and for
	// derived equipment. It is not the purchase order.
	Position *int `json:"position"`
	// Item is the item ID ("item_110") or aspect ID ("aspect_27"). Nil means
	// the slot was reported but the item in it was not identified.
	Item *string `json:"item"`
	// Type says what the catalogue says the item is, or nil if it is not known.
	Type *ItemType `json:"type"`
	// Tier is the shop tier. It is nil if the shop assigns the item no tier or
	// the item is unknown.
	Tier *int `json:"tier"`
	// Derived is true for equipment the god granted rather than the player
	// bought, such as Genie's Lamp. The API leaves the field out otherwise.
	Derived bool `json:"derived,omitempty" api:"optional"`
}

// BuildSlot is the slot a [BuildEquipment] was held in. A slot this version
// does not know is kept as the API sent it.
type BuildSlot string

// The slots of a build.
const (
	// BuildSlotStarter is the starter slot.
	BuildSlotStarter BuildSlot = "starter"
	// BuildSlotRelic is the relic slot.
	BuildSlotRelic BuildSlot = "relic"
	// BuildSlotAspect is the god's aspect.
	BuildSlotAspect BuildSlot = "aspect"
	// BuildSlotCore is the main inventory.
	BuildSlotCore BuildSlot = "core"
	// BuildSlotCurio is the curio slot.
	BuildSlotCurio BuildSlot = "curio"
	// BuildSlotUnidentified is a slot the match report did not identify. The
	// API calls it "unknown".
	BuildSlotUnidentified BuildSlot = "unknown"
)

// BuildScope is the rank, role, window and result recent builds were selected
// by.
type BuildScope struct {
	// Rank is the rank floor.
	Rank RankFloor `json:"rank"`
	// Role is the role the builds were narrowed to, or nil for all roles. When
	// the request asked for the god's main role, this is the role that resolved
	// to.
	Role *Role `json:"role"`
	// RoleRequested is [RoleFilterMain] when the request asked for the god's
	// main role, and nil otherwise.
	RoleRequested *RoleFilter `json:"roleRequested"`
	// Window is the time window.
	Window WindowScope `json:"window"`
	// Result is the result filter the request set, if any.
	Result *BuildResult `json:"result"`
}

// BuildCount is how many builds a recent-builds response matched and returned.
// The counts are of builds, not of gods.
type BuildCount struct {
	// Matched counts kept builds that passed the filters, before the limit.
	Matched int `json:"matched"`
	// Returned counts builds returned after the limit, across all gods in the
	// response.
	Returned int `json:"returned"`
	// Kept is the most builds the API keeps per god, rank floor and role.
	Kept int `json:"kept"`
}
