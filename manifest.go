package smitebrain

// Manifest fetches the API manifest: the current release, the available time
// windows, the bulk download URLs and the licence terms.
//
// The API serves it no-cache, so its CacheLifetime is zero: read it again
// (about once a minute is suggested) to notice a new release. Reading it with
// [Request.IfNoneMatch] keeps that cheap.
func (c *Client) Manifest() *Request[Response[Manifest]] {
	return newDataRequest[Manifest](c, "/v1", query{})
}

// Manifest is the API manifest.
type Manifest struct {
	// Stability is the API's stability level, "beta" at the time of writing.
	Stability string `json:"stability"`
	// Release is the ID of the data release every other response is computed
	// from.
	Release string `json:"release"`
	// CataloguePatch is the patch the god and item catalogue describes.
	CataloguePatch string `json:"cataloguePatch"`
	// Catalogue is the content version of the catalogue.
	Catalogue VersionTag `json:"catalogue"`
	// CurrentPatch is the patch [WindowCurrentPatch] refers to.
	CurrentPatch string `json:"currentPatch"`
	// StatsComputedAt is when the stats were last recomputed, as an RFC 3339
	// timestamp.
	StatsComputedAt string `json:"statsComputedAt"`
	// RecentBuilds is the content version of the recent-builds data.
	RecentBuilds VersionTag `json:"recentBuilds"`
	// Scopes says which ranks, roles and time windows stats can be scoped to.
	Scopes Scopes `json:"scopes"`
	// Bulk holds the URLs of the bulk downloads for this release.
	Bulk BulkURLs `json:"bulk"`
	// Links holds documentation and related links, keyed by name.
	Links map[string]string `json:"links" api:"optional"`
	// Notes holds free-text notes about the data.
	Notes []string `json:"notes" api:"optional"`
	// License holds the licence terms for the data.
	License License `json:"license"`
}

// VersionTag is an opaque content version. It changes when the content does.
type VersionTag struct {
	// Version identifies the content.
	Version string `json:"version"`
}

// Scopes is what stats can be scoped to.
type Scopes struct {
	// Ranks lists the rank floors. Each rank includes all higher ranks.
	Ranks []RankScope `json:"ranks"`
	// Roles lists the roles.
	Roles []Role `json:"roles"`
	// Samples holds sample sizes, keyed by window and then by rank. The API
	// may send null for a window without stats, which reads as a nil map.
	Samples map[StatsWindow]map[Rank]SampleSize `json:"samples" api:"optional"`
	// Windows lists the time windows stats are available for.
	Windows []Window `json:"windows"`
}

// RankScope is a rank floor stats can be filtered to.
type RankScope struct {
	// ID is the rank.
	ID Rank `json:"id"`
	// MinSR is the lowest SR included.
	MinSR int `json:"minSr"`
	// Label is a display label, such as "Master and above".
	Label string `json:"label"`
}

// SampleSize is how much data backs a window at a rank.
type SampleSize struct {
	// Matches counts matches with at least one qualifying player.
	Matches int `json:"matches"`
	// Games counts qualifying player-games.
	Games int `json:"games"`
}

// Window is a time window stats are available for.
type Window struct {
	// ID is the window, as a request takes it.
	ID StatsWindow `json:"id"`
	// Patch is the patch this window covers, or nil for a window of days.
	Patch *string `json:"patch"`
	// Name is the display name of the patch, or nil for a window of days.
	Name *string `json:"name"`
	// Status is the availability: "ready" when stats can be queried.
	Status string `json:"status"`
	// StartsAt is the start of the window, as an RFC 3339 timestamp.
	StartsAt *string `json:"startsAt"`
	// EndsAt is the end of the window, as an RFC 3339 timestamp.
	EndsAt *string `json:"endsAt"`
	// Version is the content version of the window's stats.
	Version *string `json:"version"`
}

// BulkURLs holds the URLs of the bulk downloads for the current release.
type BulkURLs struct {
	// Gods is the full god catalogue.
	Gods string `json:"gods"`
	// Items is the full item catalogue.
	Items string `json:"items"`
	// GodDetails holds god detail stats, keyed by rank and then by role ID or
	// "all".
	GodDetails map[Rank]map[string]string `json:"godDetails" api:"optional"`
	// RecentBuilds holds recent builds, keyed by rank.
	RecentBuilds map[Rank]string `json:"recentBuilds" api:"optional"`
}

// License holds the licence terms for the data the API serves.
type License struct {
	// Stats holds the terms for the stats, including how to credit them.
	Stats string `json:"stats"`
	// Attribution is the credit line to show, such as "Stats by smitebrain".
	Attribution string `json:"attribution"`
	// GameContent is the ownership notice for game names, text and art.
	GameContent string `json:"gameContent"`
}
