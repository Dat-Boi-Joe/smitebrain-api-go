package smitebrain

// ItemsOptions holds the optional settings for [Client.Items].
type ItemsOptions struct {
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// Items fetches the full item catalogue in one call: every shop item,
// starter, relic, curio, consumable, god-specific item and aspect, plus the
// reserved identity of items removed from the game.
//
// This is a large response (about 300 kB) and counts toward the bulk limit of
// 30 requests per minute, so keep the result, and check it with
// [Request.IfNoneMatch] rather than downloading it again.
func (c *Client) Items(options *ItemsOptions) *Request[Response[[]Item]] {
	o := orDefault(options)
	var q query
	q.text("release", o.Release)
	return newDataRequest[[]Item](c, "/v1/items", q)
}

// ItemOptions holds the optional settings for [Client.Item].
type ItemOptions struct {
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// Item fetches one item: its cost, stats, direct recipe steps and icon, with
// the display names of the items its recipe refers to.
//
// item identifies the item: an item ID ("item_11") or aspect ID ("aspect_14"),
// a slug ("bloodforge"), the display name ("Bloodforge"), or a whole-word part
// of a name that matches only one item, which [ItemDetail].Requested then
// reports. Matching ignores case, and the identifier is percent-encoded for
// you. IDs are the stable choice. One that matches no item fails with
// [ErrorCodeNotFound].
func (c *Client) Item(item string, options *ItemOptions) *Request[Response[ItemDetail]] {
	o := orDefault(options)
	var q query
	q.text("release", o.Release)
	type meta struct {
		releaseMeta
		Names     map[string]string `json:"names" api:"optional"`
		Requested *RequestedItem    `json:"requested"`
	}
	return newRequest(c, "/v1/items/"+pathSegment(item), q, func(item Item, m meta) ItemDetail {
		return ItemDetail{Item: item, Names: m.Names, Requested: m.Requested}
	})
}

// Item is a piece of equipment from the catalogue: a shop item, starter,
// relic, curio, consumable, god-specific item or aspect, told apart by Type.
//
// An item that was removed from the game keeps only its reserved identity:
// ID, Name, Slug, GameID, Status, LastSeenPatch and Type. Its other fields are
// nil or empty.
type Item struct {
	// ID is the item ID, such as "item_11", or aspect ID, such as "aspect_14".
	ID string `json:"id"`
	// Name is the display name, such as "Bloodforge".
	Name string `json:"name"`
	// Slug is the current URL slug, such as "bloodforge".
	Slug string `json:"slug"`
	// GameID is the game's own numeric ID (its LegacyId), if one is known.
	GameID *int64 `json:"gameId"`
	// Status says whether the item is in the game catalogue.
	Status CatalogueStatus `json:"status"`
	// LastSeenPatch is the last patch the item was in the catalogue. It is set
	// only for removed items.
	LastSeenPatch *string `json:"lastSeenPatch"`
	// Type is the kind of equipment. For a removed item, the last known kind.
	Type ItemType `json:"type"`
	// God is the ID of the god that owns an aspect or a god-specific item. It
	// is nil for equipment any god can use, or if no owner is known.
	God *string `json:"god"`
	// Tier is the shop tier, 1 to 3 in the current catalogue. It is nil if the
	// game assigns none, as for starters, relics and aspects.
	Tier *int `json:"tier"`
	// Cost is the total cost in gold, or nil if the item is not bought with
	// gold.
	Cost *int `json:"cost"`
	// CombineCost is the extra gold needed to finish the recipe once its direct
	// ingredients (BuildsFrom) are owned.
	CombineCost *int `json:"combineCost"`
	// LevelRequired is the minimum in-match god level the recipe needs, or nil
	// if it has no level gate.
	LevelRequired *int `json:"levelRequired"`
	// HasActiveEffect says whether the item has an effect the player triggers.
	HasActiveEffect bool `json:"hasActiveEffect" api:"optional"`
	// Cooldown is the cooldown in seconds, or nil if the description states no
	// numeric cooldown.
	Cooldown *float64 `json:"cooldown"`
	// Stats lists the stat bonuses the item grants.
	Stats []ItemStat `json:"stats" api:"optional"`
	// PrimaryStat is the key of the stat the item's primary shop tag names,
	// such as "lifesteal", if it names one.
	PrimaryStat *string `json:"primaryStat"`
	// Summary is the game's short tooltip.
	Summary *string `json:"summary"`
	// Description is the item's effect text. It can span several lines.
	Description *string `json:"description"`
	// Keywords lists effect tags from the game files, such as "active items".
	Keywords []string `json:"keywords" api:"optional"`
	// Shop holds the filters the in-game shop lists the item under.
	Shop ItemShop `json:"shop" api:"optional"`
	// BuildsFrom lists the IDs of the direct recipe ingredients. An ingredient
	// needed twice is listed twice.
	BuildsFrom []string `json:"buildsFrom" api:"optional"`
	// BuildsInto lists the IDs of the direct upgrades that use this item as an
	// ingredient.
	BuildsInto []string `json:"buildsInto" api:"optional"`
	// UpgradeOf is the ID of the base starter or relic, for an upgraded one.
	UpgradeOf *string `json:"upgradeOf"`
	// Icon is the URL of the item's icon, or nil if no image was published.
	// Pass it to [Client.Media] as it is.
	Icon *string `json:"icon"`
	// URL is the item's page on smitebrain.com.
	URL *string `json:"url"`
}

// ItemType is the kind of equipment an item is. A kind this version does not
// know is kept as the API sent it.
type ItemType string

// The kinds of equipment.
const (
	// ItemTypeItem is an ordinary shop item.
	ItemTypeItem ItemType = "item"
	// ItemTypeStarter is a starter item, or an upgrade of one.
	ItemTypeStarter ItemType = "starter"
	// ItemTypeRelic is a relic, or an upgrade of one.
	ItemTypeRelic ItemType = "relic"
	// ItemTypeCurio is an item for the ward slot.
	ItemTypeCurio ItemType = "curio"
	// ItemTypeConsumable is a consumable, such as a potion or a ward.
	ItemTypeConsumable ItemType = "consumable"
	// ItemTypeGodItem is an item only one god can use.
	ItemTypeGodItem ItemType = "god-item"
	// ItemTypeAspect is a god's aspect. Its ID starts with "aspect_".
	ItemTypeAspect ItemType = "aspect"
)

// ItemStat is one stat bonus an [Item] grants.
type ItemStat struct {
	// Stat is the stat key, such as "lifesteal". The same keys appear in shop
	// filters. New keys can appear.
	Stat string `json:"stat"`
	// Label is the display label, such as "Lifesteal".
	Label string `json:"label"`
	// Value is the size of the bonus, in Unit.
	Value float64 `json:"value"`
	// Unit says whether Value is in points or percent. Flat and percent
	// penetration share one stat key, so check this before adding values.
	Unit StatUnit `json:"unit"`
}

// StatUnit is the unit of an [ItemStat] value. One this version does not know
// is kept as the API sent it.
type StatUnit string

// The stat units.
const (
	// StatUnitFlat is a raw point value.
	StatUnitFlat StatUnit = "flat"
	// StatUnitPercent is a percentage: 20 means 20%, not 0.20.
	StatUnitPercent StatUnit = "percent"
)

// ItemShop holds the in-game shop filters an [Item] is listed under. All
// three lists are empty for equipment the shop does not sell, such as aspects,
// and for removed items.
type ItemShop struct {
	// Categories lists shop categories, such as "tier3", "offensive" or
	// "relic". New names can appear.
	Categories []string `json:"categories" api:"optional"`
	// Roles lists the lanes whose shop filter shows the item.
	Roles []Role `json:"roles" api:"optional"`
	// Stats lists the stat keys of the shop's stat filters that show the item.
	// This is not the list of its bonuses: see [Item].Stats for those.
	Stats []string `json:"stats" api:"optional"`
}

// ItemDetail is one item with the display names of everything its recipe
// refers to.
type ItemDetail struct {
	// Item is the item.
	Item Item `json:"item"`
	// Names holds the display names of the IDs in this response, keyed by ID:
	// the item itself, its recipe ingredients and upgrades, and its god if it
	// has one.
	Names map[string]string `json:"names" api:"optional"`
	// Requested says what the request asked for and what it matched. It is set
	// only when the item was found by a partial name.
	Requested *RequestedItem `json:"requested"`
}

// RequestedItem is how a partial name in a request was resolved to an item.
type RequestedItem struct {
	// Input is the identifier the request used.
	Input string `json:"input"`
	// ID is the ID of the item it matched.
	ID string `json:"id"`
	// Name is the display name of the item it matched.
	Name string `json:"name"`
}
