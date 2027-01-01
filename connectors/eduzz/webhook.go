package eduzz

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// DefaultWebhookHeader is the HTTP header carrying the Eduzz webhook HMAC-SHA256
// hexadecimal signature.
const DefaultWebhookHeader = "x-signature"

// DefaultMaxWebhookBytes is the default maximum webhook payload size (1 MiB).
const DefaultMaxWebhookBytes int64 = 1 << 20

// ErrInvalidSignature is returned by [VerifyWebhook], [ParseWebhook], and
// [ParseWebhookRequest] when the x-signature header is missing, malformed, or
// does not match the payload HMAC-SHA256 digest.
var ErrInvalidSignature = errors.New("eduzz: invalid webhook signature")

// ErrWebhookPayloadTooLarge is returned when a webhook payload exceeds the
// configured byte limit.
var ErrWebhookPayloadTooLarge = errors.New("eduzz: webhook payload too large")

// WebhookEventType identifies an Eduzz webhook event name. Unknown event names
// are preserved as string values so future Eduzz events decode without error.
type WebhookEventType string

// Known Eduzz webhook events (ping plus all 69 documented events across
// MyEduzz, Sun, Nutror, Alpaclass, Blinket, and SafeVideo).
const (
	// WebhookEventPing is the verification event sent when creating or testing a webhook URL.
	WebhookEventPing WebhookEventType = "ping"

	// MyEduzz webhook events (18).
	WebhookEventMyEduzzCommissionProcessed           WebhookEventType = "myeduzz.commission_processed"
	WebhookEventMyEduzzContractBankslipAttempted     WebhookEventType = "myeduzz.contract_bankslip_attempted"
	WebhookEventMyEduzzContractCardAttempted         WebhookEventType = "myeduzz.contract_card_attempted"
	WebhookEventMyEduzzContractCreated               WebhookEventType = "myeduzz.contract_created"
	WebhookEventMyEduzzContractEduzzBalanceAttempted WebhookEventType = "myeduzz.contract_eduzz_balance_attempted"
	WebhookEventMyEduzzContractPixAttempted          WebhookEventType = "myeduzz.contract_pix_attempted"
	WebhookEventMyEduzzContractUpdated               WebhookEventType = "myeduzz.contract_updated"
	WebhookEventMyEduzzInvoiceCanceled               WebhookEventType = "myeduzz.invoice_canceled"
	WebhookEventMyEduzzInvoiceChargeback             WebhookEventType = "myeduzz.invoice_chargeback"
	WebhookEventMyEduzzInvoiceExpired                WebhookEventType = "myeduzz.invoice_expired"
	WebhookEventMyEduzzInvoiceNegotiated             WebhookEventType = "myeduzz.invoice_negotiated"
	WebhookEventMyEduzzInvoiceOpened                 WebhookEventType = "myeduzz.invoice_opened"
	WebhookEventMyEduzzInvoicePaid                   WebhookEventType = "myeduzz.invoice_paid"
	WebhookEventMyEduzzInvoiceRecovering             WebhookEventType = "myeduzz.invoice_recovering"
	WebhookEventMyEduzzInvoiceRefunded               WebhookEventType = "myeduzz.invoice_refunded"
	WebhookEventMyEduzzInvoiceScheduled              WebhookEventType = "myeduzz.invoice_scheduled"
	WebhookEventMyEduzzInvoiceWaitingPayment         WebhookEventType = "myeduzz.invoice_waiting_payment"
	WebhookEventMyEduzzInvoiceWaitingRefund          WebhookEventType = "myeduzz.invoice_waiting_refund"

	// Checkout Sun webhook events (1).
	WebhookEventSunCartAbandonment WebhookEventType = "sun.cart_abandonment"

	// Nutror webhook events (17).
	WebhookEventNutrorCertificateGenerated WebhookEventType = "nutror.certificate_generated"
	WebhookEventNutrorCertificateViewed    WebhookEventType = "nutror.certificate_viewed"
	WebhookEventNutrorCommentCreated       WebhookEventType = "nutror.comment_created"
	WebhookEventNutrorCommentDeleted       WebhookEventType = "nutror.comment_deleted"
	WebhookEventNutrorCommentReplied       WebhookEventType = "nutror.comment_replied"
	WebhookEventNutrorCommunityViewed      WebhookEventType = "nutror.community_viewed"
	WebhookEventNutrorCourseCompleted      WebhookEventType = "nutror.course_completed"
	WebhookEventNutrorEnrollmentCreated    WebhookEventType = "nutror.enrollment_created"
	WebhookEventNutrorFileDownloaded       WebhookEventType = "nutror.file_downloaded"
	WebhookEventNutrorInactiveStudent      WebhookEventType = "nutror.inactive_student"
	WebhookEventNutrorLearnerHelp          WebhookEventType = "nutror.learner_help"
	WebhookEventNutrorLessonRated          WebhookEventType = "nutror.lesson_rated"
	WebhookEventNutrorLessonSaved          WebhookEventType = "nutror.lesson_saved"
	WebhookEventNutrorLessonStarted        WebhookEventType = "nutror.lesson_started"
	WebhookEventNutrorLessonWatched        WebhookEventType = "nutror.lesson_watched"
	WebhookEventNutrorModuleCompleted      WebhookEventType = "nutror.module_completed"
	WebhookEventNutrorNotationCreated      WebhookEventType = "nutror.notation_created"

	// Alpaclass webhook events (17).
	WebhookEventAlpaclassCertificateImportFailed         WebhookEventType = "alpaclass.certificate_import_failed"
	WebhookEventAlpaclassStudentCertificateAccessed      WebhookEventType = "alpaclass.student_certificate_accessed"
	WebhookEventAlpaclassStudentCommentCreated           WebhookEventType = "alpaclass.student_comment_created"
	WebhookEventAlpaclassStudentCourseFinished           WebhookEventType = "alpaclass.student_course_finished"
	WebhookEventAlpaclassStudentCourseLastSeen           WebhookEventType = "alpaclass.student_course_last_seen"
	WebhookEventAlpaclassStudentCourseUnfinished         WebhookEventType = "alpaclass.student_course_unfinished"
	WebhookEventAlpaclassStudentCreated                  WebhookEventType = "alpaclass.student_created"
	WebhookEventAlpaclassStudentEmailUpdated             WebhookEventType = "alpaclass.student_email_updated"
	WebhookEventAlpaclassStudentLessonFinished           WebhookEventType = "alpaclass.student_lesson_finished"
	WebhookEventAlpaclassStudentLessonLastSeen           WebhookEventType = "alpaclass.student_lesson_last_seen"
	WebhookEventAlpaclassStudentLessonMarkedAsFavorite   WebhookEventType = "alpaclass.student_lesson_marked_as_favorite"
	WebhookEventAlpaclassStudentLessonUnfinished         WebhookEventType = "alpaclass.student_lesson_unfinished"
	WebhookEventAlpaclassStudentLessonUnmarkedAsFavorite WebhookEventType = "alpaclass.student_lesson_unmarked_as_favorite"
	WebhookEventAlpaclassStudentModuleFinished           WebhookEventType = "alpaclass.student_module_finished"
	WebhookEventAlpaclassStudentModuleUnfinished         WebhookEventType = "alpaclass.student_module_unfinished"
	WebhookEventAlpaclassStudentNPSAnswered              WebhookEventType = "alpaclass.student_nps_answered"
	WebhookEventAlpaclassStudentWhatsAppStatusUpdated    WebhookEventType = "alpaclass.student_whatsapp_status_updated"

	// Blinket webhook events (8).
	WebhookEventBlinketAttendanceAdded      WebhookEventType = "blinket.attendance_added"
	WebhookEventBlinketAttendanceAssigned   WebhookEventType = "blinket.attendance_assigned"
	WebhookEventBlinketAttendanceCanceled   WebhookEventType = "blinket.attendance_canceled"
	WebhookEventBlinketAttendanceCheckin    WebhookEventType = "blinket.attendance_checkin"
	WebhookEventBlinketAttendanceEdited     WebhookEventType = "blinket.attendance_edited"
	WebhookEventBlinketAttendancesPrinted   WebhookEventType = "blinket.attendances_printed"
	WebhookEventBlinketAttendanceTagChanged WebhookEventType = "blinket.attendance_tag_changed"
	WebhookEventBlinketTicketEdited         WebhookEventType = "blinket.ticket_edited"

	// SafeVideo webhook events (8).
	WebhookEventSafeVideoEncoderError    WebhookEventType = "safevideo.encoder_error"
	WebhookEventSafeVideoEncoderFinished WebhookEventType = "safevideo.encoder_finished"
	WebhookEventSafeVideoEncoderStarted  WebhookEventType = "safevideo.encoder_started"
	WebhookEventSafeVideoEncoderWaiting  WebhookEventType = "safevideo.encoder_waiting"
	WebhookEventSafeVideoUploadCanceled  WebhookEventType = "safevideo.upload_canceled"
	WebhookEventSafeVideoUploadError     WebhookEventType = "safevideo.upload_error"
	WebhookEventSafeVideoUploadFinished  WebhookEventType = "safevideo.upload_finished"
	WebhookEventSafeVideoUploadStarted   WebhookEventType = "safevideo.upload_started"
)

