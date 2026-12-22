package smitebrain_test

import (
	"net/http"
	"testing"
	"time"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

type endpointTest struct {
	name string
	run  func(*testing.T)
}

// endpoint makes the test of one endpoint against one recording: what the
// request looks like, what the result holds, and that a conditional request
// for the same thing can come back not modified.
func endpoint[T any](name, file, path, query string, build func(*smitebrain.Client) *smitebrain.Request[smitebrain.Response[T]], check func(*testing.T, T)) endpointTest {
	return endpointTest{name, func(t *testing.T) {
		recorded := recordedHeaders(t, file)
		etag := recorded["etag"]
		if etag == "" {
			etag = `"no-etag-was-recorded"`
		}
		cacheControl := recorded["cache-control"]
		if cacheControl == "" {
			cacheControl = "public, max-age=300"
		}
		headers := []string{"ETag", etag, "Cache-Control", cacheControl, "RateLimit-Policy", recorded["ratelimit-policy"]}
		full := answer(200, fixture(t, file), headers...)
		api := newMockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("If-None-Match") == etag {
				answer(304, "", headers...)(w, r)
				return
			}
			full(w, r)
		})
		request := build(api.client())
		metadata := func(t *testing.T, got smitebrain.Metadata) {
			t.Helper()
			lifetime := 300 * time.Second
			if cacheControl == "public, max-age=86400, immutable" {
				lifetime = 24 * time.Hour
			}
			equal(t, "metadata", got, smitebrain.Metadata{
				ETag: etag, CacheLifetime: &lifetime, RateLimitPolicy: recorded["ratelimit-policy"],
			})
		}

		result, err := request.Do(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		sent := api.only(t)
		equal(t, "method", sent.Method, "GET")
		equal(t, "path", sent.Path, path)
		equal(t, "query", sent.Query, query)
		if values, ok := sent.Header["If-None-Match"]; ok {
			t.Errorf("an unconditional request sent If-None-Match %q", values)
		}
		if name != "home" {
			equal(t, "release", result.Release, release)
		}
		metadata(t, result.Metadata)
		check(t, result.Data)

		conditional, err := request.IfNoneMatch(etag).Do(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		again := api.received()[1]
		equal(t, "conditional path", again.Path, path)
		equal(t, "conditional query", again.Query, query)
		equal(t, "If-None-Match", again.Header.Values("If-None-Match"), []string{etag})
		if conditional.Fresh != nil || conditional.NotModified == nil {
			t.Fatalf("a matching ETag gave %s, want not modified", show(conditional))
		}
		metadata(t, conditional.NotModified.Metadata)

		stale, err := request.IfNoneMatch(`"stale"`).Do(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if stale.NotModified != nil || stale.Fresh == nil {
			t.Fatal("a stale ETag did not give fresh data")
		}
		metadata(t, stale.Fresh.Metadata)
		equal(t, "fresh data", stale.Fresh.Data, result.Data)
	}}
}

func rates(games, wins int, rate, lower, upper float64) smitebrain.WinRecord {
	return smitebrain.WinRecord{Games: games, Wins: wins, WinRate: &rate, WinRateLowerBound: &lower, WinRateUpperBound: &upper}
}

var masterSample = &smitebrain.StatsSample{Matches: 2318, Games: 13744, Wins: 7147, WinRate: new(0.52), PlayersPerMatch: 5.954}

func opponents(t testing.TB, gods ...string) smitebrain.Opponents {
	t.Helper()
	o, err := smitebrain.NewOpponents(gods...)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestEndpoints(t *testing.T) {
	type client = *smitebrain.Client
	const master = smitebrain.RankMaster
	computedAt := new("2026-12-18T01:14:44Z")

	for _, test := range []endpointTest{
		endpoint("home", "home.json", "/", "",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.APIHome]] { return c.Home(nil) },
			func(t *testing.T, home smitebrain.APIHome) {
				equal(t, "name", home.Name, "smitebrain API")
				equal(t, "stability", home.Stability, "beta")
				equal(t, "OpenAPI link", home.Links.OpenAPI, "https://api.smitebrain.com/v1/openapi.json")
				equal(t, "skill link", home.Links.Skill, "https://api.smitebrain.com/docs/skills/smitebrain/SKILL.md")
			}),
		endpoint("manifest", "manifest.json", "/v1", "",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.Manifest]] { return c.Manifest() },
			func(t *testing.T, m smitebrain.Manifest) {
				equal(t, "release", m.Release, release)
				equal(t, "current patch", m.CurrentPatch, "ob50")
				equal(t, "ranks", m.Scopes.Ranks[1], smitebrain.RankScope{ID: master, MinSR: 4400, Label: "Master and above"})
				equal(t, "roles", m.Scopes.Roles, []smitebrain.Role{"solo", "jungle", "mid", "carry", "support"})
				equal(t, "sample", m.Scopes.Samples[smitebrain.WindowDays30][master], smitebrain.SampleSize{Matches: 29336, Games: 150131})
				equal(t, "patch window", *m.Scopes.Windows[0].Name, "Open Beta 50")
				equal(t, "7d window", m.Scopes.Windows[4].ID, smitebrain.WindowDays7)
				equal(t, "7d window's patch", m.Scopes.Windows[4].Patch, nil)
				equal(t, "bulk builds", m.Bulk.RecentBuilds[master], "https://api.smitebrain.com/v1/recent-builds?release="+release+"&rank=master")
				equal(t, "bulk details", len(m.Bulk.GodDetails[master]), 6)
				equal(t, "attribution", m.License.Attribution, "Stats by smitebrain")
			}),
		endpoint("gods", "gods.trimmed.json", "/v1/gods", "",
			func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.God]] { return c.Gods(nil) },
			func(t *testing.T, gods []smitebrain.God) {
				equal(t, "gods", len(gods), 14)
				equal(t, "first god", gods[0].Name, "Achilles")
				alternate := 0
				for _, god := range gods {
					for _, ability := range god.AlternateAbilities {
						alternate++
						if ability.Stance == nil {
							t.Errorf("alternate ability %q has no stance", ability.Name)
						}
					}
				}
				if alternate == 0 {
					t.Error("no god has an alternate ability")
				}
			}),
		endpoint("god", "god.god_18.json", "/v1/gods/god_18", "",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.God]] { return c.God("god_18", nil) },
			func(t *testing.T, god smitebrain.God) {
				equal(t, "name", god.Name, "Achilles")
				equal(t, "game ID", god.GameID, new(int64(239)))
				equal(t, "status", god.Status, smitebrain.CatalogueStatusActive)
				equal(t, "range", god.Range, new(smitebrain.AttackRangeMelee))
				equal(t, "resource", god.Resource, new(smitebrain.ResourceMana))
				equal(t, "offense", god.Ratings.Offense, smitebrain.Rating{Start: new(2.0), Potential: new(3.0)})
				equal(t, "health curve", god.BaseStats[0].Stat, smitebrain.KitStatHealth)
				equal(t, "first point", god.BaseStats[0].Points[0].Level, 1)
				equal(t, "level 1 XP", god.XPToReach[0], smitebrain.XPThreshold{Level: 1, XP: 0})
				equal(t, "passive", god.Abilities[0].Kind, smitebrain.AbilityKindPassive)
				equal(t, "passive cooldown", god.Abilities[0].Cooldown, nil)
				equal(t, "aspect", god.Aspects[0].ID, "aspect_27")
				equal(t, "common skin's rarity", god.Skins[0].Rarity, new(0))
				equal(t, "untagged skin's source", god.Skins[0].Source, nil)
			}),
		endpoint("items", "items.trimmed.json", "/v1/items", "",
			func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.Item]] { return c.Items(nil) },
			func(t *testing.T, items []smitebrain.Item) {
				equal(t, "items", len(items), 20)
				kinds := map[smitebrain.ItemType]bool{}
				removed := 0
				for _, item := range items {
					kinds[item.Type] = true
					if item.Status == smitebrain.CatalogueStatusRemoved {
						removed++
						if item.LastSeenPatch == nil {
							t.Errorf("removed item %s has no last patch", item.ID)
						}
					}
				}
				equal(t, "kinds", kinds, map[smitebrain.ItemType]bool{
					smitebrain.ItemTypeItem: true, smitebrain.ItemTypeStarter: true, smitebrain.ItemTypeRelic: true,
					smitebrain.ItemTypeCurio: true, smitebrain.ItemTypeConsumable: true,
					smitebrain.ItemTypeGodItem: true, smitebrain.ItemTypeAspect: true,
				})
				if removed == 0 {
					t.Error("no removed item")
				}
			}),
		endpoint("item", "item.item_2.json", "/v1/items/item_2", "",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.ItemDetail]] {
				return c.Item("item_2", nil)
			},
			func(t *testing.T, detail smitebrain.ItemDetail) {
				item := detail.Item
				equal(t, "name", item.Name, "Adamantine Sickle")
				equal(t, "cost", item.Cost, new(1200))
				equal(t, "level gate", item.LevelRequired, nil)
				equal(t, "lifesteal", item.Stats[1], smitebrain.ItemStat{Stat: "lifesteal", Label: "Lifesteal", Value: 4, Unit: smitebrain.StatUnitPercent})
				equal(t, "recipe", item.BuildsFrom, []string{"item_3", "item_57"})
				equal(t, "ingredient", detail.Names["item_57"], "Scythe")
				equal(t, "requested", detail.Requested, nil)
			}),
		endpoint("patches", "patches.json", "/v1/patches", "",
			func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.Patch]] { return c.Patches(nil) },
			func(t *testing.T, patches []smitebrain.Patch) {
				equal(t, "patches", len(patches), 51)
				equal(t, "live patch", patches[0], smitebrain.Patch{ID: "ob50", Name: "Open Beta 50", StartsAt: "2026-12-15T11:30:00Z", StatsWindow: true, RecentBuilds: true})
				equal(t, "previous patch's end", patches[1].EndsAt, new("2026-12-15T11:30:00Z"))
			}),
		endpoint("ranks", "ranks.json", "/v1/ranks", "",
			func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.LadderRank]] { return c.Ranks(nil) },
			func(t *testing.T, ladder []smitebrain.LadderRank) {
				equal(t, "ranks", len(ladder), 27)
				equal(t, "lowest", ladder[0], smitebrain.LadderRank{ID: "clay", Name: "Clay", Tier: "amber", Order: 1, MaxSR: new(199)})
				equal(t, "highest rank's upper bound", ladder[26].MaxSR, nil)
				equal(t, "highest rank's stats", ladder[26].StatsRank, new(smitebrain.RankDemigod))
			}),
		endpoint("ranks by SR", "ranks.sr-4500.json", "/v1/ranks", "sr=4500",
			func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.LadderRank]] {
				return c.Ranks(&smitebrain.RanksOptions{SR: new(4500)})
			},
			func(t *testing.T, ladder []smitebrain.LadderRank) {
				equal(t, "ranks", ladder, []smitebrain.LadderRank{{
					ID: "master-3", Name: "Master 3", Tier: "master", Division: new(3), Order: 23,
					MinSR: 4400, MaxSR: new(4599), StatsRank: new(master),
				}})
			}),
		endpoint("names", "names.json", "/v1/names", "",
			func(c client) *smitebrain.Request[smitebrain.Response[[]smitebrain.NameEntry]] { return c.Names(nil) },
			func(t *testing.T, names []smitebrain.NameEntry) {
				equal(t, "names", len(names), 449)
				equal(t, "first", names[0], smitebrain.NameEntry{ID: "god_1", Slug: "ymir", Name: "Ymir", Type: smitebrain.RecordTypeGod})
			}),
		endpoint("search by name", "search.q-ach.json", "/v1/search", "q=ach",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.SearchResults]] {
				return c.Search("ach", nil)
			},
			func(t *testing.T, results smitebrain.SearchResults) {
				equal(t, "results", results, smitebrain.SearchResults{
					Matches: []smitebrain.SearchMatch{{ID: "god_18", Slug: "achilles", Name: "Achilles", Type: smitebrain.RecordTypeGod, MatchedOn: smitebrain.MatchedOnName}},
					Count:   &smitebrain.RowCount{Matched: 1, Returned: 1},
					Names:   map[string]string{"god_18": "Achilles"},
				})
			}),
		endpoint("search by effect", "search.q-blood.json", "/v1/search", "q=blood",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.SearchResults]] {
				return c.Search("blood", nil)
			},
			func(t *testing.T, results smitebrain.SearchResults) {
				equal(t, "upgrade", results.Matches[1].UpgradeOf, new("item_193"))
				aspect := results.Matches[3]
				equal(t, "aspect", aspect.Type, smitebrain.RecordTypeAspect)
				equal(t, "matched on", aspect.MatchedOn, smitebrain.MatchedOnEffect)
				equal(t, "god", aspect.God, new("god_93"))
				if aspect.Excerpt == nil {
					t.Error("a match by effect has no excerpt")
				}
			}),
		endpoint("search without a match", "search.q-zzqxjvkwpy.json", "/v1/search", "q=zzqxjvkwpy",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.SearchResults]] {
				return c.Search("zzqxjvkwpy", nil)
			},
			func(t *testing.T, results smitebrain.SearchResults) {
				equal(t, "matches", results.Matches, []smitebrain.SearchMatch{})
				equal(t, "note", results.Notes[0].Code, smitebrain.SearchNoteCodeNoRows)
			}),
		endpoint("god stats", "stats-gods.rank-master.json", "/v1/stats/gods", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodStatsList]] {
				return c.GodStats(master, nil)
			},
			func(t *testing.T, stats smitebrain.GodStatsList) {
				equal(t, "gods", len(stats.Gods), 98)
				first := stats.Gods[0]
				equal(t, "first god", first.God, "god_45")
				equal(t, "record", first.WinRecord, rates(463, 237, 0.5119, 0.4664, 0.5571))
				equal(t, "pick rate", first.PickRate, new(0.2006))
				equal(t, "role", first.Roles[0].Role, smitebrain.RoleCarry)
				equal(t, "role share", first.Roles[0].Share, new(0.7063))
				equal(t, "damage taken", first.Averages.DamageTaken, new(29158.4))
				equal(t, "sample", stats.Sample, masterSample)
				equal(t, "count", stats.Count, &smitebrain.RowCount{Matched: 98, Returned: 98})
				equal(t, "computed at", stats.ComputedAt, computedAt)
				equal(t, "names", len(stats.Names), 98)
			}),
		endpoint("pinned god stats", "stats-gods.rank-master.role-jungle.window-7d.json", "/v1/stats/gods",
			"rank=master&role=jungle&window=7d&release="+release,
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodStatsList]] {
				return c.GodStats(master, &smitebrain.GodStatsOptions{Role: smitebrain.RoleJungle, Window: smitebrain.WindowDays7, Release: release})
			},
			func(t *testing.T, stats smitebrain.GodStatsList) {
				equal(t, "gods", len(stats.Gods), 87)
				equal(t, "games", stats.Sample.Games, 7781)
			}),
		endpoint("god detail", "stats-god.god_18.rank-master.json", "/v1/stats/gods/god_18", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodStatsDetail]] {
				return c.GodStatsDetail("god_18", master, nil)
			},
			func(t *testing.T, stats smitebrain.GodStatsDetail) {
				god := stats.God
				equal(t, "record", god.WinRecord, rates(89, 46, 0.5169, 0.4145, 0.6178))
				equal(t, "no-aspect row", god.Aspects[0].Aspect, nil)
				equal(t, "no-aspect use rate", god.Aspects[0].UseRate, new(0.8202))
				equal(t, "aspect row", god.Aspects[1].Aspect, new("aspect_27"))
				equal(t, "starter", god.Starters[0].Item, "item_153")
				equal(t, "starter's upgrade", god.Starters[0].UpgradesTo, new("item_163"))
				equal(t, "upgraded games", god.Starters[0].UpgradedGames, 23)
				equal(t, "relic", god.Relics[0].WinRecord, rates(25, 10, 0.4, 0.234, 0.5926))
				equal(t, "core tier", god.Core[0].Tier, new(3))
				equal(t, "matchup", god.Matchups[0].Delta, new(-0.0958))
				equal(t, "core count", stats.Count.Core, smitebrain.RowCount{Matched: 64, Returned: 10})
				equal(t, "sample", stats.Sample, masterSample)
			}),
		endpoint("bulk god details", "stats-god-details.rank-master.trimmed.json", "/v1/stats/god-details", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodDetailsList]] {
				return c.BulkGodDetails(master, nil)
			},
			func(t *testing.T, stats smitebrain.GodDetailsList) {
				equal(t, "gods", len(stats.Gods), 6)
				equal(t, "first god", stats.Gods[0].God, "god_45")
				equal(t, "first starter", stats.Gods[0].Starters[0].UpgradedGames, 168)
				equal(t, "count", stats.Count, &smitebrain.RowCount{Matched: 98, Returned: 98})
			}),
		endpoint("god by rank", "stats-god-ranks.god_18.json", "/v1/stats/gods/god_18/ranks", "",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodRankStats]] {
				return c.GodRankStats("god_18", nil)
			},
			func(t *testing.T, stats smitebrain.GodRankStats) {
				equal(t, "god", stats.God, "god_18")
				equal(t, "lowest band", stats.Bands[0], smitebrain.RankBandStats{
					Band: smitebrain.RankBandObsidianOnly, MinSR: 3800, MaxSR: new(4399), WinRecord: rates(64, 32, 0.5, 0.381, 0.619),
				})
				equal(t, "top band's upper bound", stats.Bands[2].MaxSR, nil)
				equal(t, "band delta", stats.BandDelta, nil)
				equal(t, "floor", stats.Floors[1].Rank, smitebrain.RankFloor{ID: master, MinSR: 4400})
				sample, ok := stats.Sample.ForRank(master)
				equal(t, "master sample", sample, *masterSample)
				equal(t, "master known", ok, true)
				_, ok = stats.Sample.ForRank("bronze")
				equal(t, "bronze known", ok, false)
			}),
		endpoint("god matchups", "stats-god-matchups.god_18.rank-master.json", "/v1/stats/gods/god_18/matchups", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodMatchups]] {
				return c.GodMatchups("god_18", master, nil)
			},
			func(t *testing.T, stats smitebrain.GodMatchups) {
				equal(t, "god", stats.God, "god_18")
				equal(t, "baseline", stats.Baseline, smitebrain.MatchupBaseline{Games: 697, Wins: 331, WinRate: new(0.4749)})
				equal(t, "worst", stats.Matchups[0], smitebrain.MatchupStats{
					Opponent: "god_87", WinRecord: rates(85, 32, 0.3765, 0.2809, 0.4827), Delta: new(-0.0984), OpponentRole: new(smitebrain.RoleJungle),
				})
				equal(t, "name", stats.Names["god_87"], "Thor")
				equal(t, "count", stats.Count, &smitebrain.RowCount{Matched: 33, Returned: 5})
			}),
		endpoint("rank trends", "stats-ranks.json", "/v1/stats/ranks", "",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.RankTrends]] {
				return c.RankTrends(nil)
			},
			func(t *testing.T, trends smitebrain.RankTrends) {
				equal(t, "gods", len(trends.Gods), 98)
				equal(t, "band delta", trends.Gods[0].BandDelta, new(0.0335))
				equal(t, "floor pick rate", trends.Gods[0].Floors[0].PickRate, new(0.1321))
				equal(t, "role", trends.Scope.Role, nil)
				equal(t, "min games", trends.Scope.MinGames, 50)
				equal(t, "window", trends.Scope.Window, smitebrain.WindowScope{
					ID: smitebrain.WindowDays30, StartsAt: "2026-11-18T01:14:44Z", EndsAt: "2026-12-18T01:14:44Z", Patches: []string{"ob48", "ob49", "ob50"},
				})
				equal(t, "demigod games", trends.Samples.Demigod.Games, 64886)
			}),
		endpoint("patch trends", "stats-patches.rank-master.json", "/v1/stats/patches", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.PatchTrends]] {
				return c.PatchTrends(master, nil)
			},
			func(t *testing.T, trends smitebrain.PatchTrends) {
				equal(t, "first", trends.Gods[0], smitebrain.PatchTrend{
					God:          "god_35",
					Previous:     smitebrain.PatchTrendRecord{Patch: "ob49", WinRecord: rates(1068, 512, 0.4794, 0.4496, 0.5094), PickRate: new(0.0809)},
					Current:      smitebrain.PatchTrendRecord{Patch: "ob50", WinRecord: rates(197, 108, 0.5482, 0.4785, 0.6161), PickRate: new(0.0853)},
					WinRateDelta: new(0.0688), PickRateDelta: new(0.0044),
				})
				equal(t, "rank", trends.Scope.Rank.ID, master)
				equal(t, "previous window", trends.Scope.PreviousWindow.ID, smitebrain.WindowPreviousPatch)
				equal(t, "sample", trends.Sample, masterSample)
				equal(t, "previous sample", trends.PreviousSample.Games, 66891)
			}),
		endpoint("item stats", "stats-items.rank-master.json", "/v1/stats/items", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.ItemStatsList]] {
				return c.ItemStats(master, nil)
			},
			func(t *testing.T, stats smitebrain.ItemStatsList) {
				equal(t, "rows", len(stats.Items), 164)
				equal(t, "first", stats.Items[0], smitebrain.ItemSlotStats{
					Item: "item_221", WinRecord: rates(11280, 5826, 0.5165, 0.5073, 0.5257), UseRate: new(0.8207),
					Type: smitebrain.ItemTypeCurio, Slot: smitebrain.ItemSlotCurio,
				})
			}),
		endpoint("item stats detail", "stats-item.item_2.rank-master.json", "/v1/stats/items/item_2", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.ItemStatsDetail]] {
				return c.ItemStatsDetail("item_2", master, nil)
			},
			func(t *testing.T, stats smitebrain.ItemStatsDetail) {
				equal(t, "kind", stats.Item.Kind, smitebrain.ItemStatsKindItem)
				equal(t, "slot", stats.Item.Slots[0].Slot, smitebrain.ItemSlotCore)
				equal(t, "record", stats.Item.Slots[0].WinRecord, rates(30, 11, 0.3667, 0.2187, 0.5449))
				equal(t, "place", stats.Item.Slots[0].SlotRank, 170)
				equal(t, "of", stats.Item.Slots[0].SlotItems, 197)
				equal(t, "a win rate of zero", stats.Item.Gods[1].WinRate, new(0.0))
				equal(t, "aspects", len(stats.Item.Aspects), 0)
			}),
		endpoint("aspect as an item", "stats-item.aspect_54.rank-master.json", "/v1/stats/items/aspect_54", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.ItemStatsDetail]] {
				return c.ItemStatsDetail("aspect_54", master, nil)
			},
			func(t *testing.T, stats smitebrain.ItemStatsDetail) {
				equal(t, "kind", stats.Item.Kind, smitebrain.ItemStatsKindAspect)
				equal(t, "summary", stats.Item.Summary, nil)
				equal(t, "without", stats.Item.Aspects[0].WithoutAspect, rates(49, 27, 0.551, 0.4131, 0.6815))
			}),
		endpoint("aspect stats", "stats-aspects.rank-master.json", "/v1/stats/aspects", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.AspectStatsList]] {
				return c.AspectStats(master, nil)
			},
			func(t *testing.T, stats smitebrain.AspectStatsList) {
				equal(t, "aspects", len(stats.Aspects), 82)
				equal(t, "first", stats.Aspects[0], smitebrain.AspectStats{
					Aspect: "aspect_54", God: "god_25", WinRecord: rates(119, 72, 0.605, 0.5152, 0.6883), UseRate: new(0.7083),
					WithoutAspect: rates(49, 27, 0.551, 0.4131, 0.6815), Delta: new(0.054),
				})
				equal(t, "threshold", stats.MinGames, new(0))
			}),
		endpoint("counter-picks", "stats-matchups.opponent-god_18.rank-master.role-mid.json", "/v1/stats/matchups",
			"rank=master&role=mid&opponent=god_18",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.CounterPickList]] {
				return c.CounterPicks(master, smitebrain.RoleMid, opponents(t, "god_18"), nil)
			},
			func(t *testing.T, list smitebrain.CounterPickList) {
				best := list.Picks[0]
				equal(t, "best", best.God, "god_76")
				equal(t, "own record", best.WinRecord, rates(2266, 1171, 0.5168, 0.4962, 0.5373))
				equal(t, "against", best.Against, smitebrain.CounterPickRecord{WinRecord: rates(49, 34, 0.6939, 0.5547, 0.8048), Delta: new(0.1771)})
				equal(t, "matchup role", best.Matchups[0].OpponentRole, nil)
				equal(t, "opponent", list.Opponents[0].God, "god_18")
				equal(t, "opponent role", list.Opponents[0].Roles[0].Role, smitebrain.RoleSolo)
			}),
		endpoint("counter-picks against three", "stats-matchups.opponent-god_18-god_76-god_82.rank-master.role-mid.json", "/v1/stats/matchups",
			"rank=master&role=mid&opponent=god_18%2Cgod_76%2Cgod_82",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.CounterPickList]] {
				return c.CounterPicks(master, smitebrain.RoleMid, opponents(t, "god_18", "god_76", "god_82"), nil)
			},
			func(t *testing.T, list smitebrain.CounterPickList) {
				equal(t, "picks", len(list.Picks), 8)
				equal(t, "opponents", len(list.Opponents), 3)
				equal(t, "matchups", len(list.Picks[0].Matchups), 3)
			}),
		endpoint("bulk recent builds", "recent-builds.rank-master.trimmed.json", "/v1/recent-builds", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.RecentBuildsList]] {
				return c.BulkRecentBuilds(master, nil)
			},
			func(t *testing.T, list smitebrain.RecentBuildsList) {
				equal(t, "gods", len(list.Gods), 5)
				equal(t, "first god", list.Gods[0].God, "god_83")
				equal(t, "count", list.Count, &smitebrain.BuildCount{Matched: 14426, Returned: 14426, Kept: 50})
				derived := 0
				for _, god := range list.Gods {
					for _, build := range god.Builds {
						for _, held := range build.Equipment {
							if held.Derived {
								derived++
							}
						}
					}
				}
				if derived == 0 {
					t.Error("no derived equipment")
				}
			}),
		endpoint("god recent builds", "recent-builds.god_18.rank-master.json", "/v1/recent-builds/god_18", "rank=master",
			func(c client) *smitebrain.Request[smitebrain.Response[smitebrain.GodRecentBuilds]] {
				return c.GodRecentBuilds("god_18", master, nil)
			},
			func(t *testing.T, builds smitebrain.GodRecentBuilds) {
				equal(t, "god", builds.God, "god_18")
				equal(t, "builds", len(builds.Builds), 152)
				first := builds.Builds[0]
				equal(t, "played on", first.PlayedOn, "2026-12-17")
				equal(t, "result", first.Result, smitebrain.BuildResultLoss)
				equal(t, "aspect", first.Aspect, nil)
				equal(t, "aspect known", first.AspectKnown, true)
				equal(t, "starter", first.Equipment[0], smitebrain.BuildEquipment{
					Slot: smitebrain.BuildSlotStarter, Item: new("item_161"), Type: new(smitebrain.ItemTypeStarter),
				})
				equal(t, "opponents", len(first.Opponents), 5)
				equal(t, "scope", builds.Scope.Rank, smitebrain.RankFloor{ID: master, MinSR: 4400})
				equal(t, "role requested", builds.Scope.RoleRequested, nil)
			}),
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			test.run(t)
		})
	}
}

