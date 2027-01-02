// Package customfields implements multi-tenant fail-closed polymorphic custom
// field definitions, strict value validation, uniqueness enforcement, public vs
// internal field projection, compound entity querying (AND/OR), JSON Schema
// Draft 2020-12 export, and multi-database persistence (MemoryStore and
// CGO-free SQLStore with embedded SQL migrations).
package customfields