// KnownWebhookEvents returns a slice containing all 70 documented Eduzz webhook
// event types (ping plus 69 domain events).
func KnownWebhookEvents() []WebhookEventType {
	return []WebhookEventType{
		WebhookEventPing,
		WebhookEventMyEduzzCommissionProcessed,
		WebhookEventMyEduzzContractBankslipAttempted,
		WebhookEventMyEduzzContractCardAttempted,
		WebhookEventMyEduzzContractCreated,
		WebhookEventMyEduzzContractEduzzBalanceAttempted,
		WebhookEventMyEduzzContractPixAttempted,
		WebhookEventMyEduzzContractUpdated,
		WebhookEventMyEduzzInvoiceCanceled,
		WebhookEventMyEduzzInvoiceChargeback,
		WebhookEventMyEduzzInvoiceExpired,
		WebhookEventMyEduzzInvoiceNegotiated,
		WebhookEventMyEduzzInvoiceOpened,
		WebhookEventMyEduzzInvoicePaid,
		WebhookEventMyEduzzInvoiceRecovering,
		WebhookEventMyEduzzInvoiceRefunded,
		WebhookEventMyEduzzInvoiceScheduled,
		WebhookEventMyEduzzInvoiceWaitingPayment,
		WebhookEventMyEduzzInvoiceWaitingRefund,
		WebhookEventSunCartAbandonment,
		WebhookEventNutrorCertificateGenerated,
		WebhookEventNutrorCertificateViewed,
		WebhookEventNutrorCommentCreated,
		WebhookEventNutrorCommentDeleted,
		WebhookEventNutrorCommentReplied,
		WebhookEventNutrorCommunityViewed,
		WebhookEventNutrorCourseCompleted,
		WebhookEventNutrorEnrollmentCreated,
		WebhookEventNutrorFileDownloaded,
		WebhookEventNutrorInactiveStudent,
		WebhookEventNutrorLearnerHelp,
		WebhookEventNutrorLessonRated,
		WebhookEventNutrorLessonSaved,
		WebhookEventNutrorLessonStarted,
		WebhookEventNutrorLessonWatched,
		WebhookEventNutrorModuleCompleted,
		WebhookEventNutrorNotationCreated,
		WebhookEventAlpaclassCertificateImportFailed,
		WebhookEventAlpaclassStudentCertificateAccessed,
		WebhookEventAlpaclassStudentCommentCreated,
		WebhookEventAlpaclassStudentCourseFinished,
		WebhookEventAlpaclassStudentCourseLastSeen,
		WebhookEventAlpaclassStudentCourseUnfinished,
		WebhookEventAlpaclassStudentCreated,
		WebhookEventAlpaclassStudentEmailUpdated,
		WebhookEventAlpaclassStudentLessonFinished,
		WebhookEventAlpaclassStudentLessonLastSeen,
		WebhookEventAlpaclassStudentLessonMarkedAsFavorite,
		WebhookEventAlpaclassStudentLessonUnfinished,
		WebhookEventAlpaclassStudentLessonUnmarkedAsFavorite,
		WebhookEventAlpaclassStudentModuleFinished,
		WebhookEventAlpaclassStudentModuleUnfinished,
		WebhookEventAlpaclassStudentNPSAnswered,
		WebhookEventAlpaclassStudentWhatsAppStatusUpdated,
		WebhookEventBlinketAttendanceAdded,
		WebhookEventBlinketAttendanceAssigned,
		WebhookEventBlinketAttendanceCanceled,
		WebhookEventBlinketAttendanceCheckin,
		WebhookEventBlinketAttendanceEdited,
		WebhookEventBlinketAttendancesPrinted,
		WebhookEventBlinketAttendanceTagChanged,
		WebhookEventBlinketTicketEdited,
		WebhookEventSafeVideoEncoderError,
		WebhookEventSafeVideoEncoderFinished,
		WebhookEventSafeVideoEncoderStarted,
		WebhookEventSafeVideoEncoderWaiting,
		WebhookEventSafeVideoUploadCanceled,
		WebhookEventSafeVideoUploadError,
		WebhookEventSafeVideoUploadFinished,
		WebhookEventSafeVideoUploadStarted,
	}
}