func TestAPICatalog(t *testing.T) {
	const etag = `"04c5e488f6203aa72eb2cdd470fb06be43f3e55f015ec42626871682005d9b8f"`
	api := newMockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == etag {
			answer(304, "", "ETag", etag)(w, r)
			return
		}
		answer(200, fixture(t, "api-catalog.json"), "ETag", etag, "Content-Type", "application/linkset+json", "Cache-Control", "public, max-age=300")(w, r)
	})
	request := api.client().APICatalog()

	catalog, err := request.Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	sent := api.only(t)
	equal(t, "request", []string{sent.Method, sent.Path, sent.Query}, []string{"GET", "/.well-known/api-catalog", ""})
	equal(t, "result", *catalog, smitebrain.APICatalogResponse{
		Data: smitebrain.APICatalog{Linkset: []smitebrain.APICatalogEntry{{
			Anchor:      "https://api.smitebrain.com",
			ServiceDesc: []smitebrain.APICatalogLink{{Href: "https://api.smitebrain.com/v1/openapi.json"}},
			ServiceDoc:  []smitebrain.APICatalogLink{{Href: "https://api.smitebrain.com/docs"}},
			DescribedBy: []smitebrain.APICatalogLink{{Href: "https://api.smitebrain.com/llms.txt", Type: new("text/plain")}},
		}}},
		Metadata: smitebrain.Metadata{ETag: etag, CacheLifetime: new(300 * time.Second)},
	})

	again, err := request.IfNoneMatch(etag).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if again.NotModified == nil || again.Fresh != nil {
		t.Errorf("a matching ETag gave %s", show(again))
	}
}

