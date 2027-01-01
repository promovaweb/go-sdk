// Package eduzz provides a Go client for the Eduzz Public API
// (https://api.eduzz.com), covering Accounts, MyEduzz, Checkout Sun, Nutror,
// Alpaclass, Blinket, HeyCamp, SafeVideo, Webhooks, and OAuth 2.0.
//
// # Authentication
//
// Eduzz authenticates API calls with Bearer tokens via OAuth 2.0
// (client_credentials or authorization_code) or a personal token from
// console.eduzz.com. Because Eduzz allows only one active token per
// application, generating a new token invalidates previous ones; multi-server
// deployments should configure a shared [TokenStore] on
// [ClientCredentialsConfig].
//
// # Concurrency and Safety
//
// A [Client] is safe for concurrent use by multiple goroutines. Mutating
// operations that affect billing, delete data, or send messages to people
// never retry automatically. Monetary values use [Money] and [Decimal] instead
// of float64, and date query filters are always formatted in UTC with a "Z"
// suffix.
package eduzz
