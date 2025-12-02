package contract

import (
	"fmt"
)

// ValidateBody validates the actual HTTP response body against the
// provided bodyMatcher. This function now takes a `bodyMatcher` directly,
// simplifying its logic and making it more extensible.
func ValidateBody(actualBody []byte, matcher bodyMatcher) error {
	if matcher == nil {
		// If no body matcher is provided, assume no body is expected.
		if len(actualBody) > 0 {
			return fmt.Errorf("expected no body, but received body: %s", string(actualBody))
		}
		return nil // No body expected and no body received
	}

	return matcher.Match(actualBody)
}