func TestMedia(t *testing.T) {
	const etag = `"3bdea5f0eae64e87867a420489e670e69fe9e29147341e6d944395862b86d1b2"`
	image := fixture(t, "media-icon.synthetic.png")
	api := newMockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		headers := []string{"ETag", etag, "Cache-Control", "public, max-age=86400", "RateLimit-Policy", "120;w=60", "Content-Type", "image/png"}
		if r.Header.Get("If-None-Match") == etag {
			answer(304, "", headers...)(w, r)
			return
		}
		answer(200, image, headers...)(w, r)
	})
	// The base URL must play no part.
	client := smitebrain.New(smitebrain.WithBaseURL("http://unused.invalid"))
	request := client.Media(api.URL + "/v1/media/gods/icons/achilles.png?v=1%2C2")

	media, err := request.Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	sent := api.only(t)
	equal(t, "request", []string{sent.Method, sent.Path, sent.Query}, []string{"GET", "/v1/media/gods/icons/achilles.png", "v=1%2C2"})
	equal(t, "user agent", sent.Header.Get("User-Agent"), smitebrain.DefaultUserAgent)
	metadata := smitebrain.Metadata{ETag: etag, CacheLifetime: new(24 * time.Hour), RateLimitPolicy: "120;w=60"}
	equal(t, "media", *media, smitebrain.Media{Bytes: []byte(image), ContentType: "image/png", Metadata: metadata})

	again, err := request.IfNoneMatch(etag).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "matching ETag", *again, smitebrain.Revalidated[smitebrain.Media]{NotModified: &smitebrain.NotModified{Metadata: metadata}})

	fresh, err := request.IfNoneMatch(`"stale"`).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "stale ETag", fresh.Fresh, media)
}

