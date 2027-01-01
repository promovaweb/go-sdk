package eduzz

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// AlpaclassService provides access to Alpaclass producer endpoints under
// /alpaclass/v1.
type AlpaclassService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// AlpaclassTeam represents a school (team) owned by the producer.
type AlpaclassTeam struct {
	// ID is the team identifier.
	ID string `json:"id"`
	// Name is the team display name.
	Name string `json:"name"`
	// URL is the school URL.
	URL string `json:"url"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListAlpaclassTeamsOptions filters GET /alpaclass/v1/producer/teams.
type ListAlpaclassTeamsOptions struct {
	// Sort sets the sort field/direction.
	Sort string
}

// ListTeams lists the producer's Alpaclass schools
// (GET /alpaclass/v1/producer/teams).
func (s *AlpaclassService) ListTeams(ctx context.Context, opts ListAlpaclassTeamsOptions) (ItemsEnvelope[AlpaclassTeam], *Response, error) {
	q := url.Values{}
	if opts.Sort != "" {
		q.Set("sort", opts.Sort)
	}
	var out ItemsEnvelope[AlpaclassTeam]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"alpaclass", "v1", "producer", "teams"},
		query:        q,
	}, &out)
	if err != nil {
		return ItemsEnvelope[AlpaclassTeam]{}, resp, err
	}
	return out, resp, nil
}

// AlpaclassStudent is the central Alpaclass student type returned by
// ListStudents, GetStudent, CreateStudent, and SetStudentPendingDocuments.
type AlpaclassStudent struct {
	// ID is the student identifier.
	ID string `json:"id"`
	// Name is the student's full name.
	Name string `json:"name"`
	// Email is the student's email address.
	Email string `json:"email"`
	// Document is the student's tax document, when returned.
	Document string `json:"document,omitempty"`
	// Phone is the student's phone number, when returned.
	Phone string `json:"phone,omitempty"`
	// PendingDocuments reports whether the student has pending documents.
	PendingDocuments bool `json:"pendingDocuments,omitempty"`
	// CreatedAt is the creation timestamp returned by ListStudents.
	CreatedAt string `json:"createdAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListAlpaclassStudentsOptions filters GET /alpaclass/v1/producer/teams/{teamId}/students.
type ListAlpaclassStudentsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Sort sets the sort order.
	Sort string
	// ID filters by student ID.
	ID string
	// Email filters by student email.
	Email string
	// Document filters by student document.
	Document string
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
	// IsFrozen filters by frozen student status when non-nil.
	IsFrozen *bool
}

// toQuery encodes opts into URL query parameters.
func (o ListAlpaclassStudentsOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.Sort != "" {
		q.Set("sort", o.Sort)
	}
	if o.ID != "" {
		q.Set("id", o.ID)
	}
	if o.Email != "" {
		q.Set("email", o.Email)
	}
	if o.Document != "" {
		q.Set("document", o.Document)
	}
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	if o.IsFrozen != nil {
		q.Set("isFrozen", strconv.FormatBool(*o.IsFrozen))
	}
	return q
}

// ListStudents lists students of a school
// (GET /alpaclass/v1/producer/teams/{teamId}/students).
func (s *AlpaclassService) ListStudents(ctx context.Context, teamID string, opts ListAlpaclassStudentsOptions) (Page[AlpaclassStudent], *Response, error) {
	if err := validatePathSegment(teamID); err != nil {
		return Page[AlpaclassStudent]{}, nil, err
	}
	var out Page[AlpaclassStudent]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"alpaclass", "v1", "producer", "teams", teamID, "students"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[AlpaclassStudent]{}, resp, err
	}
	return out, resp, nil
}

// StudentsIter returns an iterator over all students in teamID matching opts.
func (s *AlpaclassService) StudentsIter(ctx context.Context, teamID string, opts ListAlpaclassStudentsOptions) iter.Seq2[AlpaclassStudent, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[AlpaclassStudent], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListStudents(ctx, teamID, cur)
		return page, err
	})
}

// GetStudent returns details for a single student
// (GET /alpaclass/v1/producer/teams/{teamId}/students/{studentId}).
func (s *AlpaclassService) GetStudent(ctx context.Context, teamID, studentID string) (AlpaclassStudent, *Response, error) {
	if err := validatePathSegment(teamID); err != nil {
		return AlpaclassStudent{}, nil, err
	}
	if err := validatePathSegment(studentID); err != nil {
		return AlpaclassStudent{}, nil, err
	}
	var out AlpaclassStudent
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"alpaclass", "v1", "producer", "teams", teamID, "students", studentID},
	}, &out)
	if err != nil {
		return AlpaclassStudent{}, resp, err
	}
	return out, resp, nil
}

