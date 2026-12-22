package smitebrain

// GodsOptions holds the optional settings for [Client.Gods].
type GodsOptions struct {
	// Release pins the request to a release ID read from the manifest, so that
	// several requests return one consistent data set. Once the API moves to a
	// newer release, a pinned request fails with [ErrorCodeReleaseExpired]:
	// read the manifest again.
	Release string
}

// Gods fetches the full god catalogue in one call.
//
// This is a large response (close to 1 MB) and counts toward the bulk limit
// of 30 requests per minute, so keep the result, and check it with
// [Request.IfNoneMatch] rather than downloading it again.
func (c *Client) Gods(options *GodsOptions) *Request[Response[[]God]] {
	o := orDefault(options)
	var q query
	q.text("release", o.Release)
	return newDataRequest[[]God](c, "/v1/gods", q)
}

// GodOptions holds the optional settings for [Client.God].
type GodOptions struct {
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// God fetches one god's full profile, the same one [Client.Gods] lists.
//
// god identifies the god. Prefer its ID ("god_87"), which never changes; a
// slug ("thor") and the display name ("Hua Mulan") work too, as does a
// partial name when it matches whole words of exactly one god. Matching
// ignores case, and the identifier is percent-encoded for you. It must not be
// empty. One that matches no god fails with [ErrorCodeNotFound].
func (c *Client) God(god string, options *GodOptions) *Request[Response[God]] {
	o := orDefault(options)
	var q query
	q.text("release", o.Release)
	return newDataRequest[God](c, "/v1/gods/"+pathSegment(god), q)
}

// God is a god's full profile: identity, classification and the kit
// (abilities, base stats, aspects and skins).
//
// A god that was removed from the game keeps only its reserved identity: ID,
// Name, Slug, GameID, Status and LastSeenPatch. Its other fields are nil or
// empty.
type God struct {
	// ID is the god ID, such as "god_87". Use it to refer to the god elsewhere
	// in the API.
	ID string `json:"id"`
	// Name is the display name, such as "Thor".
	Name string `json:"name"`
	// Slug is the current URL slug, such as "thor".
	Slug string `json:"slug"`
	// GameID is the game's own numeric ID (its LegacyId), if one is known.
	GameID *int64 `json:"gameId"`
	// Status says whether the god is in the game catalogue.
	Status CatalogueStatus `json:"status"`
	// LastSeenPatch is the last patch the god was in the catalogue. It is set
	// only for removed gods.
	LastSeenPatch *string `json:"lastSeenPatch"`
	// Title is the title shown in the game, such as "God of Thunder".
	Title *string `json:"title"`
	// Pantheon is the display name of the pantheon, such as "Norse".
	Pantheon *string `json:"pantheon"`
	// Summary is the game's one-line tagline.
	Summary *string `json:"summary"`
	// Bio is the game's short biography.
	Bio *string `json:"bio"`
	// Lore is the game's longer story.
	Lore *string `json:"lore"`
	// RecommendedRoles lists the roles the game recommends, strongest first.
	RecommendedRoles []Role `json:"recommendedRoles" api:"optional"`
	// Range is the basic attack range category.
	Range *AttackRange `json:"range"`
	// BasicAttack is the basic attack damage type.
	BasicAttack *DamageType `json:"basicAttack"`
	// Resource is the god's primary resource.
	Resource *Resource `json:"resource"`
	// Classes lists character archetypes assigned by the game, such as
	// "warrior". It is nil if the game files do not say.
	Classes []string `json:"classes" api:"nullable"`
	// Descriptors lists gameplay tags from the game files, such as "lockdown".
	Descriptors []string `json:"descriptors" api:"optional"`
	// DefaultSkin is the ID of the base skin, such as "skin_726", if the
	// catalogue identifies it.
	DefaultSkin *string `json:"defaultSkin"`
	// Icon is the URL of the god's icon, or nil if no image was published.
	// Pass it to [Client.Media] as it is.
	Icon *string `json:"icon"`
	// URL is the god's page on smitebrain.com.
	URL *string `json:"url"`
	// Ratings holds the game's ratings of the god's offense, defense and
	// abilities. It is nil for a removed god.
	Ratings *GodRatings `json:"ratings"`
	// Scaling holds the game's ratings of how well the god uses Strength and
	// Intelligence. It is nil for a removed god.
	Scaling *GodScaling `json:"scaling"`
	// BaseStats says how each base stat grows with level, one curve per stat.
	BaseStats []BaseStat `json:"baseStats" api:"optional"`
	// XPToReach is the total in-match XP needed to reach each level, by
	// ascending level.
	XPToReach []XPThreshold `json:"xpToReach" api:"optional"`
	// Abilities is the default kit, in slot order: the passive first, then the
	// standard abilities, then the ultimate.
	Abilities []Ability `json:"abilities" api:"optional"`
	// AlternateAbilities lists abilities that a stance or form swaps in for
	// default ones. Each names its Stance and replaces the default ability in
	// the same Slot. It is empty for most gods.
	AlternateAbilities []Ability `json:"alternateAbilities" api:"optional"`
	// Aspects lists the aspects the god can take.
	Aspects []GodAspect `json:"aspects" api:"optional"`
	// Skins lists the god's skins. DefaultSkin names the base one.
	Skins []Skin `json:"skins" api:"optional"`
}

// CatalogueStatus says whether a god or item is in the game catalogue. A
// status this version does not know is kept as the API sent it.
type CatalogueStatus string

// The catalogue statuses.
const (
	// CatalogueStatusActive: present in the game catalogue.
	CatalogueStatusActive CatalogueStatus = "active"
	// CatalogueStatusRemoved: removed from the game; only the reserved identity
	// remains.
	CatalogueStatusRemoved CatalogueStatus = "removed"
)

// AttackRange is a god's basic attack range category. One this version does
// not know is kept as the API sent it.
type AttackRange string

// The attack ranges.
const (
	// AttackRangeMelee is melee basic attacks.
	AttackRangeMelee AttackRange = "melee"
	// AttackRangeRanged is ranged basic attacks.
	AttackRangeRanged AttackRange = "ranged"
)

// DamageType is a damage type. One this version does not know is kept as the
// API sent it.
type DamageType string

// The damage types.
const (
	// DamageTypePhysical is physical damage.
	DamageTypePhysical DamageType = "physical"
	// DamageTypeMagical is magical damage.
	DamageTypeMagical DamageType = "magical"
)

// Resource is the primary resource a god spends on abilities. One this
// version does not know is kept as the API sent it.
type Resource string

// The resources.
const (
	// ResourceMana is mana, the usual resource.
	ResourceMana Resource = "mana"
	// ResourceSpirit is spirit.
	ResourceSpirit Resource = "spirit"
	// ResourceRage is rage.
	ResourceRage Resource = "rage"
	// ResourceHealth is health.
	ResourceHealth Resource = "health"
	// ResourceOmi is omi.
	ResourceOmi Resource = "omi"
)
