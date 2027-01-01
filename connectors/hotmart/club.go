package hotmart

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// ClubService provides operations on Hotmart Club (members area) modules,
// pages, students, and lesson progress.
type ClubService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// ClubPageSummary summarizes a page inside a [ClubModule].
type ClubPageSummary struct {
	// PageID is the unique page identifier.
	PageID string `json:"page_id"`
	// Name is the page title.
	Name string `json:"name"`
	// Type is the page type (for example, CONTENT, QUIZ).
	Type string `json:"type"`
	// Published reports whether the page is published.
	Published bool `json:"published"`
}

// ClubModule represents a Hotmart Club module.
type ClubModule struct {
	// ModuleID is the unique module identifier.
	ModuleID string `json:"module_id"`
	// Name is the module title.
	Name string `json:"name"`
	// Sequence is the display order of the module.
	Sequence int `json:"sequence"`
	// IsExtra reports whether this is an extra module.
	IsExtra bool `json:"is_extra"`
	// IsExtraPaid reports whether this is a paid extra module.
	IsExtraPaid bool `json:"is_extra_paid"`
	// IsPublic reports whether the module is publicly visible.
	IsPublic bool `json:"is_public"`
	// Pages lists summary entries for pages inside the module.
	Pages []ClubPageSummary `json:"pages"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ClubModule] fields and preserves unknown JSON keys in Extra.
func (c *ClubModule) UnmarshalJSON(data []byte) error {
	type alias ClubModule
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [ClubModule] fields merged with unknown fields preserved in Extra.
func (c ClubModule) MarshalJSON() ([]byte, error) {
	type alias ClubModule
	return marshalWithExtra(alias(c), c.Extra)
}

// ClubModulesOptions configures [ClubService.Modules].
type ClubModulesOptions struct {
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// IsExtra optionally filters extra modules when non-nil.
	IsExtra *bool
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}

// Modules lists modules for a Hotmart Club subdomain via
// GET /club/api/v1/modules.
func (s *ClubService) Modules(ctx context.Context, opts ClubModulesOptions) ([]ClubModule, *Response, error) {
	if err := requireNonEmpty("subdomain", opts.Subdomain); err != nil {
		return nil, nil, err
	}
	q := url.Values{}
	q.Set("subdomain", opts.Subdomain)
	if opts.IsExtra != nil {
		q.Set("is_extra", strconv.FormatBool(*opts.IsExtra))
	}
	setOptionalString(q, "select", opts.Select)

	var out []ClubModule
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"club", "api", "v1", "modules"},
		query:        q,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// ClubPageV2 represents a module page returned by the v2 Club pages endpoint.
type ClubPageV2 struct {
	// PageID is the unique page identifier.
	PageID string `json:"page_id"`
	// Name is the page title.
	Name string `json:"name"`
	// Type is the page type.
	Type string `json:"type"`
	// PageOrder is the display order of the page inside the module.
	PageOrder int `json:"page_order"`
	// Published reports whether the page is published.
	Published bool `json:"published"`
	// HasMedia reports whether the page contains media attachments.
	HasMedia bool `json:"has_media"`
	// RatesAverage is the average student rating as an exact decimal.
	RatesAverage Decimal `json:"rates_average"`
	// TotalComments is the total number of comments on the page.
	TotalComments int `json:"total_comments"`
	// DripConfig preserves the raw class drip/scheduling configuration. Kept as
	// raw JSON because its structure varies by class scheduling mode and is not
	// formally fixed in the official documentation:
	// https://developers.hotmart.com/docs/pt-BR/v2/club/get-pages-club/
	DripConfig json.RawMessage `json:"drip_config,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ClubPageV2] fields and preserves unknown JSON keys in Extra.
func (c *ClubPageV2) UnmarshalJSON(data []byte) error {
	type alias ClubPageV2
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [ClubPageV2] fields merged with unknown fields preserved in Extra.
func (c ClubPageV2) MarshalJSON() ([]byte, error) {
	type alias ClubPageV2
	return marshalWithExtra(alias(c), c.Extra)
}

// ClubPagesOptions configures [ClubService.Pages] (v2).
type ClubPagesOptions struct {
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// ProductID is the required numeric product ID.
	ProductID int64
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}

// Pages lists pages for moduleID using the current v2 endpoint:
// GET /club/api/v2/modules/{module_id}/pages.
func (s *ClubService) Pages(ctx context.Context, moduleID string, opts ClubPagesOptions) ([]ClubPageV2, *Response, error) {
	if err := validatePathSegment(moduleID); err != nil {
		return nil, nil, err
	}
	if err := requireNonEmpty("subdomain", opts.Subdomain); err != nil {
		return nil, nil, err
	}
	if opts.ProductID <= 0 {
		return nil, nil, errors.New("hotmart: product_id must be positive")
	}
	q := url.Values{}
	q.Set("subdomain", opts.Subdomain)
	q.Set("product_id", strconv.FormatInt(opts.ProductID, 10))
	setOptionalString(q, "select", opts.Select)

	var out []ClubPageV2
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"club", "api", "v2", "modules", moduleID, "pages"},
		query:        q,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// ClubPageV1 represents a module page returned by the legacy v1 Club pages
// endpoint. Hotmart recommends migrating to [ClubService.Pages] (v2).
type ClubPageV1 struct {
	// PageID is the unique page identifier.
	PageID string `json:"page_id"`
	// Name is the page title.
	Name string `json:"name"`
	// Type is the page type.
	Type string `json:"type"`
	// PageOrder is the display order of the page inside the module.
	PageOrder int `json:"page_order"`
	// Published reports whether the page is published.
	Published bool `json:"published"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ClubPageV1] fields and preserves unknown JSON keys in Extra.
func (c *ClubPageV1) UnmarshalJSON(data []byte) error {
	type alias ClubPageV1
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [ClubPageV1] fields merged with unknown fields preserved in Extra.
func (c ClubPageV1) MarshalJSON() ([]byte, error) {
	type alias ClubPageV1
	return marshalWithExtra(alias(c), c.Extra)
}

// ClubPagesV1Options configures [ClubService.PagesV1].
type ClubPagesV1Options struct {
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}

// PagesV1 lists pages for moduleID using the legacy v1 endpoint:
// GET /club/api/v1/modules/{module_id}/pages. Hotmart recommends using
// [ClubService.Pages] (v2) instead.
func (s *ClubService) PagesV1(ctx context.Context, moduleID string, opts ClubPagesV1Options) ([]ClubPageV1, *Response, error) {
	if err := validatePathSegment(moduleID); err != nil {
		return nil, nil, err
	}
	if err := requireNonEmpty("subdomain", opts.Subdomain); err != nil {
		return nil, nil, err
	}
	q := url.Values{}
	q.Set("subdomain", opts.Subdomain)
	setOptionalString(q, "select", opts.Select)

	var out []ClubPageV1
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"club", "api", "v1", "modules", moduleID, "pages"},
		query:        q,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// ClubUserProgress summarizes a student's course completion progress.
type ClubUserProgress struct {
	// Completed is the number of completed lessons.
	Completed int `json:"completed"`
	// CompletedPercentage is the completion percentage (0..100).
	CompletedPercentage int `json:"completed_percentage"`
	// Total is the total number of lessons.
	Total int `json:"total"`
}

// ClubUser represents a student enrolled in a Hotmart Club subdomain.
type ClubUser struct {
	// UserID is the unique Club user identifier.
	UserID string `json:"user_id"`
	// Engagement is the student engagement level.
	Engagement string `json:"engagement"`
	// Name is the student's full name.
	Name string `json:"name"`
	// Email is the student's email address.
	Email string `json:"email"`
	// LastAccessDate is the timestamp of the student's last access (Unix ms).
	LastAccessDate EpochMillis `json:"last_access_date"`
	// Role is the user's role in the Club (for example, STUDENT, ADMIN).
	Role string `json:"role"`
	// FirstAccessDate is the timestamp of the student's first access (Unix ms).
	FirstAccessDate EpochMillis `json:"first_access_date"`
	// Locale is the student's locale.
	Locale string `json:"locale"`
	// Status is the enrollment status.
	Status string `json:"status"`
	// AccessCount is the number of times the student accessed the Club.
	AccessCount int `json:"access_count"`
	// PlusAccess indicates Club Plus access details, if any.
	PlusAccess string `json:"plus_access"`
	// Progress holds lesson completion counts and percentage.
	Progress ClubUserProgress `json:"progress"`
	// PurchaseDate is when the student purchased access (Unix ms).
	PurchaseDate EpochMillis `json:"purchase_date"`
	// ClassID is the class/cohort identifier.
	ClassID string `json:"class_id"`
	// Type is the enrollment type (for example, BUYER, FREE).
	Type string `json:"type"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ClubUser] fields and preserves unknown JSON keys in Extra.
func (c *ClubUser) UnmarshalJSON(data []byte) error {
	type alias ClubUser
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [ClubUser] fields merged with unknown fields preserved in Extra.
func (c ClubUser) MarshalJSON() ([]byte, error) {
	type alias ClubUser
	return marshalWithExtra(alias(c), c.Extra)
}

// ClubUsersOptions configures [ClubService.Users] and [ClubService.AllUsers].
type ClubUsersOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// Email optionally filters students by email address.
	Email string
}

// toQuery converts opts into URL query parameters.
func (o ClubUsersOptions) toQuery() (url.Values, error) {
	if err := requireNonEmpty("subdomain", o.Subdomain); err != nil {
		return nil, err
	}
	q := url.Values{}
	o.applyToQuery(q)
	q.Set("subdomain", o.Subdomain)
	setOptionalString(q, "email", o.Email)
	return q, nil
}

// Users retrieves a page of Hotmart Club students via GET /club/api/v1/users.
func (s *ClubService) Users(ctx context.Context, opts ClubUsersOptions) (Page[ClubUser], *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return Page[ClubUser]{}, nil, err
	}
	var page Page[ClubUser]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"club", "api", "v1", "users"},
		query:        q,
	}, &page)
	if err != nil {
		return Page[ClubUser]{}, resp, err
	}
	return page, resp, nil
}

