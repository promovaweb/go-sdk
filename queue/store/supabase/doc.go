// Package supabase implements queue.Queue over Supabase Queues (pgmq) in two
// modes using only the Go standard library:
//
//   - API mode (NewAPIStore): invokes pgmq RPC functions via the Supabase
//     PostgREST API (POST /rest/v1/rpc/<fn> with Content-Profile: pgmq_public).
//   - Postgres SQL mode (NewSQLStore): executes pgmq SQL functions directly
//     against a *sql.DB connection (compatible with db/driver/supabase).
package supabase
