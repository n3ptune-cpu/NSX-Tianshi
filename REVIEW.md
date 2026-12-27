# First review

Review only the local prototype. No service is running. Use synthetic data and report findings with severity, affected file, failing test and proposed fix. Do not contact live infrastructure.

1. Run go test ./... and inspect the JSON contract in snapshot.go. Confirm that private rows, raw errors, internal destinations and unexpected states cannot leak via automatic field copying.
2. Check the known gap around PublicLabel. It is operator-supplied text. Approval, length bounds and safe text rendering are required before publication. Test that changing an approved name clears approval.
3. Distinguish stale samples from a stopped publisher. The generator handles stale measurements. The future public reader must reject expired snapshots and show unknown even if the last state was up.
4. Run python test_preview.py with Playwright and Chromium. Inspect keyboard navigation, empty results and narrow screens. The directory uses fake entries and inert links.
5. Keep implementation findings separate from design requirements. Authentication, PostgreSQL, probe restrictions and production routing remain unimplemented. Never describe these tests as a security audit.
