package eduzz

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// NutrorService provides access to Nutror member-area endpoints under
// /nutror/v1.
type NutrorService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// NutrorStudent represents a student profile in Nutror.
type NutrorStudent struct {
	// ID is the student identifier.
	ID string `json:"id"`
	// Name is the student's full name.
	Name string `json:"name"`
	// Email is the student's email address.
	Email string `json:"email"`
	// Avatar is the student's avatar image URL.
	Avatar string `json:"avatar"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListNutrorStudentsOptions filters GET /nutror/v1/students.
type ListNutrorStudentsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// ID filters by student ID.
	ID string
	// Email filters by student email.
	Email string
}

// toQuery encodes opts into URL query parameters.
func (o ListNutrorStudentsOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ID != "" {
		q.Set("id", o.ID)
	}
	if o.Email != "" {
		q.Set("email", o.Email)
	}
	return q
}

// ListStudents lists Nutror students (GET /nutror/v1/students).
func (s *NutrorService) ListStudents(ctx context.Context, opts ListNutrorStudentsOptions) (Page[NutrorStudent], *Response, error) {
	var out Page[NutrorStudent]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "students"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[NutrorStudent]{}, resp, err
	}
	return out, resp, nil
}

// StudentsIter returns an iterator over all Nutror students matching opts.
func (s *NutrorService) StudentsIter(ctx context.Context, opts ListNutrorStudentsOptions) iter.Seq2[NutrorStudent, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[NutrorStudent], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListStudents(ctx, cur)
		return page, err
	})
}

// GetStudent returns a Nutror student profile by ID (GET /nutror/v1/students/{id}).
func (s *NutrorService) GetStudent(ctx context.Context, id string) (NutrorStudent, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return NutrorStudent{}, nil, err
	}
	var out NutrorStudent
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "students", id},
	}, &out)
	if err != nil {
		return NutrorStudent{}, resp, err
	}
	return out, resp, nil
}

// DeleteStudent permanently deletes a Nutror student
// (DELETE /nutror/v1/students/{id}).
//
// This operation permanently deletes data and is never retried automatically.
func (s *NutrorService) DeleteStudent(ctx context.Context, id string) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"nutror", "v1", "students", id},
		sideEffecting: true,
	}, nil)
}

// NutrorEnrollmentCourse identifies a course included in a [NutrorEnrollment].
type NutrorEnrollmentCourse struct {
	// Title is the course title.
	Title string `json:"title"`
	// Hash is the unique course hash.
	Hash string `json:"hash"`
}

// NutrorEnrollmentContent describes the content linked to a [NutrorEnrollment].
type NutrorEnrollmentContent struct {
	// Type is the content kind ("course" or "package").
	Type string `json:"type"`
	// Courses lists the courses included in the enrollment.
	Courses []NutrorEnrollmentCourse `json:"courses"`
}

// NutrorEnrollment represents a student's enrollment in Nutror.
type NutrorEnrollment struct {
	// ID is the enrollment identifier.
	ID string `json:"id"`
	// CreatedAt is when the enrollment was created.
	CreatedAt string `json:"createdAt"`
	// Status is the enrollment status ("active" or "inactive").
	Status string `json:"status"`
	// AllModulesReleased reports whether all modules are unlocked.
	AllModulesReleased bool `json:"allModulesReleased,omitempty"`
	// ExpiredAt is the optional expiration timestamp.
	ExpiredAt string `json:"expiredAt,omitempty"`
	// AcceptedTermAt is when the student accepted terms, if applicable.
	AcceptedTermAt string `json:"acceptedTermAt,omitempty"`
	// Content describes the enrolled course or package.
	Content NutrorEnrollmentContent `json:"content"`
	// Progress is the completion progress percentage.
	Progress Decimal `json:"progress"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListStudentEnrollments lists enrollments for a student
// (GET /nutror/v1/students/{id}/enrollments).
func (s *NutrorService) ListStudentEnrollments(ctx context.Context, studentID string, opts PageOptions) (Page[NutrorEnrollment], *Response, error) {
	if err := validatePathSegment(studentID); err != nil {
		return Page[NutrorEnrollment]{}, nil, err
	}
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[NutrorEnrollment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "students", studentID, "enrollments"},
		query:        q,
	}, &out)
	if err != nil {
		return Page[NutrorEnrollment]{}, resp, err
	}
	return out, resp, nil
}

