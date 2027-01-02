// Package memory provides a fail-closed, multi-tenant three-layer memory
// system for AI agents built on core/tenant, core/identity, and ai.
//
// It supports:
//   - Long-term memory scoped by Subject (user, contact, company, account, agent)
//     with upsert by (Subject, Kind, Key), expiration, filtering, and LGPD
//     ForgetSubject erasure.
//   - Episodic correction memory (RecordCorrection) that formats actionable
//     lessons into a prompt block (BuildContextPrompt) for ai/agents.
//   - Pluggable automatic extraction (Extractor / LLMExtractor) powered by
//     ai.StructuredOutput.
//   - In-memory thread-safe storage (MemoryStore) and zero-CGO SQL storage
//     (SQLStore) with embedded migrations via Migrations() fs.FS.
package memory
