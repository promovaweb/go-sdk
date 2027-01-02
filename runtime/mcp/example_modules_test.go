package sdkmcp_test

import (
	"fmt"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// ExampleToolCall_RequiredString demonstrates typed argument reading with
// clear invalid_arguments errors.
func ExampleToolCall_RequiredString() {
	call := sdkmcp.ToolCall{
		Arguments: map[string]any{
			"customer_id": "  cus_123  ",
			"due_date":    "2027-02-15",
		},
	}
	customerID, err := call.RequiredString("customer_id")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	dueDate, err := call.RequiredDate("due_date")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(customerID, dueDate.Format("2006-01-02"))
	// Output:
	// cus_123 2027-02-15
}

// ExampleFormatPreviewChanges demonstrates formatting only changed fields
// alongside unchanged field names for confirmation previews.
func ExampleFormatPreviewChanges() {
	changed, unchanged := sdkmcp.FormatPreviewChanges([]sdkmcp.PreviewChange{
		{Field: "Billing", Before: "PIX", After: "PIX"},
		{Field: "Due date", Before: "2027-02-10", After: "2027-02-20"},
	})
	fmt.Println("Changed:", changed)
	fmt.Println("Unchanged:", unchanged)
	// Output:
	// Changed: [Due date: 2027-02-10 -> 2027-02-20]
	// Unchanged: [Billing]
}

// ExampleValidatePublicHTTPSURL demonstrates validating an external webhook
// destination against internal or disguised hosts.
func ExampleValidatePublicHTTPSURL() {
	okURL, err := sdkmcp.ValidatePublicHTTPSURL("webhook_url", "https://hooks.example.com/events")
	fmt.Println(okURL, err == nil)
	_, err = sdkmcp.ValidatePublicHTTPSURL("webhook_url", "https://127.1/secret")
	fmt.Println(err != nil)
	// Output:
	// https://hooks.example.com/events true
	// true
}
