package json_validator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/xeipuuv/gojsonschema" // Assuming this is used for schema validation
)

// ValidateJSONSchema validates a JSON byte slice against a provided schema.
// The schema can be a struct with `json` and `validate` tags, or a map[string]interface{}.
func ValidateJSONSchema(actualJSON []byte, schema interface{}) error {
	schemaLoader, err := createSchemaLoader(schema)
	if err != nil {
		return fmt.Errorf("failed to create schema loader: %w", err)
	}

	documentLoader := gojsonschema.NewBytesLoader(actualJSON)

	result, err := gojsonschema.Validate(schemaLoader, documentLoader)
	if err != nil {
		return fmt.Errorf("failed to validate JSON schema: %w", err)
	}

	if !result.Valid() {
		var errors []string
		for _, desc := range result.Errors() {
			errors = append(errors, desc.String())
		}
		return fmt.Errorf("JSON body does not match schema:\n%s", strings.Join(errors, "\n"))
	}

	return nil
}

// createSchemaLoader is a helper to convert an interface{} schema definition
// into a gojsonschema.JSONLoader. This might involve custom logic to
// generate JSON schema from Go structs or just use the input directly if it's
// already a schema string/map.
func createSchemaLoader(schema interface{}) (gojsonschema.JSONLoader, error) {
	switch s := schema.(type) {
	case string:
		return gojsonschema.NewStringLoader(s), nil
	case []byte:
		return gojsonschema.NewBytesLoader(s), nil
	case map[string]interface{}:
		schemaBytes, err := json.Marshal(s)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal map schema: %w", err)
		}
		return gojsonschema.NewBytesLoader(schemaBytes), nil
	case reflect.Type: // If schema definition is a Type
		// TODO: Implement logic to generate JSON schema from reflect.Type
		// For now, let's assume direct marshallable types or strings.
		return nil, fmt.Errorf("unsupported schema type: %T, provide a marshaled JSON string/bytes or map", s)
	default: // Assume it's a struct that can be marshaled to JSON schema
		schemaBytes, err := json.Marshal(schema)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal schema struct: %w", err)
		}
		return gojsonschema.NewBytesLoader(schemaBytes), nil
	}
}

// CompareJSON performs a structural comparison of two JSON byte slices.
// It unmarshals both into interfaces and uses deep comparison, ignoring
// key order in objects and non-significant whitespace.
func CompareJSON(actualJSON, expectedJSON []byte) error {
	var actual, expected interface{}

	if err := json.Unmarshal(actualJSON, &actual); err != nil {
		return fmt.Errorf("failed to unmarshal actual JSON: %w", err)
	}
	if err := json.Unmarshal(expectedJSON, &expected); err != nil {
		return fmt.Errorf("failed to unmarshal expected JSON: %w", err)
	}

	if !reflect.DeepEqual(actual, expected) {
		// For better error reporting, re-marshal and pretty print
		prettyActual, _ := json.MarshalIndent(actual, "", "  ")
		prettyExpected, _ := json.MarshalIndent(expected, "", "  ")
		return fmt.Errorf("JSON bodies do not match.\nExpected:\n%s\nActual:\n%s", prettyExpected, prettyActual)
	}

	return nil
}
