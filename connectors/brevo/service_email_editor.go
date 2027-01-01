package brevo

import (
	"context"
	"errors"
	"net/http"
	"strconv"
)

// EmailEditorService provides operations for Brevo email editor templates and previews.
type EmailEditorService struct {
	// client is the parent Brevo API client.
	client *Client
}

// ConvertHTML executes POST /smtp/template/convert-html: Convert HTML into a drag-and-drop design.
func (s *EmailEditorService) ConvertHTML(ctx context.Context, req EditorConvertHTMLParams) (EditorConvertHTMLResult, *Response, error) {
	var zero EditorConvertHTMLResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smtp", "template", "convert-html"},
		body:         req,
	}
	var out EditorConvertHTMLResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateTemplate executes POST /smtp/template/user-templates: Create a drag-and-drop email template.
func (s *EmailEditorService) CreateTemplate(ctx context.Context, req EditorCreateTemplateParams) (EditorCreateTemplateResult, *Response, error) {
	var zero EditorCreateTemplateResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smtp", "template", "user-templates"},
		body:         req,
	}
	var out EditorCreateTemplateResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateTemplate executes PUT /smtp/template/user-templates/{templateId}: Update a drag-and-drop email template.
func (s *EmailEditorService) UpdateTemplate(ctx context.Context, templateID int64, req EditorUpdateTemplateParams) (EditorCreateTemplateResult, *Response, error) {
	var zero EditorCreateTemplateResult
	if templateID <= 0 {
		return zero, nil, errors.New("brevo: templateId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"smtp", "template", "user-templates", strconv.FormatInt(templateID, 10)},
		body:         req,
	}
	var out EditorCreateTemplateResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
