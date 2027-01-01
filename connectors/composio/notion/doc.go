// Package notion provides a Go client for the Notion toolkit
// executed through Composio (https://composio.dev).
//
// It wraps the actions of the Composio Notion toolkit (default version
// "20261211_00") with typed Go parameters, pre-request validation,
// Notion-specific error classification ([ProviderError] and [ErrProviderAPI]),
// and high-level shortcuts for the most common Notion workflows:
//
//   - [Client.CreateMarkdownPage]: create a page with Notion-flavored Markdown.
//   - [Client.AppendContent]: append plain text or paragraphs, splitting text
//     above the 2,000-character Notion block limit without losing characters.
//   - [Client.QueryDatabaseSimple]: query a database with a simple property
//     filter and sort rule without writing raw JSON.
//   - [Client.CreateDatabaseItem]: insert a row into a database with typed
//     properties and optional auto-split body content.
//   - [Client.Search]: search accessible pages and databases by title.
//
// Quick start:
//
//	client, err := notion.NewClientFromEnv()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	res, _, err := client.Search(ctx, notion.SearchInput{Query: "Roadmap"})
//
// To share a single Composio connection across multiple toolkits, create a
// [*composio.Client] and pass it to [NewClient].
package notion
