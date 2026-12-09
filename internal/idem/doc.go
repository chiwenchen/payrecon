// Package idem makes write requests idempotent: the same Key is processed
// once, and a repeated request gets the stored response instead of running
// again.
//
// This is the MVP. Later steps (fingerprints, recovery points, leases,
// history, HTTP middleware, worker) are planned in docs/idem-roadmap.md.
package idem
