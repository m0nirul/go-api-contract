package contract

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/myuser/go-api-contract/json_validator"
)

// bodyMatcher is an interface for validating an actual HTTP response body
// against a predefined expectation.
type bodyMatcher interface {
	Match(actualBody []byte) error
}

// jsonSchemaMatcher implements bodyMatcher for JSON schema validation.
type jsonSchemaMatcher struct {
	schema interface{}
}

func (m *jsonSchemaMatcher) Match(actualBody []byte) error {
	return json_validator.ValidateJSONSchema(actualBody, m.schema)
}

// jsonLiteralMatcher implements bodyMatcher for exact JSON content validation.
type jsonLiteralMatcher struct {
	expected interface{}
}

func (m *jsonLiteralMatcher) Match(actualBody []byte) error {
	expectedBytes, err := json.Marshal(m.expected)
	if err != nil {
		return fmt.Errorf("failed to marshal expected JSON body: %w", err)
	}

	// Use a robust JSON comparison, not just byte equality,
	// to handle differences in key order or whitespace.
	return json_validator.CompareJSON(actualBody, expectedBytes)
}

// Expectation defines the expected outcome of an HTTP request.
type Expectation struct {
	StatusCode int
	Headers    http.Header
	body       bodyMatcher // Use the interface for body validation
}

// NewExpectation creates a new Expectation instance.
func NewExpectation() *Expectation {
	return &Expectation{
		Headers: make(http.Header),
	}
}

// WithStatusCode sets the expected HTTP status code.
func (e *Expectation) WithStatusCode(code int) *Expectation {
	e.StatusCode = code
	return e
}

// WithHeader sets an expected HTTP header. Can be called multiple times for different headers.
func (e *Expectation) WithHeader(key, value string) *Expectation {
	e.Headers.Set(key, value)
	return e
}

// WithBodySchema sets the expected JSON body schema. The schema can be
// a struct with `json` and `validate` tags, or a map[string]interface{}.
func (e *Expectation) WithBodySchema(schema interface{}) *Expectation {
	e.body = &jsonSchemaMatcher{schema: schema}
	return e
}

// WithJSONBody sets the exact expected JSON body. The input can be a string,
// a struct, or a map[string]interface{}. It will be marshaled to JSON
// and then compared structurally with the actual response body.
func (e *Expectation) WithJSONBody(expectedJSON interface{}) *Expectation {
	e.body = &jsonLiteralMatcher{expected: expectedJSON}
	return e
}

// GetBodyMatcher returns the configured bodyMatcher. This is primarily for internal use
// by the contract validation mechanism.
func (e *Expectation) GetBodyMatcher() bodyMatcher {
	return e.body
}
