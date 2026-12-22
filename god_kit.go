package smitebrain

import "encoding/json"

// KitStat is a game stat that a god's kit refers to: the stat a [BaseStat]
// curve describes, or one an ability scales with. These are the game's own
// keys. One this version does not know is kept as the API sent it.
type KitStat string

// The kit stats.
const (
	// KitStatHealth is maximum health.
	KitStatHealth KitStat = "health"
	// KitStatMana is maximum mana.
	KitStatMana KitStat = "mana"
	// KitStatHealthRegen is health regenerated over time.
	KitStatHealthRegen KitStat = "healthRegen"
	// KitStatManaRegen is mana regenerated over time.
	KitStatManaRegen KitStat = "manaRegen"
	// KitStatPhysicalProtection is protection against physical damage.
	KitStatPhysicalProtection KitStat = "physicalProtection"
	// KitStatMagicalProtection is protection against magical damage.
	KitStatMagicalProtection KitStat = "magicalProtection"
	// KitStatMovementSpeed is movement speed.
	KitStatMovementSpeed KitStat = "movementSpeed"
	// KitStatBaseAttackSpeed is basic attacks per second before attack speed
	// bonuses.
	KitStatBaseAttackSpeed KitStat = "baseAttackSpeed"
	// KitStatAttackDamage is basic attack damage.
	KitStatAttackDamage KitStat = "attackDamage"
	// KitStatAttackSpeed is the attack speed bonus, in percent.
	KitStatAttackSpeed KitStat = "attackSpeed"
	// KitStatStrength is Strength. Abilities scale with it; it is not a base
	// stat.
	KitStatStrength KitStat = "strength"
	// KitStatIntelligence is Intelligence. Abilities scale with it; it is not
	// a base stat.
	KitStatIntelligence KitStat = "intelligence"
	// KitStatLevel is the god's level. Some abilities scale with it.
	KitStatLevel KitStat = "level"
	// KitStatPhysicalProtectionItem is physical protection gained from items.
	KitStatPhysicalProtectionItem KitStat = "physicalProtectionItem"
	// KitStatMagicalProtectionItem is magical protection gained from items.
	KitStatMagicalProtectionItem KitStat = "magicalProtectionItem"
)

// GodRatings holds the game's ratings of a god, usually from 1 to 5.
type GodRatings struct {
	// Offense is how much damage the god deals.
	Offense Rating `json:"offense"`
	// Defense is how much damage the god withstands.
	Defense Rating `json:"defense"`
	// Ability is how much the god relies on abilities.
	Ability Rating `json:"ability"`
}

// Rating is one of a god's ratings: where the god starts a match and what it
// can grow into.
type Rating struct {
	// Start is the starting rating, or nil if the game files do not say.
	Start *float64 `json:"start"`
	// Potential is the potential rating, or nil if the game files do not say.
	Potential *float64 `json:"potential"`
}

// GodScaling holds the game's ratings of how well a god uses Strength and
// Intelligence, usually from 1 to 5. These are not ability coefficients; for
// those see [AbilityScaling].
type GodScaling struct {
	// Strength is the Strength rating, or nil if the game files do not say.
	Strength *float64 `json:"strength"`
	// Intelligence is the Intelligence rating, or nil if the game files do not
	// say.
	Intelligence *float64 `json:"intelligence"`
}

// BaseStat is how one of a god's base stats grows with level.
type BaseStat struct {
	// Stat is the stat the curve describes.
	Stat KitStat `json:"stat"`
	// Points holds points on the curve, by ascending level. Interpolate
	// linearly between them.
	Points []StatPoint `json:"points" api:"optional"`
}

// StatPoint is a point on a [BaseStat] curve. In JSON it is a [level, value]
// pair.
type StatPoint struct {
	// Level is the god's level, from 1.
	Level int
	// Value is the stat's value at that level.
	Value float64
}

func (p *StatPoint) elements() (first, second any) { return &p.Level, &p.Value }

// MarshalJSON writes the point as the API does, as a [level, value] pair.
func (p StatPoint) MarshalJSON() ([]byte, error) { return json.Marshal([]any{p.Level, p.Value}) }

// UnmarshalJSON reads a [level, value] pair.
func (p *StatPoint) UnmarshalJSON(data []byte) error { return decodeJSON(data, p) }

// XPThreshold is the total in-match XP a god needs to reach a level. In JSON
// it is a [level, xp] pair.
type XPThreshold struct {
	// Level is the level reached.
	Level int
	// XP is the cumulative XP needed to reach it. Level 1 needs none.
	XP int
}

func (t *XPThreshold) elements() (first, second any) { return &t.Level, &t.XP }

// MarshalJSON writes the threshold as the API does, as a [level, xp] pair.
func (t XPThreshold) MarshalJSON() ([]byte, error) { return json.Marshal([]any{t.Level, t.XP}) }

// UnmarshalJSON reads a [level, xp] pair.
func (t *XPThreshold) UnmarshalJSON(data []byte) error { return decodeJSON(data, t) }

