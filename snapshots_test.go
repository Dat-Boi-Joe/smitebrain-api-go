package smitebrain_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

// snapshot says how a recording is read and where its fields end up.
type snapshot struct {
	file string
	read func(*testing.T, *smitebrain.Client) any
	// data is the field of the result that holds the body's data, or "" if the
	// data's own fields are the result's.
	data string
	// omits lists the parts of meta that the package leaves out, as the Rust
	// crate does.
	omits []string
}

func read[T any](build func(*smitebrain.Client) *smitebrain.Request[smitebrain.Response[T]]) func(*testing.T, *smitebrain.Client) any {
	return func(t *testing.T, c *smitebrain.Client) any {
		response, err := build(c).Do(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return response.Data
	}
}

func snapshots(t *testing.T) []snapshot {
	type client = *smitebrain.Client
	const master, obsidian = smitebrain.RankMaster, smitebrain.RankObsidian
	godStats := func(rank smitebrain.Rank) func(*testing.T, client) any {
		return read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodStatsList]] {
			return c.GodStats(rank, nil)
		})
	}
	search := read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.SearchResults]] {
		return c.Search("x", nil)
	})
	ranks := read(func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.LadderRank]] { return c.Ranks(nil) })
	itemStats := read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.ItemStatsList]] {
		return c.ItemStats(master, nil)
	})
	itemDetail := read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.ItemStatsDetail]] {
		return c.ItemStatsDetail("x", master, nil)
	})
	picks := read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.CounterPickList]] {
		return c.CounterPicks(master, smitebrain.RoleMid, opponents(t, "x"), nil)
	})
	catalogue := []string{"cataloguePatch"}
	scope := []string{"scope"}
	notes := []string{"scope", "notes"}
	return []snapshot{
		{"manifest.json", read(client.Manifest), "", nil},
		{"gods.json", read(func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.God]] { return c.Gods(nil) }), "", catalogue},
		{"god.god_18.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.God]] { return c.God("x", nil) }), "", []string{"cataloguePatch", "names"}},
		{"items.json", read(func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.Item]] { return c.Items(nil) }), "", catalogue},
		{"item.item_2.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.ItemDetail]] {
			return c.Item("x", nil)
		}), "item", catalogue},
		{"patches.json", read(func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.Patch]] { return c.Patches(nil) }), "", catalogue},
		{"ranks.json", ranks, "", catalogue},
		{"ranks.sr-4500.json", ranks, "", catalogue},
		{"names.json", read(func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.NameEntry]] { return c.Names(nil) }), "", catalogue},
		{"search.q-ach.json", search, "matches", catalogue},
		{"search.q-blood.json", search, "matches", catalogue},
		{"search.q-zzqxjvkwpy.json", search, "matches", catalogue},
		{"stats-gods.rank-master.json", godStats(master), "gods", scope},
		{"stats-gods.rank-obsidian.json", godStats(obsidian), "gods", scope},
		{"stats-gods.rank-master.role-jungle.window-7d.json", godStats(master), "gods", scope},
		{"stats-god.god_18.rank-master.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodStatsDetail]] {
			return c.GodStatsDetail("x", master, nil)
		}), "god", notes},
		{"stats-god-details.rank-master.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodDetailsList]] {
			return c.BulkGodDetails(master, nil)
		}), "gods", scope},
		{"stats-god-ranks.god_18.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodRankStats]] {
			return c.GodRankStats("x", nil)
		}), "", notes},
		{"stats-god-matchups.god_18.rank-master.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodMatchups]] {
			return c.GodMatchups("x", master, nil)
		}), "", notes},
		{"stats-items.rank-master.json", itemStats, "items", scope},
		{"stats-items.rank-obsidian.components.json", itemStats, "items", scope},
		{"stats-item.item_2.rank-master.json", itemDetail, "item", notes},
		{"stats-item.aspect_54.rank-master.json", itemDetail, "item", notes},
		{"stats-aspects.rank-master.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.AspectStatsList]] {
			return c.AspectStats(master, nil)
		}), "aspects", []string{"notes", "scope.rank", "scope.role", "scope.window"}},
		{"stats-matchups.opponent-god_18.rank-master.role-mid.json", picks, "picks", notes},
		{"stats-matchups.opponent-god_18-god_76-god_82.rank-master.role-mid.json", picks, "picks", notes},
		{"stats-ranks.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.RankTrends]] {
			return c.RankTrends(nil)
		}), "gods", nil},
		{"stats-patches.rank-master.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.PatchTrends]] {
			return c.PatchTrends(master, nil)
		}), "gods", nil},
		{"recent-builds.rank-master.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.RecentBuildsList]] {
			return c.BulkRecentBuilds(master, nil)
		}), "gods", nil},
		{"recent-builds.god_18.rank-master.json", read(func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodRecentBuilds]] {
			return c.GodRecentBuilds("x", master, nil)
		}), "", nil},
	}
}