// TestQueries sets every option of every endpoint and checks the exact URL.
func TestQueries(t *testing.T) {
	const master = smitebrain.RankMaster
	main := smitebrain.RoleFilterMain
	r := "r1-a"
	api := newMockAPI(t, answer(404, fixture(t, "error.not-found.json")))
	c := api.client()
	do := func(t *testing.T, err error) {
		t.Helper()
		if _, ok := err.(*smitebrain.APIError); !ok {
			t.Fatalf("got %v, want the API's error", err)
		}
	}
	for _, test := range []struct {
		want string
		err  error
	}{
		{"/?release=r1-a", failure(t, c.Home(&smitebrain.HomeOptions{Release: r}))},
		{"/v1/gods?release=r1-a", failure(t, c.Gods(&smitebrain.GodsOptions{Release: r}))},
		{"/v1/gods/Hua%20Mulan?release=r1-a", failure(t, c.God("Hua Mulan", &smitebrain.GodOptions{Release: r}))},
		{"/v1/gods/a%2Fb%3Fc%23d%25%26%2B%C3%A9~-_.", failure(t, c.God("a/b?c#d%&+é~-_.", nil))},
		{"/v1/items?release=r1-a", failure(t, c.Items(&smitebrain.ItemsOptions{Release: r}))},
		{"/v1/items/Devourer%27s%20Gauntlet?release=r1-a", failure(t, c.Item("Devourer's Gauntlet", &smitebrain.ItemOptions{Release: r}))},
		{"/v1/patches?release=r1-a", failure(t, c.Patches(&smitebrain.PatchesOptions{Release: r}))},
		{"/v1/ranks?release=r1-a&sr=0", failure(t, c.Ranks(&smitebrain.RanksOptions{Release: r, SR: new(0)}))},
		{"/v1/names?release=r1-a", failure(t, c.Names(&smitebrain.NamesOptions{Release: r}))},
		{"/v1/search?q=anti+heal+%26+%C3%A9%3D%2B&type=god%2Cgod-item&limit=5&release=r1-a",
			failure(t, c.Search("anti heal & é=+", &smitebrain.SearchOptions{
				Types: []smitebrain.RecordType{smitebrain.RecordTypeGod, smitebrain.RecordTypeGodItem}, Limit: new(5), Release: r}))},
		{"/v1/search?q=x", failure(t, c.Search("x", &smitebrain.SearchOptions{Types: []smitebrain.RecordType{}}))},
		{"/v1/stats/gods?rank=obsidian&role=jungle&window=ob49&sort=winRateLowerBound&minGames=0&limit=5&release=r1-a",
			failure(t, c.GodStats(smitebrain.RankObsidian, &smitebrain.GodStatsOptions{
				Role: smitebrain.RoleJungle, Window: "ob49", Sort: smitebrain.GodStatsSortWinRateLowerBound, MinGames: new(0), Limit: new(5), Release: r}))},
		{"/v1/stats/gods?rank=master", failure(t, c.GodStats(master, &smitebrain.GodStatsOptions{}))},
		{"/v1/stats/gods/thor?rank=demigod&role=main&window=30d&minGames=1&limit=2&includeComponents=false&release=r1-a",
			failure(t, c.GodStatsDetail("thor", smitebrain.RankDemigod, &smitebrain.GodStatsDetailOptions{
				Role: main, Window: smitebrain.WindowDays30, MinGames: new(1), Limit: new(2), IncludeComponents: new(false), Release: r}))},
		{"/v1/stats/god-details?rank=master&role=solo&window=14d&minGames=1&limit=2&release=r1-a",
			failure(t, c.BulkGodDetails(master, &smitebrain.BulkGodDetailsOptions{
				Role: smitebrain.RoleSolo, Window: smitebrain.WindowDays14, MinGames: new(1), Limit: new(2), Release: r}))},
		{"/v1/stats/gods/thor/ranks?role=mid&window=30d&release=r1-a",
			failure(t, c.GodRankStats("thor", &smitebrain.GodRankStatsOptions{
				Role: smitebrain.RoleFilter(smitebrain.RoleMid), Window: smitebrain.WindowDays30, Release: r}))},
		{"/v1/stats/gods/thor/matchups?rank=master&role=main&window=30d&opponent=Hua+Mulan&opponentRole=solo&minGames=0&limit=3&order=best&release=r1-a",
			failure(t, c.GodMatchups("thor", master, &smitebrain.GodMatchupsOptions{
				Role: main, Window: smitebrain.WindowDays30, Opponent: "Hua Mulan", OpponentRole: smitebrain.RoleSolo,
				MinGames: new(0), Limit: new(3), Order: smitebrain.MatchupOrderBest, Release: r}))},
		{"/v1/stats/ranks?role=carry&window=7d&minGames=0&limit=3&order=rise&release=r1-a",
			failure(t, c.RankTrends(&smitebrain.RankTrendsOptions{
				Role: smitebrain.RoleCarry, Window: smitebrain.WindowDays7, MinGames: new(0), Limit: new(3), Order: smitebrain.RankTrendsOrderRise, Release: r}))},
		{"/v1/stats/patches?rank=master&role=main&god=thor&minGames=0&limit=3&order=most-played&release=r1-a",
			failure(t, c.PatchTrends(master, &smitebrain.PatchTrendsOptions{
				Role: main, God: "thor", MinGames: new(0), Limit: new(3), Order: smitebrain.PatchTrendsOrderMostPlayed, Release: r}))},
		{"/v1/stats/items?rank=master&role=support&window=current-patch&sort=games&slot=unknown&effect=anti+heal&minGames=0&limit=3&includeComponents=true&release=r1-a",
			failure(t, c.ItemStats(master, &smitebrain.ItemStatsOptions{
				Role: smitebrain.RoleSupport, Window: smitebrain.WindowCurrentPatch, Sort: smitebrain.ItemStatsSortGames, Slot: smitebrain.ItemSlotUnrecorded,
				Effect: "anti heal", MinGames: new(0), Limit: new(3), IncludeComponents: new(true), Release: r}))},
		{"/v1/stats/items/item_2?rank=master&role=solo&window=previous-patch&release=r1-a",
			failure(t, c.ItemStatsDetail("item_2", master, &smitebrain.ItemStatsDetailOptions{
				Role: smitebrain.RoleSolo, Window: smitebrain.WindowPreviousPatch, Release: r}))},
		{"/v1/stats/aspects?rank=master&role=main&window=30d&god=thor&order=worst&minGames=0&limit=3&release=r1-a",
			failure(t, c.AspectStats(master, &smitebrain.AspectStatsOptions{
				Role: main, Window: smitebrain.WindowDays30, God: "thor", Order: smitebrain.AspectStatsOrderWorst, MinGames: new(0), Limit: new(3), Release: r}))},
		{"/v1/stats/matchups?rank=master&role=mid&opponent=thor%2CHua+Mulan&window=30d&order=delta&minGames=0&limit=3&release=r1-a",
			failure(t, c.CounterPicks(master, smitebrain.RoleMid, opponents(t, "thor", "Hua Mulan"), &smitebrain.CounterPickOptions{
				Window: smitebrain.WindowDays30, Order: smitebrain.CounterPickOrderDelta, MinGames: new(0), Limit: new(3), Release: r}))},
		{"/v1/recent-builds?rank=master&role=solo&window=7d&release=r1-a",
			failure(t, c.BulkRecentBuilds(master, &smitebrain.BulkRecentBuildsOptions{Role: smitebrain.RoleSolo, Window: smitebrain.WindowDays7, Release: r}))},
		{"/v1/recent-builds/thor?rank=master&role=main&window=7d&result=win&limit=3&release=r1-a",
			failure(t, c.GodRecentBuilds("thor", master, &smitebrain.GodRecentBuildsOptions{
				Role: main, Window: smitebrain.WindowDays7, Result: smitebrain.BuildResultWin, Limit: new(3), Release: r}))},
		// A role the package does not know is left for the API to judge.
		{"/v1/stats/gods?rank=master&role=roamer", failure(t, c.GodStats(master, &smitebrain.GodStatsOptions{Role: "roamer"}))},
	} {
		do(t, test.err)
		sent := api.received()[0]
		api.mu.Lock()
		api.requests = api.requests[1:]
		api.mu.Unlock()
		got := sent.Path
		if sent.Query != "" {
			got += "?" + sent.Query
		}
		equal(t, "URL", got, test.want)
	}
}

// failure sends a request and returns its error.
func failure[R any](t testing.TB, request *smitebrain.Request[R]) error {
	t.Helper()
	_, err := request.Do(t.Context())
	return err
}