// AllUsers iterates over all pages of Hotmart Club students.
func (s *ClubService) AllUsers(ctx context.Context, opts ClubUsersOptions) iter.Seq2[ClubUser, error] {
	return paginate(ctx, opts.PageToken, func(ctx context.Context, token string) (Page[ClubUser], error) {
		cur := opts
		cur.PageToken = token
		page, _, err := s.Users(ctx, cur)
		return page, err
	})
}

// ClubLessonProgress represents a student's completion state for a single
// lesson.
type ClubLessonProgress struct {
	// PageID is the unique page/lesson identifier.
	PageID string `json:"page_id"`
	// PageName is the lesson title.
	PageName string `json:"page_name"`
	// ModuleName is the parent module title.
	ModuleName string `json:"module_name"`
	// IsModuleExtra reports whether the parent module is an extra module.
	IsModuleExtra bool `json:"is_module_extra"`
	// IsCompleted reports whether the student completed the lesson.
	IsCompleted bool `json:"is_completed"`
	// CompletedDate is when the lesson was completed (Unix ms).
	CompletedDate EpochMillis `json:"completed_date"`
}

// ClubUserLessonsResponse wraps the lessons progress list for a student.
type ClubUserLessonsResponse struct {
	// Lessons lists lesson progress entries for the student.
	Lessons []ClubLessonProgress `json:"lessons"`
}

// ClubUserLessonsOptions configures [ClubService.UserLessons].
type ClubUserLessonsOptions struct {
	// Subdomain is the required Hotmart Club subdomain.
	Subdomain string
	// Select is an optional comma-separated field list for Custom Response.
	Select string
}

// UserLessons retrieves a student's lesson progress via
// GET /club/api/v1/users/{user_id}/lessons.
func (s *ClubService) UserLessons(ctx context.Context, userID string, opts ClubUserLessonsOptions) (ClubUserLessonsResponse, *Response, error) {
	if err := validatePathSegment(userID); err != nil {
		return ClubUserLessonsResponse{}, nil, err
	}
	if err := requireNonEmpty("subdomain", opts.Subdomain); err != nil {
		return ClubUserLessonsResponse{}, nil, err
	}
	q := url.Values{}
	q.Set("subdomain", opts.Subdomain)
	setOptionalString(q, "select", opts.Select)

	var out ClubUserLessonsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"club", "api", "v1", "users", userID, "lessons"},
		query:        q,
	}, &out)
	if err != nil {
		return ClubUserLessonsResponse{}, resp, err
	}
	return out, resp, nil
}