// WebhookEvent represents a verified webhook delivery from Eduzz. Use [ID] to
// deduplicate redeliveries.
type WebhookEvent struct {
	// ID is the unique event delivery identifier suitable for deduplication.
	ID string `json:"id"`
	// Event is the Eduzz event name (for example, "myeduzz.invoice_paid" or "ping").
	Event WebhookEventType `json:"event"`
	// Data holds the raw JSON event payload.
	Data json.RawMessage `json:"data"`
	// SentDate is the UTC timestamp when Eduzz sent the event.
	SentDate string `json:"sentDate"`
	// Extra preserves unknown JSON fields returned in the webhook envelope.
	Extra map[string]json.RawMessage `json:"-"`
}

// WebhookPingData models the payload of a "ping" verification webhook.
type WebhookPingData struct {
	// Message is typically "ping".
	Message string `json:"message"`
}

// WebhookMyEduzzProducer models the producer object in MyEduzz webhook
// payloads. OriginSecret is wrapped in [Secret] so it never leaks in logs or
// JSON output; it must not be used as proof of webhook authenticity (always
// verify the x-signature header with [VerifyWebhook]).
type WebhookMyEduzzProducer struct {
	// ID is the producer Eduzz identifier.
	ID string `json:"id,omitempty"`
	// Name is the producer name.
	Name string `json:"name,omitempty"`
	// Email is the producer email.
	Email string `json:"email,omitempty"`
	// OriginSecret is a legacy compatibility token inside MyEduzz payloads.
	// It is NOT proof of webhook authenticity; use x-signature verification.
	OriginSecret Secret `json:"originSecret,omitzero"`
	// Extra preserves unknown JSON fields returned in the webhook producer object.
	Extra map[string]json.RawMessage `json:"-"`
}

