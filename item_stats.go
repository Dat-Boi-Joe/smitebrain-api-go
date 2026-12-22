package smitebrain

// ItemStatsSort is the field [Client.ItemStats] sorts by, always descending.
type ItemStatsSort string

// The fields item stats can be sorted by.
const (
	// ItemStatsSortUseRate puts the highest use rate first. The API's default.
	ItemStatsSortUseRate ItemStatsSort = "useRate"
	// ItemStatsSortWinRateLowerBound puts the highest lower bound of the win
	// rate's 95% Wilson interval first. It discounts small samples.
	ItemStatsSortWinRateLowerBound ItemStatsSort = "winRateLowerBound"
	// ItemStatsSortWinRate puts the highest win rate first.
	ItemStatsSortWinRate ItemStatsSort = "winRate"
	// ItemStatsSortGames puts the most games first.
	ItemStatsSortGames ItemStatsSort = "games"
)

var itemStatsSorts = []ItemStatsSort{
	ItemStatsSortUseRate, ItemStatsSortWinRateLowerBound, ItemStatsSortWinRate, ItemStatsSortGames,
}

// ItemSlot is the equipment slot an item was held in. Item stats report it and
// can be filtered by it.
//
// A slot this version does not know is kept as the API sent it. A request
// accepts only the constants.
type ItemSlot string

// The equipment slots.
const (
	// ItemSlotStarter is the starter slot.
	ItemSlotStarter ItemSlot = "starter"
	// ItemSlotRelic is the relic slot.
	ItemSlotRelic ItemSlot = "relic"
	// ItemSlotCurio is the curio (ward) slot.
	ItemSlotCurio ItemSlot = "curio"
	// ItemSlotCore is the six main inventory slots.
	ItemSlotCore ItemSlot = "core"
	// ItemSlotUnrecorded means the match data did not record which slot held
	// the item. The API calls this slot "unknown".
	ItemSlotUnrecorded ItemSlot = "unknown"
)

var itemSlots = []ItemSlot{ItemSlotStarter, ItemSlotRelic, ItemSlotCurio, ItemSlotCore, ItemSlotUnrecorded}