// TestSnapshots decodes every success recording and writes the typed result
// back as JSON, then compares the two value by value. A field the types lack,
// or one that decodes to a different value, fails the test unless the snapshot
// lists it as omitted.
//
// It reads the fixtures, or the full recordings in the directory that
// SMITEBRAIN_SNAPSHOTS names.
func TestSnapshots(t *testing.T) {
	full := os.Getenv("SMITEBRAIN_SNAPSHOTS")
	covered := map[string]bool{}
	for _, snapshot := range snapshots(t) {
		covered[snapshot.file] = true
		t.Run(snapshot.file, func(t *testing.T) {
			path := filepath.Join(full, snapshot.file)
			if full == "" {
				path = filepath.Join("testdata", snapshot.file)
				if _, err := os.Stat(path); err != nil {
					path = strings.TrimSuffix(path, ".json") + ".trimmed.json"
				}
			}
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			api := newMockAPI(t, answer(200, string(body)))
			result := snapshot.read(t, api.client())

			var recorded struct{ Data, Meta any }
			parse(t, body, &recorded)
			typed, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got any
			parse(t, typed, &got)

			data := got
			if snapshot.data != "" {
				data = got.(map[string]any)[snapshot.data]
			}
			c := &comparison{omits: snapshot.omits}
			meta := recorded.Meta.(map[string]any)
			delete(meta, "release") // Response.Release, checked by TestEndpoints
			if fields, ok := got.(map[string]any); ok {
				// Results that merge data and meta: compare both with the whole.
				if snapshot.file == "stats-ranks.json" {
					fields["sample"] = fields["samples"]
				}
				if snapshot.file == "stats-aspects.rank-master.json" {
					fields["scope"] = map[string]any{"minGames": fields["minGames"]}
				}
				if snapshot.data == "" {
					own, recordedData := map[string]any{}, recorded.Data.(map[string]any)
					for key, value := range fields {
						if _, isMeta := meta[key]; !isMeta || recordedData[key] != nil {
							own[key] = value
						}
					}
					data = own
				}
				for key, value := range meta {
					c.compare(key, value, fields[key])
				}
			} else {
				c.compare("", meta, nil)
			}
			c.compare("data", recorded.Data, data)
			for _, problem := range c.problems[:min(len(c.problems), 20)] {
				t.Error(problem)
			}
			if c.leaves == 0 {
				t.Error("nothing was compared")
			}
			t.Logf("compared %d values", c.leaves)
		})
	}

	if full != "" {
		files, err := filepath.Glob(filepath.Join(full, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			name := filepath.Base(file)
			if !covered[name] && name != "openapi.json" && !strings.HasPrefix(name, "error.") {
				t.Errorf("no test reads %s", name)
			}
		}
	}
}

func parse(t *testing.T, body []byte, into any) {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	if err := decoder.Decode(into); err != nil {
		t.Fatal(err)
	}
}

type comparison struct {
	omits    []string
	leaves   int
	problems []string
}

func (c *comparison) fail(path string, recorded, typed any) {
	c.problems = append(c.problems, fmt.Sprintf("%s: recorded %.80s, typed %.80s", path, show(recorded), show(typed)))
}

func (c *comparison) compare(path string, recorded, typed any) {
	if slices.Contains(c.omits, path) {
		return
	}
	switch recorded := recorded.(type) {
	case map[string]any:
		fields, ok := typed.(map[string]any)
		if !ok && len(recorded) > 0 && path != "" {
			c.fail(path, recorded, typed)
			return
		}
		for key, value := range recorded {
			inner := strings.TrimPrefix(path+"."+key, ".")
			if slices.Contains(c.omits, inner) {
				continue
			}
			if _, known := fields[key]; !known {
				c.fail(inner, value, "no such field")
				continue
			}
			c.compare(inner, value, fields[key])
		}
		for key, value := range fields {
			// What the recording leaves out must not turn into a value.
			if _, sent := recorded[key]; !sent && !isEmpty(value) {
				c.fail(path+"."+key, nil, value)
			}
		}
	case []any:
		list, ok := typed.([]any)
		if !ok || len(list) != len(recorded) {
			c.fail(path, recorded, typed)
			return
		}
		for i, value := range recorded {
			c.compare(fmt.Sprintf("%s[%d]", path, i), value, list[i])
		}
		c.leaves++
	case json.Number:
		c.leaves++
		number, ok := typed.(json.Number)
		if !ok {
			c.fail(path, recorded, typed)
			return
		}
		a, errA := recorded.Float64()
		b, errB := number.Float64()
		if a != b || errA != nil || errB != nil {
			c.fail(path, recorded, typed)
		}
	default:
		c.leaves++
		if recorded != typed {
			c.fail(path, recorded, typed)
		}
	}
}

func isEmpty(value any) bool {
	switch value := value.(type) {
	case nil:
		return true
	case bool:
		return !value
	case json.Number:
		return value == "0"
	case []any:
		return len(value) == 0
	case map[string]any:
		for _, inner := range value {
			if !isEmpty(inner) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