// WebhookMyEduzzData models the common fields of MyEduzz webhook event data.
type WebhookMyEduzzData struct {
	// ID is the invoice, contract, or commission identifier.
	ID string `json:"id,omitempty"`
	// Status is the current resource status.
	Status string `json:"status,omitempty"`
	// Producer holds the producer info including legacy OriginSecret (wrapped in Secret).
	Producer *WebhookMyEduzzProducer `json:"producer,omitzero"`
	// Extra preserves unknown JSON fields returned in MyEduzz webhook data.
	Extra map[string]json.RawMessage `json:"-"`
}

// DecodePing decodes [WebhookEvent.Data] as a [WebhookPingData].
func (e WebhookEvent) DecodePing() (WebhookPingData, error) {
	var data WebhookPingData
	if err := decodeJSON(bytes.NewReader(e.Data), &data); err != nil {
		return WebhookPingData{}, fmt.Errorf("eduzz: decode ping webhook data: %w", err)
	}
	return data, nil
}

// DecodeMyEduzz decodes [WebhookEvent.Data] as a [WebhookMyEduzzData].
func (e WebhookEvent) DecodeMyEduzz() (WebhookMyEduzzData, error) {
	var data WebhookMyEduzzData
	if err := decodeJSON(bytes.NewReader(e.Data), &data); err != nil {
		return WebhookMyEduzzData{}, fmt.Errorf("eduzz: decode myeduzz webhook data: %w", err)
	}
	return data, nil
}

