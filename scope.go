package smitebrain

// Rank is a rank floor for stats. Each rank includes all higher ranks; the
// API has no data below Obsidian.
//
// A response can name a rank this version does not know, which is kept as the
// API sent it. A request accepts only the constants.
type Rank string

// The rank floors stats can be asked for.
const (
	// RankObsidian is Obsidian and above (3,800 SR).
	RankObsidian Rank = "obsidian"
	// RankMaster is Master and above (4,400 SR).
	RankMaster Rank = "master"
	// RankDemigod is Demigod and above (5,000 SR).
	RankDemigod Rank = "demigod"
)

var ranks = []Rank{RankObsidian, RankMaster, RankDemigod}

// Role is a Conquest role. The same type describes roles in responses and
// filters requests.
//
// A role this version does not know is kept as the API sent it. In a request
// a role is sent as it is, and the API rejects one it does not know.
type Role string

// The Conquest roles.
const (
	// RoleSolo is the solo lane.
	RoleSolo Role = "solo"
	// RoleJungle is the jungle.
	RoleJungle Role = "jungle"
	// RoleMid is the middle lane.
	RoleMid Role = "mid"
	// RoleCarry is the carry in the duo lane.
	RoleCarry Role = "carry"
	// RoleSupport is the support in the duo lane.
	RoleSupport Role = "support"
)

// RoleFilter says which role's games to count for one god: a named role, or
// whichever role the god is played in most. Convert a [Role] to get the
// former:
//
//	smitebrain.RoleFilter(smitebrain.RoleJungle)
type RoleFilter string

// RoleFilterMain is the god's main role: the one it was played in most at
// Obsidian and above over the last 30 days. If no main role is recorded, the
// API answers for all roles.
const RoleFilterMain RoleFilter = "main"

// StatsWindow is the time window stats are computed over: one of the
// constants, or a patch ID from the manifest, such as
//
//	smitebrain.StatsWindow("ob49")
type StatsWindow string

// The windows that are not named after a patch.
const (
	// WindowCurrentPatch is the patch that is live now.
	WindowCurrentPatch StatsWindow = "current-patch"
	// WindowPreviousPatch is the last completed patch.
	WindowPreviousPatch StatsWindow = "previous-patch"
	// WindowDays7 is the last 7 days.
	WindowDays7 StatsWindow = "7d"
	// WindowDays14 is the last 14 days.
	WindowDays14 StatsWindow = "14d"
	// WindowDays30 is the last 30 days.
	WindowDays30 StatsWindow = "30d"
)

// RankFloor is a rank floor as a response names it: the rank and every rank
// above it.
type RankFloor struct {
	// ID is the rank.
	ID Rank `json:"id"`
	// MinSR is the lowest SR included.
	MinSR int `json:"minSr"`
}

// WindowScope is the time window a response was computed over, with its dates
// and patches.
type WindowScope struct {
	// ID is the window the request selected, as a request would name it.
	ID StatsWindow `json:"id"`
	// Patch is the patch the window selects, such as "ob50". It is nil for a
	// window of days, which can span several patches.
	Patch *string `json:"patch"`
	// StartsAt is the inclusive start of the window, as an RFC 3339 timestamp
	// in UTC.
	StartsAt string `json:"startsAt"`
	// EndsAt is the exclusive end of the window, as an RFC 3339 timestamp in
	// UTC. For a stats window that is still open, this is when the stats were
	// computed. A recent-builds window ends at the publication cutoff or the
	// end of the patch, whichever came first.
	EndsAt string `json:"endsAt"`
	// Patches lists the IDs of the patches the window covers, oldest first.
	Patches []string `json:"patches" api:"optional"`
}
