package apicontract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
)

// JSONBodyValidator provides methods to validate JSON bodies against expected schemas.
type JSONBodyValidator struct{}

// NewJSONBodyValidator creates a new JSONBodyValidator.
func NewJSONBodyValidator() *JSONBodyValidator {
	return &JSONBodyValidator{}
}

// ValidateJSONBody compares an actual JSON body against an expected schema.
// The expectedSchema can be a struct (for schema validation via unmarshaling)
// or a map[string]interface{} (for exact deep comparison).
// If expectedSchema is nil, it asserts that the actual body is empty.
func (v *JSONBodyValidator) ValidateJSONBody(actualBody io.Reader, expectedSchema interface{}) error {
	actualBytes, err := io.ReadAll(actualBody)
	if err != nil {
		return fmt.Errorf("failed to read actual body: %w", err)
	}

	// Case 1: No body expected
	if expectedSchema == nil {
		if len(actualBytes) > 0 && !bytes.Equal(bytes.TrimSpace(actualBytes), []byte("null")) {
			// If no schema is expected, but a non-empty (or non-null) body is present, it's a mismatch
			return fmt.Errorf("no body expected, but received: %s", string(actualBytes))
		}
		return nil
	}

	// Case 2: Schema provided for unmarshaling and comparison
	expectedType := reflect.TypeOf(expectedSchema)
	if expectedType.Kind() == reflect.Ptr {
		expectedType = expectedType.Elem() // Dereference if it's a pointer to a struct/map
	}

	if expectedType.Kind() == reflect.Struct || (expectedType.Kind() == reflect.Map && expectedType.Key().Kind() == reflect.String) {
		// Create a new instance of the expected type to unmarshal into
		target := reflect.New(expectedType).Interface()

		if err := json.Unmarshal(actualBytes, target); err != nil {
			return fmt.Errorf("failed to unmarshal actual body into expected schema type (%T): %w", expectedSchema, err)
		}

		// If it's a map, perform deep comparison with the original expectedSchema
		if expectedType.Kind() == reflect.Map {
			var canonicalActual, canonicalExpected interface{}
			json.Unmarshal(actualBytes, &canonicalActual)       // Re-unmarshal for canonical comparison
			expectedJSON, _ := json.Marshal(expectedSchema) // Should not error if expectedSchema is valid
			json.Unmarshal(expectedJSON, &canonicalExpected)

			if !reflect.DeepEqual(canonicalActual, canonicalExpected) {
				return fmt.Errorf("json body mismatch.\nExpected: %s\nActual: %s", string(expectedJSON), string(actualBytes))
			}
		}

		return nil
	}

	// Fallback: Treat expectedSchema as literal JSON value
	// Marshal expectedSchema and compare canonical JSON representations
	expectedJSONBytes, err := json.Marshal(expectedSchema)
	if err != nil {
		return fmt.Errorf("failed to marshal expected schema for comparison: %w", err)
	}

	var canonicalActual, canonicalExpected interface{}
	json.Unmarshal(actualBytes, &canonicalActual)
	json.Unmarshal(expectedJSONBytes, &canonicalExpected)

	if !reflect.DeepEqual(canonicalActual, canonicalExpected) {
		return fmt.Errorf("json body mismatch.\nExpected: %s\nActual: %s", string(expectedJSONBytes), string(actualBytes))
	}

	return nil
}