// ItemStatsOptions holds the optional filters for [Client.ItemStats].
type ItemStatsOptions struct {
	// Role counts only games played in this role. The API default is all
	// roles.
	Role Role
	// Window is the time window. The API default is the current patch.
	Window StatsWindow
	// Sort is the field to sort by, descending. The API default is use rate.
	Sort ItemStatsSort
	// Slot keeps only this equipment slot. The API default is every slot.
	Slot ItemSlot
	// Effect keeps only items whose text matches these words, or a short form
	// such as "cdr", "anti heal", "crit" or "stun"; 1 to 128 characters.
	// Matching is by words, so "slow" also finds slow immunity. Each matching
	// row then carries an Excerpt.
	Effect string
	// MinGames keeps only rows with at least this many games, from 0 to
	// 100,000. The API default is 0.
	MinGames *int
	// Limit returns at most this many rows, from 1 to 500. The API default is
	// every row.
	Limit *int
	// IncludeComponents says whether the core slot includes items below tier 3,
	// which are components of finished items. The API default is false.
	IncludeComponents *bool
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// ItemStats fetches item stats by equipment slot for one ranked Conquest
// cohort: how often each starter, relic, curio and core item is held, and how
// its holders fare.
//
// A starter and its upgrade share one row, under the base starter. Aspects are
// not items here. Item win rates favour long, won games, so compare items
// within a slot.
func (c *Client) ItemStats(rank Rank, options *ItemStatsOptions) *Request[Response[ItemStatsList]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	choice(&q, "sort", o.Sort, itemStatsSorts)
	choice(&q, "slot", o.Slot, itemSlots)
	q.text("effect", o.Effect)
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	q.flag("includeComponents", o.IncludeComponents)
	q.text("release", o.Release)
	return newRequest(c, "/v1/stats/items", q, func(items []ItemSlotStats, m statsMeta) ItemStatsList {
		return ItemStatsList{Items: items, ComputedAt: m.ComputedAt, Sample: m.Sample, Count: m.Count, Names: m.Names}
	})
}

// ItemStatsDetailOptions holds the optional filters for
// [Client.ItemStatsDetail].
type ItemStatsDetailOptions struct {
	// Role counts only games played in this role. The API default is all
	// roles.
	Role Role
	// Window is the time window. The API default is the current patch.
	Window StatsWindow
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// ItemStatsDetail fetches one item's stats for one ranked Conquest cohort: its
// record in each equipment slot it is held in, its place among that slot's
// items, and up to ten gods that hold it most.
//
// item identifies the item as in [Client.Item]. A starter upgrade is answered
// with its base starter's stats, and [ItemUsageStats].Requested then names the
// upgrade. An aspect has no slots, so its answer fills
// [ItemUsageStats].Aspects instead.
func (c *Client) ItemStatsDetail(item string, rank Rank, options *ItemStatsDetailOptions) *Request[Response[ItemStatsDetail]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	q.text("role", string(o.Role))
	q.text("window", string(o.Window))
	q.text("release", o.Release)
	type meta struct {
		releaseMeta
		ComputedAt *string           `json:"computedAt"`
		Sample     *StatsSample      `json:"sample"`
		Names      map[string]string `json:"names" api:"optional"`
		Requested  *RequestedItem    `json:"requested"`
	}
	return newRequest(c, "/v1/stats/items/"+pathSegment(item), q, func(item ItemUsageStats, m meta) ItemStatsDetail {
		return ItemStatsDetail{Item: item, ComputedAt: m.ComputedAt, Sample: m.Sample, Names: m.Names, Requested: m.Requested}
	})
}

// ItemStatsList holds item stats for one ranked Conquest cohort.
type ItemStatsList struct {
	// Items has one row per item and slot with games in scope, in the requested
	// order. An item held in more than one slot has a row for each.
	Items []ItemSlotStats `json:"items"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort the rows are drawn from.
	Sample *StatsSample `json:"sample"`
	// Count says how many rows passed the filters and how many were returned.
	Count *RowCount `json:"count"`
	// Names holds the display names of the item IDs in this response, keyed by
	// ID.
	Names map[string]string `json:"names" api:"optional"`
}

// ItemSlotStats is how one item performs in one equipment slot.
type ItemSlotStats struct {
	// Item is the item ID, such as "item_32". In the starter slot this is the
	// base starter: a starter and its upgrade share one row.
	Item string `json:"item"`
	WinRecord
	// UseRate is the share of all player-games in scope with this item in this
	// slot, from 0 to 1.
	UseRate *float64 `json:"useRate"`
	// Type says what the catalogue says the item is.
	Type ItemType `json:"type"`
	// Tier is the shop tier. Tier 3 items are finished; lower tiers are
	// components. It is nil if the shop assigns the item no tier.
	Tier *int `json:"tier"`
	// Slot is the slot the item was held in.
	Slot ItemSlot `json:"slot"`
	// UpgradesTo is the item ID of the upgraded starter. It is nil for a
	// starter without an upgrade, and outside the starter slot.
	UpgradesTo *string `json:"upgradesTo"`
	// UpgradedGames is how many of the games ended holding the upgraded
	// starter. It is nil outside the starter slot.
	UpgradedGames *int `json:"upgradedGames"`
	// Excerpt is the line of the item's text that matched the Effect filter. It
	// is nil when the request had none.
	Excerpt *string `json:"excerpt"`
}

// ItemStatsDetail is one item's stats.
type ItemStatsDetail struct {
	// Item is the item's record in each slot and the gods that hold it most.
	Item ItemUsageStats `json:"item"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort the item's games are drawn from.
	Sample *StatsSample `json:"sample"`
	// Names holds the display names of the item, aspect and god IDs in this
	// response, keyed by ID.
	Names map[string]string `json:"names" api:"optional"`
	// Requested says what the request asked for and what it matched. It is set
	// only when the item was found by a partial name.
	Requested *RequestedItem `json:"requested"`
}

// ItemUsageStats is where one item stands in the slots it is held in, and who
// holds it. An ordinary item fills Slots; an aspect is not held in a slot and
// fills Aspects instead.
type ItemUsageStats struct {
	// Item is the item ID, such as "item_148", or aspect ID, such as
	// "aspect_54". For a starter upgrade this is its base starter.
	Item string `json:"item"`
	// Kind says whether these are an item's slot stats or an aspect's
	// comparison.
	Kind ItemStatsKind `json:"kind"`
	// Summary is the catalogue's one-line description, if it has one.
	Summary *string `json:"summary"`
	// Requested is the item ID the request named, when it differs from Item: a
	// starter upgrade, answered with its base starter's stats.
	Requested *string `json:"requested"`
	// Slots is the item's own record in each slot it is held in, with its place
	// among that slot's items. Read the item's win rate from here.
	Slots []ItemSlotRank `json:"slots" api:"optional"`
	// Aspects has, for an aspect, one row per god that played it, next to the
	// same god's games without an aspect.
	Aspects []AspectStats `json:"aspects" api:"optional"`
	// Gods lists up to ten gods with the most games holding the item, most
	// first. For an item held in several slots, each god counts in the slot
	// where it held the item most. It is nil when the API does not publish the
	// list.
	Gods []ItemGodStats `json:"gods" api:"nullable"`
}

// ItemStatsKind is which shape an [ItemUsageStats] has. A kind this version
// does not know is kept as the API sent it.
type ItemStatsKind string

// The shapes of item usage stats.
const (
	// ItemStatsKindItem is an item or starter family, with its slot ranks.
	ItemStatsKindItem ItemStatsKind = "item"
	// ItemStatsKindAspect is an aspect, with its comparison against no-aspect
	// games.
	ItemStatsKindAspect ItemStatsKind = "aspect"
)

// ItemSlotRank is an item's record in one slot, with its place among that
// slot's items.
type ItemSlotRank struct {
	// ItemSlotStats is the item's record in the slot: the same row
	// [Client.ItemStats] lists.
	ItemSlotStats
	// SlotRank is the item's place in this slot by use rate, starting at 1.
	SlotRank int `json:"slotRank"`
	// SlotItems is how many items the slot has rows for.
	SlotItems int `json:"slotItems"`
}

// ItemGodStats is how one of an item's most frequent holders fares with it.
type ItemGodStats struct {
	// God is the god ID, such as "god_5".
	God string `json:"god"`
	// Games counts the god's player-games holding the item that pass the
	// filters.
	Games int `json:"games"`
	// Wins is how many of those games were won.
	Wins int `json:"wins"`
	// WinRate is wins divided by games, from 0 to 1. It is nil with no games.
	WinRate *float64 `json:"winRate"`
	// UseRate is the share of this god's games that ended with the item, from 0
	// to 1.
	UseRate *float64 `json:"useRate"`
}
