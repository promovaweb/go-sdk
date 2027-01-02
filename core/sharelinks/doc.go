// Package sharelinks implementa links públicos assinados e controlados com
// escopo, senha opcional, limite de visualizações, expiração, revogação e
// auditoria de acessos para aplicações multi-tenant em Go.
//
// Operações administrativas exigem um tenant válido no context.Context via
// core/tenant (fail-closed). O token opaco é exibido apenas na criação e
// persistido somente como hash SHA-256 hexadecimal. A resolução pública valida
// revogação, expiração, senha (SHA-256 salted com crypto/subtle.ConstantTimeCompare)
// e limite de visualizações, incrementa o contador atomicamente, registra um
// AccessLog e emite o evento sharelinks.accessed no runtime/events.
package sharelinks
