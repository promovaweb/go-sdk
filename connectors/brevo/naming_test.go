package brevo_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestPublicAPINamingConventions inspects all non-test Go source files in
// package brevo with go/ast and rejects:
//   - any exported identifier longer than 50 characters;
//   - broken acronyms (such as Apikey, Ssotoken, Doirequest, Idresponse,
//     Smstemplates, McpKey, Whatsapp, Crm, Smtp, Sms, Url, Uuid, Html, etc.);
//   - any exported method starting with Post, Put, or Patch;
//   - any parameter named iD;
//   - any repeated consecutive words in exported identifiers (ParamsParams,
//     ResultResult, ItemItem, etc.);
//   - any service method whose name repeats its own service name;
//   - any service method using a parameter or return type owned by a different
//     service (outside the documented shared-types allowlist);
//   - any exported type doc comment that only repeats the type name or appears
//     truncated mid-sentence.
func TestPublicAPINamingConventions(t *testing.T) {
	t.Parallel()

	const maxIdentLen = 50
	brokenAcronymRe := regexp.MustCompile(
		`(Apikey|Ssotoken|Doirequest|Idresponse|Smstemplates|Mcpkey|McpKey|Whatsapp|Crm|Smtp|Sms|Doi|Sso|Url|Uuid|Html|Csv|Pdf|Dns|Otp)(?:[A-Z0-9]|$)` +
			`|(?:^|[a-z0-9])(Id)(?:[A-Z0-9]|$)`,
	)
	badMethodPrefixRe := regexp.MustCompile(`^(Post|Put|Patch)[A-Z]`)

	// sharedTypesAllowlist lists genuinely shared value objects and OpenAPI
	// shared schemas permitted across multiple services, with justification.
	sharedTypesAllowlist := map[string]string{
		"Response":                   "Common HTTP response metadata returned by all services.",
		"ContactIdentifier":          "Typed contact key used by contact endpoints.",
		"UploadFile":                 "Common streaming multipart upload descriptor.",
		"DownloadOptions":            "Common streaming download options.",
		"WaitOption":                 "Polling option for ProcessesService.Wait.",
		"IDResult":                   "Generic numeric ID response ({id: int64}).",
		"StringIDResult":             "Generic string ID response ({id: string}).",
		"ProcessIDResult":            "Generic asynchronous process ID response ({processId: int64}).",
		"MessageIDResult":            "Generic message ID response ({messageId: string}).",
		"MessageResult":              "Generic status message response ({message: string}).",
		"EmailAddress":               "Shared email+name value object.",
		"EmailAddressResult":         "Shared email+name response value object.",
		"EmailRecipient":             "Shared transactional email recipient value object.",
		"EmailSender":                "Shared email sender value object.",
		"EmailSenderResult":          "Shared email sender response value object.",
		"EmailAttachment":            "Shared email attachment value object.",
		"CRMAttribute":               "Shared CRM attribute definition returned by Companies and Deals.",
		"KeyValue":                   "Shared key-value pair response object.",
		"KeyValueParams":             "Shared key-value pair request object.",
		"WebhookAuth":                "Shared webhook auth response object.",
		"WebhookAuthParams":          "Shared webhook auth request object.",
		"SendReportParams":           "Shared OpenAPI $ref sendReport schema used by EmailCampaigns and SMSCampaigns.",
		"SendTestEmailParams":        "Shared OpenAPI $ref sendTestEmail schema used by EmailCampaigns and TransactionalEmails.",
		"UpdateCampaignStatusParams": "Shared OpenAPI $ref updateCampaignStatus schema used by EmailCampaigns and SMSCampaigns.",
	}

	// serviceForbiddenMethodWords maps each service receiver name to words
	// derived from the service name that should not be repeated in its methods.
	serviceForbiddenMethodWords := map[string][]string{
		"AutomationService":     {"Automation"},
		"BrandingService":       {"Brand", "Branding"},
		"ConsentGroupsService":  {"ConsentGroup"},
		"CouponsService":        {"Coupon"},
		"InboundParsingService": {"Inbound"},
		"ProgramService":        {"LoyaltyProgram", "Program"},
		"RewardService":         {"Reward"},
		"TierService":           {"Tier"},
		"WalletService":         {"Wallet"},
	}

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	var violations []string
	checkIdent := func(kind, name string) {
		if !ast.IsExported(name) {
			return
		}
		if len(name) > maxIdentLen {
			violations = append(violations, fmt.Sprintf("%s %s exceeds %d chars (%d)", kind, name, maxIdentLen, len(name)))
		}
		if m := brokenAcronymRe.FindString(name); m != "" {
			violations = append(violations, fmt.Sprintf("%s %s has broken acronym %q", kind, name, m))
		}
		words := splitPascalWords(name)
		for i := 1; i < len(words); i++ {
			if strings.EqualFold(words[i-1], words[i]) && !strings.EqualFold(words[i], "List") {
				violations = append(violations, fmt.Sprintf("%s %s repeats word %q consecutively", kind, name, words[i]))
			}
		}
	}

	// typeOwners tracks which service(s) use each exported package type in
	// their method parameter or return signatures.
	typeOwners := make(map[string]map[string]bool)
	extractLocalType := func(expr ast.Expr) string {
		for {
			switch t := expr.(type) {
			case *ast.StarExpr:
				expr = t.X
			case *ast.ArrayType:
				expr = t.Elt
			case *ast.Ident:
				if ast.IsExported(t.Name) {
					return t.Name
				}
				return ""
			default:
				return ""
			}
		}
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(fset, entry.Name(), nil, parser.ParseComments)
		if parseErr != nil {
			t.Fatalf("ParseFile(%s): %v", entry.Name(), parseErr)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				checkIdent("func/method", d.Name.Name)
				var recvName string
				if d.Recv != nil && len(d.Recv.List) > 0 {
					recvName = extractLocalType(d.Recv.List[0].Type)
				}
				if recvName != "" && ast.IsExported(d.Name.Name) {
					if badMethodPrefixRe.MatchString(d.Name.Name) {
						violations = append(violations, fmt.Sprintf("method %s.%s starts with HTTP verb Post/Put/Patch", recvName, d.Name.Name))
					}
					for _, forbidden := range serviceForbiddenMethodWords[recvName] {
						if strings.Contains(d.Name.Name, forbidden) {
							violations = append(violations, fmt.Sprintf("method %s.%s repeats service name %q", recvName, d.Name.Name, forbidden))
						}
					}
					if strings.HasSuffix(recvName, "Service") {
						if d.Type.Params != nil {
							for _, p := range d.Type.Params.List {
								if tn := extractLocalType(p.Type); tn != "" {
									if typeOwners[tn] == nil {
										typeOwners[tn] = make(map[string]bool)
									}
									typeOwners[tn][recvName] = true
								}
							}
						}
						if d.Type.Results != nil {
							for _, r := range d.Type.Results.List {
								if tn := extractLocalType(r.Type); tn != "" {
									if typeOwners[tn] == nil {
										typeOwners[tn] = make(map[string]bool)
									}
									typeOwners[tn][recvName] = true
								}
							}
						}
					}
				}
				if d.Type.Params != nil {
					for _, p := range d.Type.Params.List {
						for _, pn := range p.Names {
							if pn.Name == "iD" {
								violations = append(violations, fmt.Sprintf("func %s has parameter named iD", d.Name.Name))
							}
						}
					}
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						checkIdent("type", s.Name.Name)
						if ast.IsExported(s.Name.Name) {
							if last := s.Name.Name[len(s.Name.Name)-1]; last >= '0' && last <= '9' {
								violations = append(violations, fmt.Sprintf("type %s ends with a digit", s.Name.Name))
							}
							if strings.HasPrefix(s.Name.Name, "Get") && len(s.Name.Name) > 3 && s.Name.Name[3] >= 'A' && s.Name.Name[3] <= 'Z' {
								violations = append(violations, fmt.Sprintf("type %s starts with verb Get", s.Name.Name))
							}
							doc := strings.TrimSpace(d.Doc.Text())
							if s.Doc != nil && strings.TrimSpace(s.Doc.Text()) != "" {
								doc = strings.TrimSpace(s.Doc.Text())
							}
							if strings.HasPrefix(doc, s.Name.Name+" represents "+s.Name.Name) {
								violations = append(violations, fmt.Sprintf("type %s doc comment only repeats its name", s.Name.Name))
							}
							if doc != "" {
								last := doc[len(doc)-1]
								if last != '.' && last != '!' && last != '?' && last != ')' && last != '`' {
									violations = append(violations, fmt.Sprintf("type %s doc comment appears truncated: %q", s.Name.Name, doc))
								}
							}
						}
						if st, ok := s.Type.(*ast.StructType); ok && st.Fields != nil {
							for _, f := range st.Fields.List {
								for _, fn := range f.Names {
									checkIdent("field "+s.Name.Name+".", fn.Name)
								}
							}
						}
					case *ast.ValueSpec:
						for _, vn := range s.Names {
							checkIdent("value", vn.Name)
						}
					}
				}
			}
		}
	}

	// Verify no service-owned type leaks into a different service's methods.
	for typeName, svcs := range typeOwners {
		if len(svcs) <= 1 || sharedTypesAllowlist[typeName] != "" {
			continue
		}
		var names []string
		for s := range svcs {
			names = append(names, s)
		}
		violations = append(violations, fmt.Sprintf("type %s is shared across unrelated services %v without allowlist justification", typeName, names))
	}

	if len(violations) > 0 {
		t.Fatalf("public API naming convention violations (%d):\n%s", len(violations), strings.Join(violations, "\n"))
	}
}

// splitPascalWords splits a PascalCase identifier into words, keeping
// uppercase acronyms together (e.g. "APIKeyID" -> ["API", "Key", "ID"]).
func splitPascalWords(s string) []string {
	var words []string
	start := 0
	for i := 1; i < len(s); i++ {
		prevUpper := s[i-1] >= 'A' && s[i-1] <= 'Z'
		currUpper := s[i] >= 'A' && s[i] <= 'Z'
		nextLower := i+1 < len(s) && s[i+1] >= 'a' && s[i+1] <= 'z'
		if currUpper && (!prevUpper || nextLower) {
			words = append(words, s[start:i])
			start = i
		}
	}
	if start < len(s) {
		words = append(words, s[start:])
	}
	return words
}
