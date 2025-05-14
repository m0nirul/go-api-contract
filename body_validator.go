package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
)

// BodyValidator defines an interface for validating an HTTP request or response body.
type BodyValidator interface {
	Validate(actualBody io.Reader) error
	ExpectedBodyValue() interface{} // Returns the expected body value or schema for description purposes
}

// jsonStructValidator validates a JSON body against a Go struct structure.
// It expects a pointer to a struct to unmarshal into, ensuring schema conformity.
type jsonStructValidator struct {
	expectedStructType interface{} // A pointer to the struct for unmarshaling template
}

// NewJSONStructValidator creates a new BodyValidator for JSON bodies using a Go struct.
// The provided 'expected' must be a pointer to a struct. The validator will check if the actual body
// can be unmarshaled into a new instance of this struct type, disallowing unknown fields.
func NewJSONStructValidator(expected interface{}) (BodyValidator, error) {
	if reflect.TypeOf(expected).Kind() != reflect.Ptr || reflect.TypeOf(expected).Elem().Kind() != reflect.Struct {
		return nil, fmt.Errorf("NewJSONStructValidator expects a pointer to a struct, got %T", expected)
	}
	return &jsonStructValidator{expectedStructType: expected},
		nil
}

// Validate unmarshals the actual JSON body into a new instance of the expected struct type
// and checks for errors. It enforces strict schema validation by disallowing unknown fields.
func (v *jsonStructValidator) Validate(actualBody io.Reader) error {
	var actualBytes []byte
	var err error
	if actualBody != nil {
		actualBytes, err = io.ReadAll(actualBody)
		if err != nil {
			return fmt.Errorf("failed to read actual body for struct validation: %w", err)
		}
		// Ensure the body is closed after reading
		if closer, ok := actualBody.(io.Closer); ok {
			defer closer.Close()
		}
	}

	if len(actualBytes) == 0 {
		// An empty body might be valid for a struct that has all omitempty fields,
		// but typically we expect some content. This check might need refinement
		// based on specific use cases (e.g., allow empty body for default values).
		return fmt.Errorf("expected JSON body for struct validation, but received empty body")
	}

	// Create a new instance of the expected struct type to unmarshal into.
	// This ensures that the original expectedStructType template remains clean and untouched.
	// It also allows validation against the *schema* defined by the struct, not specific values.
	dest := reflect.New(reflect.TypeOf(v.expectedStructType).Elem()).Interface()

	decoder := json.NewDecoder(bytes.NewReader(actualBytes))
	decoder.DisallowUnknownFields() // Crucial for strict schema validation

	if err := decoder.Decode(dest); err != nil {
		return fmt.Errorf("JSON body struct validation failed: %w", err)
	}

	return nil
}

func (v *jsonStructValidator) ExpectedBodyValue() interface{} {
	return v.expectedStructType // Return the type/template for description
}

// jsonRawValidator validates a JSON body by comparing its parsed representation
// to an expected raw JSON string. This ensures content equality irrespective of formatting.
type jsonRawValidator struct {
	expectedJSON []byte
}

// NewJSONRawValidator creates a new BodyValidator for JSON bodies using a raw JSON string.
// It expects the actual body to match this JSON string (after parsing for structural comparison).
func NewJSONRawValidator(expectedJSON string) BodyValidator {
	return &jsonRawValidator{expectedJSON: []byte(expectedJSON)}
}

// Validate parses both the expected and actual JSON bodies into generic interfaces
// and performs a deep comparison to ensure structural and value equality.
func (v *jsonRawValidator) Validate(actualBody io.Reader) error {
	var actualBytes []byte
	var err error
	if actualBody != nil {
		actualBytes, err = io.ReadAll(actualBody)
		if err != nil {
			return fmt.Errorf("failed to read actual body for raw JSON comparison: %w", err)
		}
		// Ensure the body is closed after reading
		if closer, ok := actualBody.(io.Closer); ok {
			defer closer.Close()
		}
	}

	// Handle empty bodies explicitly
	if len(v.expectedJSON) == 0 && len(actualBytes) == 0 {
		return nil // Both empty, considered a match
	}
	if len(v.expectedJSON) == 0 && len(actualBytes) > 0 {
		return fmt.Errorf("expected empty JSON body, but received: %s", string(actualBytes))
	}
	if len(v.expectedJSON) > 0 && len(actualBytes) == 0 {
		return fmt.Errorf("expected JSON body %s, but received empty body", string(v.expectedJSON))
	}

	var expectedParsed, actualParsed interface{}
	err = json.Unmarshal(v.expectedJSON, &expectedParsed)
	if err != nil {
		return fmt.Errorf("failed to unmarshal expected JSON for comparison: %w", err)
	}
	err = json.Unmarshal(actualBytes, &actualParsed)
	if err != nil {
		return fmt.Errorf("failed to unmarshal actual JSON for comparison: %w", err)
	}

	// Compare the parsed interfaces to ignore whitespace and key order differences
	if !reflect.DeepEqual(expectedParsed, actualParsed) {
		expectedPretty, _ := json.MarshalIndent(expectedParsed, "", "  ")
		actualPretty, _ := json.MarshalIndent(actualParsed, "", "  ")
		return fmt.Errorf("JSON body mismatch.\nExpected:\n%s\nActual:\n%s", string(expectedPretty), string(actualPretty))
	}

	return nil
}

func (v *jsonRawValidator) ExpectedBodyValue() interface{} {
	return string(v.expectedJSON)
}

// noBodyValidator represents a validator that strictly expects no body.
type noBodyValidator struct{}/

// NewNoBodyValidator creates a BodyValidator that expects an empty body.
func NewNoBodyValidator() BodyValidator {
	return &noBodyValidator{}
}

// Validate checks if the actual body is empty or consists only of whitespace.
func (v *noBodyValidator) Validate(actualBody io.Reader) error {
	if actualBody == nil {
		return nil
	}
	actualBytes, err := io.ReadAll(actualBody)
	if err != nil {
		return fmt.Errorf("failed to read actual body for empty check: %w", err)
	}
	// Ensure the body is closed after reading
	if closer, ok := actualBody.(io.Closer); ok {
		defer closer.Close()
	}

	if len(bytes.TrimSpace(actualBytes)) > 0 {
		return fmt.Errorf("expected no body, but received: %s", string(actualBytes))
	}
	return nil
}

func (v *noBodyValidator) ExpectedBodyValue() interface{} {
	return nil // Represents no body expectation
}
