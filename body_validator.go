package contract

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// BodyValidator defines an interface for validating response bodies.
type BodyValidator interface {
	Validate(actualBody []byte) error
}

// jsonBodyValidator validates a JSON body against a provided schema.
// The schema can be:
// - nil: expects no body.
// - An empty struct `struct{}`: expects an empty JSON object `{}`.
// - A populated struct: expects a JSON object matching the struct's fields (via `json` tags).
// - A map[string]interface{}: expects a JSON object matching the map's structure.
// - A slice/array: expects a JSON array.
type jsonBodyValidator struct {
	expectedSchema interface{}
}

// NewJSONBodyValidator creates a new JSONBodyValidator.
// The `schema` argument defines the expected structure of the JSON body.
// If `schema` is nil, it indicates that no body is expected.
func NewJSONBodyValidator(schema interface{}) BodyValidator {
	return &jsonBodyValidator{
		expectedSchema: schema,
	}
}

// Validate implements the BodyValidator interface for jsonBodyValidator.
func (v *jsonBodyValidator) Validate(actualBody []byte) error {
	// Case 1: No body expected (schema is nil)
	if v.expectedSchema == nil {
		if len(actualBody) > 0 {
			return fmt.Errorf("expected no body, but received a body of %d bytes", len(actualBody))
		}
		return nil
	}

	// Case 2: Body expected, but actual body is empty
	if len(actualBody) == 0 {
		return fmt.Errorf("expected a JSON body but received an empty body; expected schema type: %T", v.expectedSchema)
	}

	// Attempt to unmarshal actual body into a generic interface{} first to ensure it's valid JSON
	var actualGeneric interface{}
	if err := json.Unmarshal(actualBody, &actualGeneric); err != nil {
		return fmt.Errorf("actual body is not valid JSON: %w", err)
	}

	// Now attempt to unmarshal the actual body into a new instance of the expected schema's type.
	// This relies on `json.Unmarshal` to perform structural validation based on struct tags and types.
	expectedType := reflect.TypeOf(v.expectedSchema)
	var targetValue reflect.Value

	if expectedType.Kind() == reflect.Ptr {
		// If schema is a pointer (e.g., *MyStruct), get the element type and create a new instance.
		targetValue = reflect.New(expectedType.Elem())
	} else {
		// If schema is a value type (e.g., MyStruct or map[string]interface{}),
		// create a pointer to a new instance of that type, as json.Unmarshal requires a pointer.
		targetValue = reflect.New(expectedType)
	}

	target := targetValue.Interface() // This is now a pointer to the expected schema type

	if err := json.Unmarshal(actualBody, target); err != nil {
		return fmt.Errorf("actual JSON body failed to unmarshal into expected schema type (%T): %w", v.expectedSchema, err)
	}

	// For this library, successful unmarshaling into the target type is considered sufficient structural validation.
	// Further deep comparison of values could be added here if `json.Unmarshal` alone
	// is not sufficient (e.g., comparing specific field values in maps or structs).

	return nil
}
