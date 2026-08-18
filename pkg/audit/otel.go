// Package audit provides observability and attestation for bot decisions.
//
// This is a stub package. The real implementation will:
//   - Create an OpenTelemetry span for every bot decision (merge, request-review,
//     block) so operators can trace why the bot took a specific action.
//   - Export spans to an OTLP-compatible collector.
//
// This will be built out in a later phase of the LFX mentorship.
package audit