// webhookConfig holds optional settings for [VerifyWebhook], [ParseWebhook],
// and [ParseWebhookRequest].
type webhookConfig struct {
	// headerName is the HTTP header containing the hex HMAC-SHA256 signature.
	headerName string
	// maxBytes caps the maximum accepted payload size in bytes.
	maxBytes int64
}

// WebhookOption configures [VerifyWebhook], [ParseWebhook], and
// [ParseWebhookRequest].
type WebhookOption func(*webhookConfig)

// WithWebhookHeader overrides the HTTP header name inspected for the webhook
// signature (default [DefaultWebhookHeader], "x-signature").
func WithWebhookHeader(name string) WebhookOption {
	return func(c *webhookConfig) {
		if strings.TrimSpace(name) != "" {
			c.headerName = name
		}
	}
}

// WithWebhookMaxBytes overrides the maximum webhook payload size in bytes
// (default [DefaultMaxWebhookBytes], 1 MiB). Non-positive values are ignored.
func WithWebhookMaxBytes(n int64) WebhookOption {
	return func(c *webhookConfig) {
		if n > 0 {
			c.maxBytes = n
		}
	}
}

// resolveWebhookConfig applies opts to the default webhook verification config.
func resolveWebhookConfig(opts []WebhookOption) webhookConfig {
	cfg := webhookConfig{
		headerName: DefaultWebhookHeader,
		maxBytes:   DefaultMaxWebhookBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// VerifyWebhook validates the hexadecimal HMAC-SHA256 signature in the
// x-signature header over the raw payload bytes using constant-time comparison.
// Eduzz signs the raw body directly without a prefix or timestamp header.
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error {
	cfg := resolveWebhookConfig(opts)
	if int64(len(payload)) > cfg.maxBytes {
		return ErrWebhookPayloadTooLarge
	}
	if secret.IsZero() {
		return fmt.Errorf("%w: empty secret", ErrInvalidSignature)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidSignature)
	}

	rawSig := strings.TrimSpace(header.Get(cfg.headerName))
	if rawSig == "" {
		return fmt.Errorf("%w: missing signature header", ErrInvalidSignature)
	}

	candidate, err := hex.DecodeString(rawSig)
	if err != nil || len(candidate) != sha256.Size {
		return fmt.Errorf("%w: malformed hex hmac-sha256 signature", ErrInvalidSignature)
	}

	expected := computeWebhookMAC(payload, secret)
	if !hmac.Equal(candidate, expected) {
		return ErrInvalidSignature
	}
	return nil
}

// ParseWebhook verifies the webhook signature using [VerifyWebhook] and decodes
// payload into a [WebhookEvent].
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if err := VerifyWebhook(payload, header, secret, opts...); err != nil {
		return WebhookEvent{}, err
	}
	var ev WebhookEvent
	if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("eduzz: decode webhook event: %w", err)
	}
	return ev, nil
}

// ParseWebhookRequest reads the bounded body of r, verifies its x-signature
// header using [VerifyWebhook], and decodes the [WebhookEvent].
func ParseWebhookRequest(r *http.Request, secret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if r == nil || r.Body == nil {
		return WebhookEvent{}, fmt.Errorf("%w: missing request body", ErrInvalidSignature)
	}
	cfg := resolveWebhookConfig(opts)
	data, err := io.ReadAll(io.LimitReader(r.Body, cfg.maxBytes+1))
	if err != nil {
		return WebhookEvent{}, fmt.Errorf("eduzz: read webhook body: %w", err)
	}
	if int64(len(data)) > cfg.maxBytes {
		return WebhookEvent{}, ErrWebhookPayloadTooLarge
	}
	return ParseWebhook(data, r.Header, secret, opts...)
}

// computeWebhookMAC computes the raw HMAC-SHA256 digest of payload with secret.
func computeWebhookMAC(payload []byte, secret Secret) []byte {
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}