// CreateAlpaclassStudentInput is the request payload for
// POST /alpaclass/v1/producer/teams/{teamId}/students.
type CreateAlpaclassStudentInput struct {
	// Name is the student's full name.
	Name string `json:"name"`
	// Email is the student's email address.
	Email string `json:"email"`
	// Phone is the student's phone number.
	Phone string `json:"phone"`
	// Document is the student's tax document.
	Document string `json:"document"`
	// Tags lists tags assigned to the student.
	Tags []string `json:"tags"`
}

// CreateStudent creates a student in a school
// (POST /alpaclass/v1/producer/teams/{teamId}/students).
//
// This operation creates a student enrollment record and may notify the
// student; it is never retried automatically.
func (s *AlpaclassService) CreateStudent(ctx context.Context, teamID string, in CreateAlpaclassStudentInput) (AlpaclassStudent, *Response, error) {
	if err := validatePathSegment(teamID); err != nil {
		return AlpaclassStudent{}, nil, err
	}
	var out AlpaclassStudent
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"alpaclass", "v1", "producer", "teams", teamID, "students"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return AlpaclassStudent{}, resp, err
	}
	return out, resp, nil
}

// SetAlpaclassPendingDocumentsInput is the request payload for
// PUT /alpaclass/v1/producer/teams/{teamId}/students/{studentId}/pending-documents.
type SetAlpaclassPendingDocumentsInput struct {
	// PendingDocuments sets whether the student has pending documents.
	PendingDocuments bool `json:"pendingDocuments"`
}

// SetStudentPendingDocuments sets a student's pending-documents flag
// (PUT /alpaclass/v1/producer/teams/{teamId}/students/{studentId}/pending-documents).
//
// This operation mutates student access state and is never retried automatically.
func (s *AlpaclassService) SetStudentPendingDocuments(ctx context.Context, teamID, studentID string, in SetAlpaclassPendingDocumentsInput) (AlpaclassStudent, *Response, error) {
	if err := validatePathSegment(teamID); err != nil {
		return AlpaclassStudent{}, nil, err
	}
	if err := validatePathSegment(studentID); err != nil {
		return AlpaclassStudent{}, nil, err
	}
	var out AlpaclassStudent
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"alpaclass", "v1", "producer", "teams", teamID, "students", studentID, "pending-documents"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return AlpaclassStudent{}, resp, err
	}
	return out, resp, nil
}

// AlpaclassCourse represents an Alpaclass course reference.
type AlpaclassCourse struct {
	// ID is the course identifier.
	ID string `json:"id"`
	// Name is the course name.
	Name string `json:"name"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// AlpaclassEnrollment represents a student's enrollment in an Alpaclass course.
type AlpaclassEnrollment struct {
	// ID is the enrollment identifier.
	ID string `json:"id"`
	// CreatedAt is when the enrollment was created.
	CreatedAt string `json:"createdAt"`
	// CertificateURL is the optional certificate URL.
	CertificateURL string `json:"certificateUrl,omitempty"`
	// Progress is the course completion percentage.
	Progress Decimal `json:"progress"`
	// Course identifies the enrolled course.
	Course AlpaclassCourse `json:"course"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListStudentEnrollments returns a paginated page of a student's enrollments
// (GET /alpaclass/v1/producer/teams/{teamId}/students/{studentId}/enrollments).
func (s *AlpaclassService) ListStudentEnrollments(ctx context.Context, teamID, studentID string, opts PageOptions) (Page[AlpaclassEnrollment], *Response, error) {
	if err := validatePathSegment(teamID); err != nil {
		return Page[AlpaclassEnrollment]{}, nil, err
	}
	if err := validatePathSegment(studentID); err != nil {
		return Page[AlpaclassEnrollment]{}, nil, err
	}
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[AlpaclassEnrollment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"alpaclass", "v1", "producer", "teams", teamID, "students", studentID, "enrollments"},
		query:        q,
	}, &out)
	if err != nil {
		return Page[AlpaclassEnrollment]{}, resp, err
	}
	return out, resp, nil
}

// ReplaceAlpaclassCertificateInput is the request payload for
// POST /alpaclass/v1/producer/teams/{teamSlug}/enrollments/{enrollmentId}/certificate.
type ReplaceAlpaclassCertificateInput struct {
	// URL is the external certificate URL replacing the default certificate.
	URL string `json:"url"`
}