// BlockEnrollment blocks student access for an enrollment
// (PUT /nutror/v1/enrollments/{id}/block).
//
// This operation affects student access and is never retried automatically.
func (s *NutrorService) BlockEnrollment(ctx context.Context, enrollmentID string) (*Response, error) {
	if err := validatePathSegment(enrollmentID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"nutror", "v1", "enrollments", enrollmentID, "block"},
		sideEffecting: true,
	}, nil)
}

// ExtendEnrollmentAccessInput is the request payload for
// PUT /nutror/v1/enrollments/{id}/extend-access.
type ExtendEnrollmentAccessInput struct {
	// ExpiredAt is the new expiration timestamp in UTC RFC 3339 format (use [FormatUTC]).
	ExpiredAt string `json:"expiredAt"`
}

// ExtendEnrollmentAccess extends the access deadline of an enrollment
// (PUT /nutror/v1/enrollments/{id}/extend-access).
//
// This operation affects student access and is never retried automatically.
func (s *NutrorService) ExtendEnrollmentAccess(ctx context.Context, enrollmentID string, in ExtendEnrollmentAccessInput) (*Response, error) {
	if err := validatePathSegment(enrollmentID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"nutror", "v1", "enrollments", enrollmentID, "extend-access"},
		body:          in,
		sideEffecting: true,
	}, nil)
}

// ReleaseEnrollmentModules unlocks all course modules for an enrollment
// (PUT /nutror/v1/enrollments/{id}/release-modules).
//
// This operation affects student access and is never retried automatically.
func (s *NutrorService) ReleaseEnrollmentModules(ctx context.Context, enrollmentID string) (*Response, error) {
	if err := validatePathSegment(enrollmentID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"nutror", "v1", "enrollments", enrollmentID, "release-modules"},
		sideEffecting: true,
	}, nil)
}

// DeleteEnrollment removes a student enrollment
// (DELETE /nutror/v1/enrollments/{id}).
//
// This operation permanently deletes enrollment access and is never retried
// automatically.
func (s *NutrorService) DeleteEnrollment(ctx context.Context, enrollmentID string) (*Response, error) {
	if err := validatePathSegment(enrollmentID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"nutror", "v1", "enrollments", enrollmentID},
		sideEffecting: true,
	}, nil)
}

// NutrorCourseCustomization describes visual customization settings of a [NutrorCourse].
type NutrorCourseCustomization struct {
	// Background is the dark/primary background image URL or color.
	Background string `json:"background"`
	// BackgroundLight is the light background image URL or color.
	BackgroundLight string `json:"backgroundLight,omitempty"`
	// ModulesDefaultImage is the default module cover image URL.
	ModulesDefaultImage string `json:"modulesDefaultImage"`
	// LessonsDefaultImage is the default lesson cover image URL.
	LessonsDefaultImage string `json:"lessonsDefaultImage"`
}

// NutrorMyEduzzAssociation links a Nutror course to a MyEduzz product/content.
type NutrorMyEduzzAssociation struct {
	// ContentID is the MyEduzz content identifier.
	ContentID string `json:"contentId"`
	// Title is the MyEduzz product title.
	Title string `json:"title"`
}

// NutrorCategory identifies the category of a [NutrorCourse].
type NutrorCategory struct {
	// ID is the category identifier.
	ID int64 `json:"id"`
	// Name is the category name.
	Name string `json:"name"`
}