// Ability is one ability of a god's kit.
//
// Lists named ByRank, and Cooldown, hold one number per ability rank, or a
// single number when the value is the same at every rank.
type Ability struct {
	// Slot is the index in game order: 0 is the passive, 1 to 3 the standard
	// abilities, 4 and up the ultimates. An alternate ability replaces the
	// default ability in the same slot.
	Slot int `json:"slot"`
	// Kind says whether this is a passive, a standard ability or an ultimate.
	Kind AbilityKind `json:"kind"`
	// Effect is the game's short effect label, such as "Stun".
	Effect *string `json:"effect"`
	// Name is the display name, such as "Tectonic Rift".
	Name string `json:"name"`
	// Description is the tooltip, with its rank values written out, when
	// known.
	Description *string `json:"description"`
	// Cooldown is the cooldown in seconds, or nil when the ability has none.
	Cooldown []float64 `json:"cooldown" api:"nullable"`
	// Costs says what the ability costs to use. It is empty when it is free.
	Costs []AbilityCost `json:"costs" api:"optional"`
	// Values holds the numbers behind the tooltip, such as damage by rank.
	Values []AbilityValue `json:"values" api:"optional"`
	// Scalings says how the ability's values grow with the god's stats.
	Scalings []AbilityScaling `json:"scalings" api:"optional"`
	// Icon is the URL of the ability's icon, or nil if no image was published,
	// which is common for alternate abilities. Pass it to [Client.Media] as it
	// is.
	Icon *string `json:"icon"`
	// Stance is the stance or form in which this ability is available, such as
	// "Light Stance". It is nil for abilities of the default kit.
	Stance *string `json:"stance"`
}

// AbilityKind says what an ability is. A kind this version does not know is
// kept as the API sent it.
type AbilityKind string

// The ability kinds.
const (
	// AbilityKindPassive is the passive, at slot 0.
	AbilityKindPassive AbilityKind = "passive"
	// AbilityKindAbility is a standard ability, at slots 1 to 3.
	AbilityKindAbility AbilityKind = "ability"
	// AbilityKindUltimate is an ultimate, at slot 4 and up.
	AbilityKindUltimate AbilityKind = "ultimate"
)

// AbilityCost is one cost of using an [Ability].
type AbilityCost struct {
	// Label is the game's label for the cost, usually "Cost". What is spent is
	// the god's primary Resource.
	Label string `json:"label"`
	// ByRank is the cost at each rank.
	ByRank []float64 `json:"byRank" api:"optional"`
}

// AbilityValue is one named number of an [Ability], such as its damage.
type AbilityValue struct {
	// Name is the game's label for the value, such as "Damage".
	Name string `json:"name"`
	// ByRank is the value at each rank.
	ByRank []float64 `json:"byRank" api:"optional"`
}

// AbilityScaling is how one value of an [Ability] grows with the god's stats.
type AbilityScaling struct {
	// Name is the game's internal name, such as "Damage_Scaling".
	Name string `json:"name"`
	// Terms lists the stats that contribute, each with its coefficient.
	Terms []ScalingTerm `json:"terms" api:"optional"`
}

// ScalingTerm is one stat's contribution to an [AbilityScaling].
type ScalingTerm struct {
	// Stat is the stat scaled with, or nil if the game files do not name it.
	Stat *KitStat `json:"stat"`
	// ByRank is the raw coefficient at each rank: 0.25 means 25% of the stat.
	ByRank []float64 `json:"byRank" api:"optional"`
}

// GodAspect is an aspect a god can take: an alternative way to play the god.
type GodAspect struct {
	// ID is the aspect ID, such as "aspect_31". It is also the aspect's ID in
	// the item catalogue.
	ID string `json:"id"`
	// GameID is the game's own numeric ID (its LegacyId), if one is known.
	GameID *int64 `json:"gameId"`
	// Slug is the current URL slug, such as "aspect-of-thunderstruck".
	Slug string `json:"slug"`
	// Name is the display name, such as "Aspect of Thunderstruck".
	Name string `json:"name"`
	// Description says what the aspect changes, if the game files say.
	Description *string `json:"description"`
	// Icon is the URL of the aspect's icon, or nil if no image was published.
	// Pass it to [Client.Media] as it is.
	Icon *string `json:"icon"`
}

// Skin is a skin of a god, with its recolors.
type Skin struct {
	// ID is the skin ID, such as "skin_642".
	ID string `json:"id"`
	// GameID is the game's own numeric ID (its LegacyId), if one is known.
	GameID *int64 `json:"gameId"`
	// Name is the display name, such as "Frosted Fury".
	Name string `json:"name"`
	// Rarity is the game's numeric collection tier, or nil if the game files
	// do not say. The tiers have no published names.
	Rarity *int `json:"rarity"`
	// Source says how the skin was tagged as acquired, such as "cross gen", or
	// nil if untagged. It does not say whether the skin is still available.
	Source *string `json:"source"`
	// Recolors lists the skin's recolors.
	Recolors []SkinRecolor `json:"recolors" api:"optional"`
	// Image is the URL of the skin's card art, or nil if no image was
	// published. Pass it to [Client.Media] as it is.
	Image *string `json:"image"`
}

// SkinRecolor is a recolor of a [Skin].
type SkinRecolor struct {
	// ID is the skin ID of the recolor, such as "skin_3".
	ID string `json:"id"`
	// GameID is the game's own numeric ID (its LegacyId), if one is known.
	GameID *int64 `json:"gameId"`
	// Name is the display name, such as "Soul Piercer - Frigid Warden".
	Name string `json:"name"`
}
