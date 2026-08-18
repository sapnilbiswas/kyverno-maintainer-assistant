// Package audit provides observability and attestation for bot decisions.
//
// This file will implement in-toto attestation signing using sigstore-go,
// producing verifiable records of every automated merge/block decision.
// This creates a tamper-evident audit trail that project maintainers can
// verify independently.
//
// This will be built out in a later phase of the LFX mentorship.
package audit
