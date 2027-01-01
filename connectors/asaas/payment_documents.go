package asaas

import (
	"context"
	"net/http"
	"strconv"
)

// PaymentDocumentType identifies the category of a document attached to a
// payment. It is a typed string so new types decode without error.
type PaymentDocumentType string

// Known [PaymentDocumentType] values accepted and returned by the Asaas API.
const (
	// PaymentDocumentTypeInvoice represents a fiscal invoice file.
	PaymentDocumentTypeInvoice PaymentDocumentType = "INVOICE"
	// PaymentDocumentTypeContract represents a contract document.
	PaymentDocumentTypeContract PaymentDocumentType = "CONTRACT"
	// PaymentDocumentTypeMedia represents a media file.
	PaymentDocumentTypeMedia PaymentDocumentType = "MEDIA"
	// PaymentDocumentTypeDocument represents a general document.
	PaymentDocumentTypeDocument PaymentDocumentType = "DOCUMENT"
	// PaymentDocumentTypeSpreadsheet represents a spreadsheet file.
	PaymentDocumentTypeSpreadsheet PaymentDocumentType = "SPREADSHEET"
	// PaymentDocumentTypeProgram represents a program file.
	PaymentDocumentTypeProgram PaymentDocumentType = "PROGRAM"
	// PaymentDocumentTypeOther represents any other document category.
	PaymentDocumentTypeOther PaymentDocumentType = "OTHER"
)

// PaymentDocumentFile holds stored file metadata for a [PaymentDocument].
type PaymentDocumentFile struct {
	// PublicID is the public file token in Asaas.
	PublicID string `json:"publicId"`
	// OriginalName is the uploaded original filename.
	OriginalName string `json:"originalName"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
	// Extension is the file extension without a leading dot.
	Extension string `json:"extension"`
	// PreviewURL is the URL to preview the file.
	PreviewURL string `json:"previewUrl"`
	// DownloadURL is the URL to download the file.
	DownloadURL string `json:"downloadUrl"`
}

// PaymentDocument represents a document attached to an Asaas payment.
type PaymentDocument struct {
	// Object is the Asaas resource type ("paymentDocument").
	Object string `json:"object"`
	// ID is the unique document identifier.
	ID string `json:"id"`
	// Name is the display name of the document.
	Name string `json:"name"`
	// Type is the document category.
	Type PaymentDocumentType `json:"type"`
	// AvailableAfterPayment reports whether the file is released only after payment.
	AvailableAfterPayment bool `json:"availableAfterPayment"`
	// File holds metadata and links for the uploaded file.
	File *PaymentDocumentFile `json:"file"`
	// Deleted reports whether the document was removed.
	Deleted bool `json:"deleted"`
}

// resourceID implements [hasResourceID] so 2xx responses missing an id return
// [*ResponseDecodeError].
func (d *PaymentDocument) resourceID() string { return d.ID }

// PaymentDocumentUpload holds the multipart form fields and file for uploading
// a document to a payment (POST /v3/payments/{id}/documents).
type PaymentDocumentUpload struct {
	// AvailableAfterPayment restricts customer access until the payment is settled.
	AvailableAfterPayment bool
	// Type is the document category (required).
	Type PaymentDocumentType
	// File is the streaming file source to upload (required).
	File UploadFile
}

// PaymentDocumentUpdate holds the fields to update on a payment document
// (PUT /v3/payments/{id}/documents/{documentId}).
type PaymentDocumentUpdate struct {
	// AvailableAfterPayment updates whether the file is released only after payment.
	AvailableAfterPayment bool `json:"availableAfterPayment"`
	// Type updates the document category.
	Type PaymentDocumentType `json:"type"`
}

// PaymentDocumentDeleteResult holds the confirmation returned when deleting a
// payment document.
type PaymentDocumentDeleteResult struct {
	// ID is the unique identifier of the deleted document.
	ID string `json:"id"`
	// Deleted reports whether the document was removed.
	Deleted bool `json:"deleted"`
}

// ListDocuments retrieves all documents attached to payment id
// (GET /v3/payments/{id}/documents).
func (s *PaymentsService) ListDocuments(ctx context.Context, id string) (Page[PaymentDocument], *Response, error) {
	var out Page[PaymentDocument]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "documents"},
	}, &out)
	if err != nil {
		return Page[PaymentDocument]{}, resp, err
	}
	return out, resp, nil
}

// UploadDocument streams a document file as multipart/form-data and attaches
// it to payment id (POST /v3/payments/{id}/documents). It is never retried
// automatically.
func (s *PaymentsService) UploadDocument(ctx context.Context, id string, in PaymentDocumentUpload) (PaymentDocument, *Response, error) {
	file := in.File
	if file.FieldName == "" {
		file.FieldName = "file"
	}
	form := uploadForm{
		fields: []uploadField{
			{name: "availableAfterPayment", value: strconv.FormatBool(in.AvailableAfterPayment)},
			{name: "type", value: string(in.Type)},
		},
		files: []UploadFile{file},
	}
	var out PaymentDocument
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", id, "documents"},
	}, form, &out)
	if err != nil {
		return PaymentDocument{}, resp, err
	}
	return out, resp, nil
}

// GetDocument retrieves a single document attached to payment id
// (GET /v3/payments/{id}/documents/{documentId}).
func (s *PaymentsService) GetDocument(ctx context.Context, id, documentID string) (PaymentDocument, *Response, error) {
	var out PaymentDocument
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "documents", documentID},
	}, &out)
	if err != nil {
		return PaymentDocument{}, resp, err
	}
	return out, resp, nil
}

// UpdateDocument updates metadata settings on a payment document
// (PUT /v3/payments/{id}/documents/{documentId}). It is never retried
// automatically.
func (s *PaymentsService) UpdateDocument(ctx context.Context, id, documentID string, in PaymentDocumentUpdate) (PaymentDocument, *Response, error) {
	var out PaymentDocument
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"payments", id, "documents", documentID},
		body:         in,
	}, &out)
	if err != nil {
		return PaymentDocument{}, resp, err
	}
	return out, resp, nil
}

// DeleteDocument removes a document attached to payment id
// (DELETE /v3/payments/{id}/documents/{documentId}). It is never retried
// automatically.
func (s *PaymentsService) DeleteDocument(ctx context.Context, id, documentID string) (PaymentDocumentDeleteResult, *Response, error) {
	var out PaymentDocumentDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"payments", id, "documents", documentID},
	}, &out)
	if err != nil {
		return PaymentDocumentDeleteResult{}, resp, err
	}
	return out, resp, nil
}