// NutrorCourse is the central Nutror course type returned by ListCourses and GetCourse.
type NutrorCourse struct {
	// ID is the course identifier.
	ID int64 `json:"id"`
	// Title is the course title.
	Title string `json:"title"`
	// Description is the course description (returned by GetCourse).
	Description string `json:"description,omitempty"`
	// Hash is the course hash (returned by ListCourses).
	Hash string `json:"hash,omitempty"`
	// CreatedAt is when the course was created (returned by ListCourses).
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is when the course was last updated (returned by ListCourses).
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Published reports whether the course is published.
	Published bool `json:"published"`
	// ReplyEmail is the optional reply-to email address.
	ReplyEmail string `json:"replyEmail,omitempty"`
	// DaysAvailable is the optional access duration in days.
	DaysAvailable *int `json:"daysAvailable,omitempty"`
	// ReleaseDate is the course release date.
	ReleaseDate string `json:"releaseDate,omitempty"`
	// ProgressBar reports whether the student progress bar is shown.
	ProgressBar bool `json:"progressBar,omitempty"`
	// PixelFacebook is the optional Meta pixel identifier.
	PixelFacebook string `json:"pixelFacebook,omitempty"`
	// PixelGoogleAnalytics is the optional Google Analytics identifier.
	PixelGoogleAnalytics string `json:"pixelGoogleAnalytics,omitempty"`
	// Duration is the optional course duration.
	Duration *int `json:"duration,omitempty"`
	// CertificateProgress is the minimum progress percentage for certification.
	CertificateProgress *int `json:"certificateProgress,omitempty"`
	// CertificateEnabled reports whether certificates are enabled.
	CertificateEnabled bool `json:"certificateEnabled,omitempty"`
	// SupportExternalURL is the optional external support URL.
	SupportExternalURL string `json:"supportExternalUrl,omitempty"`
	// AllowMultipleAccess reports whether concurrent sessions are allowed.
	AllowMultipleAccess bool `json:"allowMultipleAccess,omitempty"`
	// SecretaryStatus reports whether the student secretary feature is enabled.
	SecretaryStatus bool `json:"secretaryStatus,omitempty"`
	// SecretaryURL is the optional secretary URL.
	SecretaryURL string `json:"secretaryUrl,omitempty"`
	// Customization holds course visual settings (returned by GetCourse).
	Customization *NutrorCourseCustomization `json:"customization,omitzero"`
	// MyEduzzAssociation links the course to MyEduzz (returned by ListCourses).
	MyEduzzAssociation *NutrorMyEduzzAssociation `json:"myEduzzAssociation,omitzero"`
	// Category identifies the course category (returned by ListCourses).
	Category *NutrorCategory `json:"category,omitzero"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListCourses lists all Nutror courses (GET /nutror/v1/courses).
func (s *NutrorService) ListCourses(ctx context.Context) ([]NutrorCourse, *Response, error) {
	var out []NutrorCourse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "courses"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// GetCourse returns a single Nutror course (GET /nutror/v1/courses/{courseId}).
func (s *NutrorService) GetCourse(ctx context.Context, courseID string) (NutrorCourse, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return NutrorCourse{}, nil, err
	}
	var out NutrorCourse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "courses", courseID},
	}, &out)
	if err != nil {
		return NutrorCourse{}, resp, err
	}
	return out, resp, nil
}

// UpdateNutrorCourseInput is the request payload for PUT /nutror/v1/courses/{courseId}.
type UpdateNutrorCourseInput struct {
	// Title is the course title.
	Title string `json:"title"`
	// Description is the course description.
	Description string `json:"description"`
	// AuthorID is the author identifier.
	AuthorID int64 `json:"authorId"`
	// Published sets whether the course is published.
	Published bool `json:"published"`
}

// UpdateCourse updates basic details of a Nutror course
// (PUT /nutror/v1/courses/{courseId}).
//
// This operation mutates course configuration and is never retried automatically.
func (s *NutrorService) UpdateCourse(ctx context.Context, courseID string, in UpdateNutrorCourseInput) (StatusMessage, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"nutror", "v1", "courses", courseID},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// DeleteCourse permanently deletes a Nutror course
// (DELETE /nutror/v1/courses/{courseId}).
//
// This operation permanently deletes data and is never retried automatically.
func (s *NutrorService) DeleteCourse(ctx context.Context, courseID string) (StatusMessage, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"nutror", "v1", "courses", courseID},
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// UpdateNutrorCourseAdvancedInput is the request payload for
// PUT /nutror/v1/courses/{courseId}/advanced.
type UpdateNutrorCourseAdvancedInput struct {
	// DaysAvailable is the access duration in days.
	DaysAvailable int `json:"daysAvailable"`
	// ReleaseDate is the course release date.
	ReleaseDate string `json:"releaseDate"`
	// ProgressBar enables or disables the progress bar.
	ProgressBar bool `json:"progressBar"`
	// PixelFacebook is the Meta pixel identifier.
	PixelFacebook string `json:"pixelFacebook"`
	// PixelGoogleAnalytics is the Google Analytics identifier.
	PixelGoogleAnalytics string `json:"pixelGoogleAnalytics"`
	// Duration is the course duration.
	Duration int `json:"duration"`
	// CertificateProgress is the minimum progress percentage for certification.
	CertificateProgress int `json:"certificateProgress"`
	// CertificateEnabled enables or disables certificates.
	CertificateEnabled bool `json:"certificateEnabled"`
	// SupportExternalURL is the external support link.
	SupportExternalURL string `json:"supportExternalUrl"`
	// AllowMultipleAccess allows or disallows concurrent logins.
	AllowMultipleAccess bool `json:"allowMultipleAccess"`
	// SecretaryStatus enables or disables the student secretary feature.
	SecretaryStatus bool `json:"secretaryStatus"`
	// SecretaryURL is the secretary URL.
	SecretaryURL string `json:"secretaryUrl"`
}

// UpdateCourseAdvanced updates advanced settings of a Nutror course
// (PUT /nutror/v1/courses/{courseId}/advanced).
//
// This operation mutates course configuration and is never retried automatically.
func (s *NutrorService) UpdateCourseAdvanced(ctx context.Context, courseID string, in UpdateNutrorCourseAdvancedInput) (StatusMessage, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"nutror", "v1", "courses", courseID, "advanced"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// UpdateNutrorCourseCustomizationInput is the request payload for
// PUT /nutror/v1/courses/{courseId}/customization.
type UpdateNutrorCourseCustomizationInput struct {
	// LessonsDefaultImage is the default lesson cover image URL.
	LessonsDefaultImage string `json:"lessonsDefaultImage"`
	// ModulesDefaultImage is the default module cover image URL.
	ModulesDefaultImage string `json:"modulesDefaultImage"`
	// Background is the course background image URL or color.
	Background string `json:"background"`
}

// UpdateCourseCustomization updates visual customization of a Nutror course
// (PUT /nutror/v1/courses/{courseId}/customization).
//
// This operation mutates course configuration and is never retried automatically.
func (s *NutrorService) UpdateCourseCustomization(ctx context.Context, courseID string, in UpdateNutrorCourseCustomizationInput) (StatusMessage, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"nutror", "v1", "courses", courseID, "customization"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// NutrorModule represents a module within a Nutror course.
type NutrorModule struct {
	// ID is the module identifier.
	ID int64 `json:"id"`
	// CourseID is the owning course identifier.
	CourseID string `json:"courseId"`
	// Title is the module title.
	Title string `json:"title"`
	// DaysLocked is the optional number of days before the module unlocks.
	DaysLocked *int `json:"daysLocked,omitempty"`
	// IsDraft reports whether the module is in draft mode.
	IsDraft bool `json:"isDraft"`
	// AvailableDays is the optional availability window in days.
	AvailableDays *int `json:"availableDays,omitempty"`
	// ReleaseDate is the optional release date.
	ReleaseDate string `json:"releaseDate,omitempty"`
	// Sequence is the display ordering index.
	Sequence int `json:"sequence"`
	// IsFree reports whether the module is free to preview.
	IsFree bool `json:"isFree"`
	// CreatedAt is when the module was created.
	CreatedAt string `json:"createdAt"`
	// Banner is the module banner image URL.
	Banner string `json:"banner"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListCourseModules lists all modules of a Nutror course
// (GET /nutror/v1/courses/{courseId}/modules).
func (s *NutrorService) ListCourseModules(ctx context.Context, courseID string) ([]NutrorModule, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return nil, nil, err
	}
	var out []NutrorModule
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "courses", courseID, "modules"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// GetCourseModule returns a specific module of a Nutror course
// (GET /nutror/v1/courses/{courseId}/modules/{moduleId}).
func (s *NutrorService) GetCourseModule(ctx context.Context, courseID, moduleID string) (NutrorModule, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return NutrorModule{}, nil, err
	}
	if err := validatePathSegment(moduleID); err != nil {
		return NutrorModule{}, nil, err
	}
	var out NutrorModule
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "courses", courseID, "modules", moduleID},
	}, &out)
	if err != nil {
		return NutrorModule{}, resp, err
	}
	return out, resp, nil
}

