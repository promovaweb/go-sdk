// Package tmpl implements a pure-stdlib, logic-less Mustache-style template
// engine with dot-notation resolution, sections, loops, inverted sections,
// partials with cycle/depth protection, pipe filters, variable extraction,
// strict missing-variable validation, automatic HTML escaping (anti-XSS), and
// output size limits (anti template bomb).
//
// Zero external dependencies and zero CGO.
package tmpl
