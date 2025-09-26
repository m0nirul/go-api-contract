package apicontract

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

// Expectation represents the expected characteristics of an HTTP response.
type Expectation struct {
	t *testing.T // For reporting errors

	expectedStatus  int
	expectedHeaders http.Header
	expectedBody    interface{}

	jsonValidator *JSONBodyValidator // The validator instance
}

// New creates a new Expectation instance.
func New(t *testing.T) *Expectation {
	t.Helper()
	return &Expectation{
		t:               t,
		expectedStatus:  http.StatusOK, // Default status
		expectedHeaders: make(http.Header),
		jsonValidator:   NewJSONBodyValidator(), // Initialize the new JSON body validator
	}
}

// WithStatus sets the expected HTTP status code.
func (e *Expectation) WithStatus(status int) *Expectation {
	e.expectedStatus = status
	return e
}

// WithHeader sets an expected header and its value.
func (e *Expectation) WithHeader(key, value string) *Expectation {
	e.expectedHeaders.Set(key, value)
	return e
}

// WithJSONBody sets the expected JSON body for the response.
// The schema can be a struct (for basic schema validation via unmarshaling)
// or a map[string]interface{} (for exact deep comparison).
// If schema is nil, it asserts that the actual body is empty.
func (e *Expectation) WithJSONBody(schema interface{}) *Expectation {
	e.expectedBody = schema
	return e
}

// Assert compares the actual HTTP response against the defined expectation.
// It reports failures using testing.T.Errorf.
func (e *Expectation) Assert(actual *http.Response) {
	e.t.Helper()

	// Assert Status
	if e.expectedStatus != actual.StatusCode {
		e.t.Errorf("Status code mismatch.\nExpected: %d\nActual: %d", e.expectedStatus, actual.StatusCode)
	}

	// Assert Headers
	for key, expectedValues := range e.expectedHeaders {
		actualValues := actual.Header.Values(key)
		if len(expectedValues) > 0 && !reflect.DeepEqual(expectedValues, actualValues) {
			e.t.Errorf("Header '%s' mismatch.\nExpected: %v\nActual: %v", key, expectedValues, actualValues)
		} else if len(expectedValues) == 0 && len(actualValues) > 0 {
			e.t.Errorf("Header '%s' not expected, but received: %v", key, actualValues)
		}
	}

	// Assert Body
	// The jsonValidator now handles nil expected body correctly, and closes the body.
	if err := e.jsonValidator.ValidateJSONBody(actual.Body, e.expectedBody); err != nil {
		e.t.Errorf("JSON body validation failed: %v", err)
	}

	// Always close the body after reading, as the validator only reads but doesn't close.
	if actual.Body != nil {
		actual.Body.Close()
	}
}
