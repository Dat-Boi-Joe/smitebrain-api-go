package smitebrain

import (
	"slices"
	"strings"
)

var recordTypes = []RecordType{
	RecordTypeGod, RecordTypeItem, RecordTypeStarter, RecordTypeRelic,
	RecordTypeCurio, RecordTypeConsumable, RecordTypeGodItem, RecordTypeAspect,
}

// SearchOptions holds the optional filters for [Client.Search].
type SearchOptions struct {
	// Types returns only records of these kinds. Empty means every kind.
	Types []RecordType
	// Limit returns at most this many matches, from 1 to 500. The API default
	// is 20.
	Limit *int
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// Search searches the catalogue for gods, items and aspects by name, slug, ID
// or effect text, to turn what a person typed into IDs.
//
// text is what to look for, from 1 to 128 characters. Names, slugs and IDs
// match first, then tooltip, keyword and stat text ("anti heal"). When
// nothing matches as typed, the API tries the spelling and then initials.
//
// A search that matches nothing is not an error: the result has no matches,
// and its Notes say so.
func (c *Client) Search(text string, options *SearchOptions) *Request[Response[SearchResults]] {
	o := orDefault(options)
	var q query
	q.add("q", text)
	if len(o.Types) > 0 {
		types := make([]string, len(o.Types))
		for i, kind := range o.Types {
			if !slices.Contains(recordTypes, kind) {
				q.fail("type", string(kind), "the API does not accept it")
			}
			types[i] = string(kind)
		}
		q.add("type", strings.Join(types, ","))
	}
	q.number("limit", o.Limit)
	q.text("release", o.Release)
	type meta struct {
		releaseMeta
		Count *RowCount         `json:"count"`
		Names map[string]string `json:"names" api:"optional"`
		Notes []SearchNote      `json:"notes" api:"optional"`
	}
	return newRequest(c, "/v1/search", q, func(matches []SearchMatch, m meta) SearchResults {
		return SearchResults{Matches: matches, Count: m.Count, Names: m.Names, Notes: m.Notes}
	})
}

// SearchResults is what a catalogue search found.
type SearchResults struct {
	// Matches lists the matches, best first: names before effect text.
	Matches []SearchMatch `json:"matches"`
	// Count says how many records matched and how many were returned.
	Count *RowCount `json:"count"`
	// Names holds the display names of the IDs in this response, keyed by ID.
	Names map[string]string `json:"names" api:"optional"`
	// Notes holds guidance from the API, sent when the search found nothing.
	Notes []SearchNote `json:"notes" api:"optional"`
}

// SearchMatch is one catalogue record a search found, and what matched.
type SearchMatch struct {
	// ID is the record's ID, such as "god_18", "item_2" or "aspect_1".
	ID string `json:"id"`
	// Slug is the record's current URL slug, such as "achilles".
	Slug string `json:"slug"`
	// Name is the record's display name.
	Name string `json:"name"`
	// Type says what kind of record it is.
	Type RecordType `json:"type"`
	// MatchedOn says how the search found this record.
	MatchedOn MatchedOn `json:"matchedOn"`
	// God is the ID of the god an aspect belongs to, when known.
	God *string `json:"god"`
	// Tier is the shop tier of an item. It is nil for gods and aspects, and
	// for an item the shop assigns no tier.
	Tier *int `json:"tier"`
	// UpgradeOf is the base item's ID when this item is an upgrade of another.
	UpgradeOf *string `json:"upgradeOf"`
	// Excerpt is the tooltip, keyword or stat text that matched, for a record
	// found by its effect.
	Excerpt *string `json:"excerpt"`
}

// MatchedOn is how a search found a [SearchMatch]. A way this version does not
// know is kept as the API sent it.
type MatchedOn string

// The ways a search finds a record.
const (
	// MatchedOnName: the query matched the record's name, slug or ID.
	MatchedOnName MatchedOn = "name"
	// MatchedOnEffect: the query matched tooltip, keyword or stat text.
	MatchedOnEffect MatchedOn = "effect"
	// MatchedOnSpelling: nothing matched as typed; the query is close to the
	// name's spelling.
	MatchedOnSpelling MatchedOn = "spelling"
	// MatchedOnInitials: nothing matched as typed; the query is the name's
	// initials.
	MatchedOnInitials MatchedOn = "initials"
)

// SearchNote is guidance the API attaches to a search.
type SearchNote struct {
	// Code says what the note is about.
	Code SearchNoteCode `json:"code"`
	// Message is the explanation or next step, as text for people.
	Message string `json:"message"`
}

// SearchNoteCode is what a [SearchNote] is about. A code this version does not
// know is kept as the API sent it.
type SearchNoteCode string

// SearchNoteCodeNoRows says that nothing matched the query.
const SearchNoteCodeNoRows SearchNoteCode = "no_rows"

// NamesOptions holds the optional settings for [Client.Names].
type NamesOptions struct {
	// Release pins the request to a release ID read from the manifest.
	Release string
}

// Names fetches the name index: the ID, kind, slug and display name of every
// god, item and aspect, without profiles or stats. Keep the result to resolve
// names to IDs offline, instead of calling [Client.Search] for each one.
func (c *Client) Names(options *NamesOptions) *Request[Response[[]NameEntry]] {
	o := orDefault(options)
	var q query
	q.text("release", o.Release)
	return newDataRequest[[]NameEntry](c, "/v1/names", q)
}

// NameEntry is one row of the name index.
type NameEntry struct {
	// ID is the record's ID, such as "god_18", "item_2" or "aspect_1".
	ID string `json:"id"`
	// Slug is the record's current URL slug, such as "achilles".
	Slug string `json:"slug"`
	// Name is the record's display name.
	Name string `json:"name"`
	// Type says what kind of record it is.
	Type RecordType `json:"type"`
	// God is the ID of the god an aspect belongs to, when known.
	God *string `json:"god"`
}
