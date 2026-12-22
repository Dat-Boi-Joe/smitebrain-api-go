package smitebrain

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// MaxOpponents is the most opponents the API accepts in one request.
const MaxOpponents = 5

// The reasons gods cannot be used as [Opponents]. [NewOpponents] returns an
// [*ArgumentError] that wraps one of them.
var (
	// ErrNoOpponents: no opponent was named. The API needs at least one.
	ErrNoOpponents = errors.New("no opponent was named, but the API needs at least one")
	// ErrTooManyOpponents: more than [MaxOpponents] were named.
	ErrTooManyOpponents = errors.New("the API accepts at most 5 opponents")
	// ErrInvalidOpponent: a name is blank or holds a comma, the character that
	// separates opponents in the request.
	ErrInvalidOpponent = errors.New("it is blank or holds a comma")
)

// Opponents holds the enemy gods to find picks against: one to [MaxOpponents].
// Make one with [NewOpponents]. The zero Opponents holds none, and a request
// made with it fails without being sent.
type Opponents struct{ gods []string }

// NewOpponents makes [Opponents] from one to five gods, each a god ID
// ("god_87"), a slug or a name, kept in the order given. Prefer IDs, which
// never change.
func NewOpponents(gods ...string) (Opponents, error) {
	refuse := func(value string, err error) (Opponents, error) {
		return Opponents{}, &ArgumentError{Name: "opponent", Value: value, Reason: err.Error(), Err: err}
	}
	if len(gods) == 0 {
		return refuse("", ErrNoOpponents)
	}
	if len(gods) > MaxOpponents {
		return refuse(strconv.Itoa(len(gods))+" gods", ErrTooManyOpponents)
	}
	for _, god := range gods {
		if strings.TrimSpace(god) == "" || strings.Contains(god, ",") {
			return refuse(god, ErrInvalidOpponent)
		}
	}
	return Opponents{gods: slices.Clone(gods)}, nil
}

// Gods returns the opponents, in the order they were given.
func (o Opponents) Gods() []string { return slices.Clone(o.gods) }

// CounterPickOrder is the order [Client.CounterPicks] ranks picks in.
type CounterPickOrder string

// The orders counter-picks can be asked for in.
const (
	// CounterPickOrderBest puts the highest lower bound of the matchup win rate
	// first: the picks that most reliably win against the opponents. The API's
	// default.
	CounterPickOrderBest CounterPickOrder = "best"
	// CounterPickOrderDelta puts the largest gain over the pick's own win rate
	// first.
	CounterPickOrderDelta CounterPickOrder = "delta"
)

var counterPickOrders = []CounterPickOrder{CounterPickOrderBest, CounterPickOrderDelta}

// CounterPickOptions holds the optional filters for [Client.CounterPicks].
type CounterPickOptions struct {
	// Window is the time window. The API default for this endpoint is the last
	// 30 days, not the current patch, because one patch gives few games per
	// pair of gods.
	Window StatsWindow
	// Order is the order of the picks. The API default is best first.
	Order CounterPickOrder
	// MinGames keeps a pick only if it has at least this many games against
	// each named opponent, from 0 to 100,000. The API default is 30. With 0, a
	// pick can appear with games against only some of the opponents.
	MinGames *int
	// Limit returns at most this many picks, from 1 to 500. The API default is
	// every pick.
	Limit *int
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// CounterPicks finds the best picks for a role against one to five named
// opponents: the question a counter-pick or draft tool asks.
//
// role is the role of the god to pick. An opponent counts whatever role it is
// played in. Read a pick's win rate and sample size from [CounterPick].Against.
func (c *Client) CounterPicks(rank Rank, role Role, opponents Opponents, options *CounterPickOptions) *Request[Response[CounterPickList]] {
	o := orDefault(options)
	var q query
	q.rank(rank)
	if role == "" {
		q.fail("role", "", "it is required")
	}
	if len(opponents.gods) == 0 && q.err == nil {
		_, q.err = NewOpponents()
	}
	q.add("role", string(role))
	q.add("opponent", strings.Join(opponents.gods, ","))
	q.text("window", string(o.Window))
	choice(&q, "order", o.Order, counterPickOrders)
	q.number("minGames", o.MinGames)
	q.number("limit", o.Limit)
	q.text("release", o.Release)
	type meta struct {
		statsMeta
		Opponents []CounterPickOpponent `json:"opponents" api:"optional"`
	}
	return newRequest(c, "/v1/stats/matchups", q, func(picks []CounterPick, m meta) CounterPickList {
		return CounterPickList{
			Picks: picks, Opponents: m.Opponents,
			ComputedAt: m.ComputedAt, Sample: m.Sample, Count: m.Count, Names: m.Names,
		}
	})
}

// CounterPickList holds the picks for one role against the named opponents.
type CounterPickList struct {
	// Picks lists the picks, in the requested order: best first by default.
	Picks []CounterPick `json:"picks"`
	// Opponents has each named opponent once, as the API resolved it, with the
	// roles it is played in most.
	Opponents []CounterPickOpponent `json:"opponents" api:"optional"`
	// ComputedAt is when these stats were computed, as an RFC 3339 timestamp.
	ComputedAt *string `json:"computedAt"`
	// Sample is the whole cohort the picks are drawn from: every game in the
	// picked role, whoever the opponents were.
	Sample *StatsSample `json:"sample"`
	// Count says how many picks passed the filters and how many were returned.
	Count *RowCount `json:"count"`
	// Names holds the display names of the god IDs in this response, keyed by
	// ID.
	Names map[string]string `json:"names" api:"optional"`
}

// CounterPick is one god to pick against the named opponents. Its own record
// counts its games in the role, against any opponent: the baseline its
// matchups are compared with.
type CounterPick struct {
	// God is the god ID of the pick, such as "god_76".
	God string `json:"god"`
	WinRecord
	// Against holds the figures the pick is ranked by: its record in the
	// matchup with the fewest games among the named opponents.
	Against CounterPickRecord `json:"against"`
	// Matchups is the pick's record against each named opponent it has games
	// against. The API fills in no OpponentRole here.
	Matchups []MatchupStats `json:"matchups" api:"optional"`
}

// CounterPickRecord is a pick's record against the named opponents: the
// matchup with the fewest games among them, so with one opponent simply that
// matchup.
type CounterPickRecord struct {
	WinRecord
	// Delta is the matchup's win rate minus the pick's own win rate, from -1 to
	// 1: positive when the pick does better against these opponents than it
	// usually does.
	Delta *float64 `json:"delta"`
}

// CounterPickOpponent is one of the named opponents, as the API resolved it.
type CounterPickOpponent struct {
	// God is the god ID of the opponent, such as "god_18", whatever ID, slug or
	// name the request used.
	God string `json:"god"`
	// Roles holds the opponent's results in the roles it is played in most,
	// most played first: at most two.
	Roles []GodRoleStats `json:"roles" api:"optional"`
}
