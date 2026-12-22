package smitebrain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"unicode/utf8"
)

// The API's limits on a [FeedbackReport], in characters.
const (
	// FeedbackSummaryMax is the most characters a summary may hold.
	FeedbackSummaryMax = 1000
	// FeedbackNameMax is the most characters Tool and Route may each hold.
	FeedbackNameMax = 100
	// FeedbackDetailsMax is the most characters Details may hold.
	FeedbackDetailsMax = 2000
)

// FeedbackCategory is the kind of problem a [FeedbackReport] is about.
type FeedbackCategory string

// The categories the API accepts.
const (
	// FeedbackCategoryWrongData: data the API returned is wrong.
	FeedbackCategoryWrongData FeedbackCategory = "wrong_data"
	// FeedbackCategoryMissingData: data the API should have is missing.
	FeedbackCategoryMissingData FeedbackCategory = "missing_data"
	// FeedbackCategoryError: a request failed with an error.
	FeedbackCategoryError FeedbackCategory = "error"
	// FeedbackCategoryConfusingDocs: the documentation is confusing or wrong.
	FeedbackCategoryConfusingDocs FeedbackCategory = "confusing_docs"
	// FeedbackCategoryFeatureRequest: a feature the API does not have yet.
	FeedbackCategoryFeatureRequest FeedbackCategory = "feature_request"
	// FeedbackCategoryOther: anything else.
	FeedbackCategoryOther FeedbackCategory = "other"
)

var feedbackCategories = []FeedbackCategory{
	FeedbackCategoryWrongData, FeedbackCategoryMissingData, FeedbackCategoryError,
	FeedbackCategoryConfusingDocs, FeedbackCategoryFeatureRequest, FeedbackCategoryOther,
}

// FeedbackReport is a report about the API, sent with [Client.Feedback].
//
// Summary and Category are required. The rest is not sent when left empty.
// The report goes to the SmiteBrain operators: leave credentials and personal
// information out of it.
type FeedbackReport struct {
	// Summary says what went wrong or was missing.
	Summary string `json:"summary"`
	// Category is the kind of problem.
	Category FeedbackCategory `json:"category"`
	// Tool is the MCP tool the report is about.
	Tool string `json:"tool,omitempty"`
	// Route is the REST route the report is about, such as "/v1/gods".
	Route string `json:"route,omitempty"`
	// Details says what was sent and what came back.
	Details string `json:"details,omitempty"`
}

// Validate checks the report against the API's limits, as [Client.Feedback]
// does before sending it. It returns a [*FeedbackError] for a field of the
// wrong length and an [*ArgumentError] for an unknown category.
func (r FeedbackReport) Validate() error {
	if r.Summary == "" {
		return &FeedbackError{Field: FeedbackFieldSummary, Max: FeedbackSummaryMax}
	}
	for _, field := range []struct {
		name  FeedbackField
		value string
		max   int
	}{
		{FeedbackFieldSummary, r.Summary, FeedbackSummaryMax},
		{FeedbackFieldTool, r.Tool, FeedbackNameMax},
		{FeedbackFieldRoute, r.Route, FeedbackNameMax},
		{FeedbackFieldDetails, r.Details, FeedbackDetailsMax},
	} {
		if length := utf8.RuneCountInString(field.value); length > field.max {
			return &FeedbackError{Field: field.name, Length: length, Max: field.max}
		}
	}
	if !slices.Contains(feedbackCategories, r.Category) {
		return &ArgumentError{Name: "category", Value: string(r.Category), Reason: "the API does not accept it"}
	}
	return nil
}

// FeedbackField is a field of a [FeedbackReport] that has a length limit.
type FeedbackField string

// The fields with a length limit.
const (
	// FeedbackFieldSummary is the summary.
	FeedbackFieldSummary FeedbackField = "summary"
	// FeedbackFieldTool is the MCP tool name.
	FeedbackFieldTool FeedbackField = "tool"
	// FeedbackFieldRoute is the REST route.
	FeedbackFieldRoute FeedbackField = "route"
	// FeedbackFieldDetails is the details.
	FeedbackFieldDetails FeedbackField = "details"
)

// FeedbackError says why a [FeedbackReport] was not sent: a field breaks one
// of the API's length limits.
type FeedbackError struct {
	// Field is the field at fault.
	Field FeedbackField
	// Length is how many characters it holds. Zero means that the summary,
	// which is required, is empty.
	Length int
	// Max is the most characters it may hold.
	Max int
}

// Error describes the limit that was broken.
func (e *FeedbackError) Error() string {
	const prefix = "smitebrain: the feedback report was not sent: "
	if e.Length == 0 {
		return prefix + "the summary is empty, but the API needs at least one character"
	}
	return prefix + fmt.Sprintf("the %s holds %d characters, but the API accepts at most %d", e.Field, e.Length, e.Max)
}

// FeedbackReceipt is the API's answer to a [FeedbackReport]: it was received.
type FeedbackReceipt struct {
	// Accepted says whether the report was accepted. The API sends true.
	Accepted bool
	// RateLimitPolicy is the RateLimit-Policy header, verbatim, or empty if
	// the server sent none.
	RateLimitPolicy string
}

// Feedback sends a problem report to the API operators.
//
// The report is checked with [FeedbackReport.Validate] first, and one that
// fails is not sent. Unlike every other call, a report is never retried, even
// with [WithRetry]: sending it again could file it twice.
//
// Do not put credentials or personal information in a report.
func (c *Client) Feedback(ctx context.Context, report FeedbackReport) (*FeedbackReceipt, error) {
	if err := report.Validate(); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(report)
	if err != nil {
		return nil, err // cannot happen: the report holds only strings
	}
	header := http.Header{"Content-Type": {"application/json"}}
	resp, err := c.send(ctx, http.MethodPost, c.baseURL+"/v1/feedback", header, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if !isSuccess(resp) {
		return nil, readAPIError(ctx, resp)
	}
	body, err := readBody(ctx, resp)
	if err != nil {
		return nil, err
	}
	var receipt struct {
		Accepted bool `json:"accepted"`
	}
	if err := decodeJSON(body, &receipt); err != nil {
		return nil, &DecodeError{Err: err}
	}
	return &FeedbackReceipt{
		Accepted:        receipt.Accepted,
		RateLimitPolicy: headerText(resp.Header, "Ratelimit-Policy"),
	}, nil
}