// UpdateNutrorModuleInput is the request payload for
// PUT /nutror/v1/courses/{courseId}/modules/{moduleId}.
type UpdateNutrorModuleInput struct {
	// Title is the module title.
	Title string `json:"title"`
	// DaysLocked is the number of days the module stays locked.
	DaysLocked int `json:"daysLocked"`
	// IsDraft sets whether the module is a draft.
	IsDraft bool `json:"isDraft"`
	// AvailableDays is the number of days the module remains available.
	AvailableDays int `json:"availableDays"`
	// ReleaseDate is the release date.
	ReleaseDate string `json:"releaseDate"`
	// Sequence is the display ordering index.
	Sequence int `json:"sequence"`
	// IsFree sets whether the module is free to preview.
	IsFree bool `json:"isFree"`
}

// UpdateCourseModule updates a Nutror course module
// (PUT /nutror/v1/courses/{courseId}/modules/{moduleId}).
//
// This operation mutates module settings and is never retried automatically.
func (s *NutrorService) UpdateCourseModule(ctx context.Context, courseID, moduleID string, in UpdateNutrorModuleInput) (StatusMessage, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return StatusMessage{}, nil, err
	}
	if err := validatePathSegment(moduleID); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"nutror", "v1", "courses", courseID, "modules", moduleID},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// DeleteCourseModule permanently deletes a Nutror course module
