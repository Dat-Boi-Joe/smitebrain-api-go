// Package smitebrain is an unofficial client for the [SmiteBrain API], which
// serves a read-only SMITE 2 catalogue and ranked Conquest stats. No API key
// is needed.
//
//	client := smitebrain.New()
//	gods, err := client.Gods(nil).Do(ctx)
//
// # Requests
//
// Every endpoint method on [Client] builds a [Request] and sends nothing.
// [Request.Do] sends it. For the API's data the result is a [Response]: the
// typed data, the release it was computed from, and the ETag, cache lifetime
// and rate-limit policy the API sent with it.
//
// Required parameters are arguments. Optional ones are fields of an options
// struct, and a nil options pointer means the API's defaults. A field left at
// its zero value is not sent. Numbers and booleans are pointers, because 0
// and false mean something to the API; set them with the built-in new:
//
//	client.GodStats(smitebrain.RankMaster, &smitebrain.GodStatsOptions{
//		Role:     smitebrain.RoleJungle,
//		MinGames: new(50),
//	})
//
// # Responses
//
// A pointer field is nil when the API sent null or left the field out, so a
// missing win rate can be told from one of zero. Text with a known set of
// values, such as [Role] or [ItemType], is a string type with constants; a
// value this version does not know is kept as the API sent it.
//
// # Conditional requests
//
// Add [Request.IfNoneMatch] with an ETag you kept to any request. The result
// is then a [Revalidated]: fresh data, or a not-modified outcome, which is
// not an error.
//
// # Errors
//
// Failures are an [*APIError] (the API answered with a non-success status), a
// [*TransportError] (no complete answer arrived) or a [*DecodeError] (the
// answer was not what this package expects). A request that breaks a rule
// this package checks itself is an [*ArgumentError] or a [*FeedbackError],
// and is not sent. Use [errors.As] to tell them apart.
//
// Nothing is retried unless [WithRetry] switches it on.
//
// This package is not affiliated with SmiteBrain or Hi-Rez Studios. Stats are
// licensed CC BY 4.0: credit "Stats by smitebrain" with a link to
// https://smitebrain.com. Game names, text and art belong to Hi-Rez Studios.
//
// [SmiteBrain API]: https://api.smitebrain.com/docs
package smitebrain
