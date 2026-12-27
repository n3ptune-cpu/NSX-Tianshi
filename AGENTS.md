# Tianshi contributor guidance

Read README.md and REVIEW.md before editing. Check Git status and preserve concurrent work. Do not commit deployment data, real service inventories, credentials or incident records. Use synthetic fixtures. Keep production changes and external publication separate from local development.

Run go fmt ./... and go test ./... for Go changes. Run test_preview.py for directory changes. Report skipped checks and reasons. Preserve deny-by-default access and explicit public fields. Never weaken a test to make the build pass. Record outstanding risk for the next reviewer.