// (DELETE /nutror/v1/courses/{courseId}/modules/{moduleId}).
//
// This operation permanently deletes data and is never retried automatically.
func (s *NutrorService) DeleteCourseModule(ctx context.Context, courseID, moduleID string) (StatusMessage, *Response, error) {
	if err := validatePathSegment(courseID); err != nil {
		return StatusMessage{}, nil, err
	}
	if err := validatePathSegment(moduleID); err != nil {
		return StatusMessage{}, nil, err
	}
	var out StatusMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"nutror", "v1", "courses", courseID, "modules", moduleID},
		sideEffecting: true,
	}, &out)
	if err != nil {
		return StatusMessage{}, resp, err
	}
	return out, resp, nil
}

// NutrorLesson represents a lesson returned by GET /nutror/v1/lessons/{lessonId}.
type NutrorLesson struct {
	// ID is the lesson identifier.
	ID int64 `json:"id"`
	// Title is the lesson title.
	Title string `json:"title"`
	// ModuleID is the parent module identifier.
	ModuleID int64 `json:"moduleId"`
	// ModuleTitle is the parent module title.
	ModuleTitle string `json:"moduleTitle"`
	// CourseID is the parent course identifier.
	CourseID int64 `json:"courseId"`
	// CourseTitle is the parent course title.
	CourseTitle string `json:"courseTitle"`
	// Sequence is the optional lesson ordering index.
	Sequence *int `json:"sequence,omitempty"`
	// IsDraft reports whether the lesson is in draft mode.
	IsDraft bool `json:"isDraft"`
	// IsFree reports whether the lesson is free to preview.
	IsFree bool `json:"isFree"`
	// ReleaseDate is the optional lesson release date.
	ReleaseDate string `json:"releaseDate,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// GetLesson returns a Nutror lesson with its module and course metadata
// (GET /nutror/v1/lessons/{lessonId}).
func (s *NutrorService) GetLesson(ctx context.Context, lessonID string) (NutrorLesson, *Response, error) {
	if err := validatePathSegment(lessonID); err != nil {
		return NutrorLesson{}, nil, err
	}
	var out NutrorLesson
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "lessons", lessonID},
	}, &out)
	if err != nil {
		return NutrorLesson{}, resp, err
	}
	return out, resp, nil
}

// NutrorComment represents a lesson comment in Nutror.
type NutrorComment struct {
	// ID is the comment identifier.
	ID int64 `json:"id"`
	// Text is the comment content.
	Text string `json:"text"`
	// IsRead reports whether the comment has been marked read.
	IsRead bool `json:"isRead"`
	// IsFavorite reports whether the comment is favorited.
	IsFavorite bool `json:"isFavorite"`
	// CreatedAt is when the comment was posted.
	CreatedAt string `json:"createdAt"`
	// IsFixed reports whether the comment is pinned.
	IsFixed bool `json:"isFixed"`
	// Status is the moderation status ("approved", "rejected", "inModeration").
	Status string `json:"status"`
	// Type is the content format ("html" or "text").
	Type string `json:"type"`
	// Author is the comment author name.
	Author string `json:"author"`
	// LessonID is the lesson identifier where the comment was posted.
	LessonID int64 `json:"lessonId"`
	// IsAnswered reports whether the comment has at least one answer.
	IsAnswered bool `json:"isAnswered"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListNutrorCommentsOptions filters GET /nutror/v1/comments.
type ListNutrorCommentsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// CourseID filters by course ID.
	CourseID int64
	// LessonID filters by lesson ID.
	LessonID int64
	// Status filters by moderation status ("approved", "rejected", "inModeration").
	Status string
	// Favorite filters by favorite flag when non-nil.
	Favorite *bool
	// Answered filters by answered flag when non-nil.
	Answered *bool
	// Read filters by read flag when non-nil.
	Read *bool
	// Fixed filters by pinned flag when non-nil.
	Fixed *bool
	// Email filters by author email.
	Email string
}