// ReplaceEnrollmentCertificate replaces a student's certificate with an
// external certificate URL
// (POST /alpaclass/v1/producer/teams/{teamSlug}/enrollments/{enrollmentId}/certificate).
//
// This operation mutates student enrollment records and is never retried
// automatically.
func (s *AlpaclassService) ReplaceEnrollmentCertificate(ctx context.Context, teamSlug, enrollmentID string, in ReplaceAlpaclassCertificateInput) (*Response, error) {
	if err := validatePathSegment(teamSlug); err != nil {
		return nil, err
	}
	if err := validatePathSegment(enrollmentID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"alpaclass", "v1", "producer", "teams", teamSlug, "enrollments", enrollmentID, "certificate"},
		body:          in,
		sideEffecting: true,
	}, nil)
}

// AlpaclassDelivery is the central Alpaclass delivery type returned by
// ListDeliveries and GetDelivery.
type AlpaclassDelivery struct {
	// ID is the delivery identifier.
	ID string `json:"id"`
	// Name is the delivery name.
	Name string `json:"name"`
	// Platform is the source platform ("eduzz", "dmg", "hotmart", "kiwifi", "tmb", "api").
	Platform string `json:"platform"`
	// PlatformProductID is the product ID on the source platform (returned by GetDelivery).
	PlatformProductID string `json:"platformProductId,omitempty"`
	// PlatformOfferID is the optional offer ID on the source platform.
	PlatformOfferID string `json:"platformOfferId,omitempty"`
	// IsActive reports whether the delivery is active.
	IsActive bool `json:"isActive"`
	// IsSubscription reports whether the delivery is subscription-based.
	IsSubscription bool `json:"isSubscription"`
	// AutoRemoveAccess reports whether access is removed automatically (returned by GetDelivery).
	AutoRemoveAccess bool `json:"autoRemoveAccess,omitempty"`
	// Tags lists tags applied by this delivery (returned by GetDelivery).
	Tags []string `json:"tags,omitempty"`
	// EndsAfter is the access duration in days (returned by GetDelivery).
	EndsAfter int `json:"endsAfter,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListAlpaclassDeliveriesOptions filters Alpaclass delivery and delivery-course listings.
type ListAlpaclassDeliveriesOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Sort sets the sort field/direction.
	Sort string
}

// toQuery encodes opts into URL query parameters.
func (o ListAlpaclassDeliveriesOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.Sort != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// ListDeliveries lists deliveries for a school
// (GET /alpaclass/v1/producer/teams/{teamId}/deliveries).
func (s *AlpaclassService) ListDeliveries(ctx context.Context, teamID string, opts ListAlpaclassDeliveriesOptions) (Page[AlpaclassDelivery], *Response, error) {
	if err := validatePathSegment(teamID); err != nil {
		return Page[AlpaclassDelivery]{}, nil, err
	}
	var out Page[AlpaclassDelivery]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"alpaclass", "v1", "producer", "teams", teamID, "deliveries"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[AlpaclassDelivery]{}, resp, err
	}
	return out, resp, nil
}

// GetDelivery returns details for a single delivery
// (GET /alpaclass/v1/producer/teams/{teamId}/deliveries/{deliveryId}).
func (s *AlpaclassService) GetDelivery(ctx context.Context, teamID, deliveryID string) (AlpaclassDelivery, *Response, error) {
	if err := validatePathSegment(teamID); err != nil {
		return AlpaclassDelivery{}, nil, err
	}
	if err := validatePathSegment(deliveryID); err != nil {
		return AlpaclassDelivery{}, nil, err
	}
	var out AlpaclassDelivery
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"alpaclass", "v1", "producer", "teams", teamID, "deliveries", deliveryID},
	}, &out)
	if err != nil {
		return AlpaclassDelivery{}, resp, err
	}
	return out, resp, nil
}

// ListDeliveryCourses lists courses linked to a delivery
// (GET /alpaclass/v1/producer/teams/{teamId}/deliveries/{deliveryId}/courses).
func (s *AlpaclassService) ListDeliveryCourses(ctx context.Context, teamID, deliveryID string, opts ListAlpaclassDeliveriesOptions) (Page[AlpaclassCourse], *Response, error) {
	if err := validatePathSegment(teamID); err != nil {
		return Page[AlpaclassCourse]{}, nil, err
	}
	if err := validatePathSegment(deliveryID); err != nil {
		return Page[AlpaclassCourse]{}, nil, err
	}
	var out Page[AlpaclassCourse]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"alpaclass", "v1", "producer", "teams", teamID, "deliveries", deliveryID, "courses"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[AlpaclassCourse]{}, resp, err
	}
	return out, resp, nil
}