// toQuery encodes opts into URL query parameters.
func (o ListNutrorCommentsOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.CourseID > 0 {
		q.Set("courseId", strconv.FormatInt(o.CourseID, 10))
	}
	if o.LessonID > 0 {
		q.Set("lessonId", strconv.FormatInt(o.LessonID, 10))
	}
	if o.Status != "" {
		q.Set("status", o.Status)
	}
	if o.Favorite != nil {
		q.Set("favorite", strconv.FormatBool(*o.Favorite))
	}
	if o.Answered != nil {
		q.Set("answered", strconv.FormatBool(*o.Answered))
	}
	if o.Read != nil {
		q.Set("read", strconv.FormatBool(*o.Read))
	}
	if o.Fixed != nil {
		q.Set("fixed", strconv.FormatBool(*o.Fixed))
	}
	if o.Email != "" {
		q.Set("email", o.Email)
	}
	return q
}

// ListComments lists Nutror lesson comments (GET /nutror/v1/comments).
func (s *NutrorService) ListComments(ctx context.Context, opts ListNutrorCommentsOptions) (Page[NutrorComment], *Response, error) {
	var out Page[NutrorComment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "comments"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[NutrorComment]{}, resp, err
	}
	return out, resp, nil
}

// GetComment returns a single Nutror comment (GET /nutror/v1/comments/{id}).
func (s *NutrorService) GetComment(ctx context.Context, id string) (NutrorComment, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return NutrorComment{}, nil, err
	}
	var out NutrorComment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "comments", id},
	}, &out)
	if err != nil {
		return NutrorComment{}, resp, err
	}
	return out, resp, nil
}

// PatchNutrorCommentInput is the request payload for PATCH /nutror/v1/comments/{id}.
// Pointer fields allow sending explicit false values without ambiguity.
type PatchNutrorCommentInput struct {
	// IsFixed sets or clears the pinned flag.
	IsFixed *bool `json:"isFixed,omitempty"`
	// IsApproved approves or rejects the comment.
	IsApproved *bool `json:"isApproved,omitempty"`
	// IsRead marks the comment read or unread.
	IsRead *bool `json:"isRead,omitempty"`
	// IsFavorite marks or unmarks the comment as favorite.
	IsFavorite *bool `json:"isFavorite,omitempty"`
}

// PatchComment updates flags on a Nutror comment (PATCH /nutror/v1/comments/{id}).
//
// This operation mutates comment moderation state and is never retried automatically.
func (s *NutrorService) PatchComment(ctx context.Context, id string, in PatchNutrorCommentInput) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPatch,
		pathSegments:  []string{"nutror", "v1", "comments", id},
		body:          in,
		sideEffecting: true,
	}, nil)
}

// DeleteComment permanently deletes a Nutror comment
// (DELETE /nutror/v1/comments/{id}).
//
// This operation permanently deletes data and is never retried automatically.
func (s *NutrorService) DeleteComment(ctx context.Context, id string) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"nutror", "v1", "comments", id},
		sideEffecting: true,
	}, nil)
}

// NutrorAnswer represents a reply to a Nutror lesson comment.
type NutrorAnswer struct {
	// ID is the answer identifier.
	ID int64 `json:"id"`
	// Text is the answer text.
	Text string `json:"text"`
	// CreatedAt is when the answer was posted.
	CreatedAt string `json:"createdAt"`
	// Status is the moderation status ("approved" or "rejected").
	Status string `json:"status"`
	// Type is the content format ("html" or "text").
	Type string `json:"type"`
	// Author is the answer author name.
	Author string `json:"author"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListCommentAnswers lists answers to a Nutror comment
// (GET /nutror/v1/comments/{id}/answers).
func (s *NutrorService) ListCommentAnswers(ctx context.Context, commentID string, opts PageOptions) (Page[NutrorAnswer], *Response, error) {
	if err := validatePathSegment(commentID); err != nil {
		return Page[NutrorAnswer]{}, nil, err
	}
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[NutrorAnswer]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"nutror", "v1", "comments", commentID, "answers"},
		query:        q,
	}, &out)
	if err != nil {
		return Page[NutrorAnswer]{}, resp, err
	}
	return out, resp, nil
}

// CreateNutrorAnswerInput is the request payload for
// POST /nutror/v1/comments/{id}/answers.
type CreateNutrorAnswerInput struct {
	// Text is the answer body text.
	Text string `json:"text"`
}

// CreateCommentAnswer posts an answer to a Nutror comment
// (POST /nutror/v1/comments/{id}/answers).
//
// This operation posts a public reply to a student and is never retried
// automatically.
func (s *NutrorService) CreateCommentAnswer(ctx context.Context, commentID string, in CreateNutrorAnswerInput) (*Response, error) {
	if err := validatePathSegment(commentID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"nutror", "v1", "comments", commentID, "answers"},
		body:          in,
		sideEffecting: true,
	}, nil)
}

// DeleteAnswer permanently deletes a Nutror comment answer
// (DELETE /nutror/v1/answers/{id}).
//
// This operation permanently deletes data and is never retried automatically.
func (s *NutrorService) DeleteAnswer(ctx context.Context, answerID string) (*Response, error) {
	if err := validatePathSegment(answerID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"nutror", "v1", "answers", answerID},
		sideEffecting: true,
	}, nil)
}
