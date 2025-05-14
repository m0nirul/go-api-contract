package contract

import (
	"io"
	"net/http"
	"reflect"
)

// ResponseExpectation defines the expected attributes of an HTTP response.
type ResponseExpectation struct {
	StatusCode int
	Headers    map[string]string
	Body       BodyValidator // Changed to use the new BodyValidator interface
}

// RequestExpectation defines the expected attributes of an HTTP request (for mocking or validation of outgoing requests).
type RequestExpectation struct {
	Method  string
	Path    string
	Headers map[string]string
	Body    BodyValidator // Changed to use the new BodyValidator interface
	Query   map[string]string
}

// NewResponseExpectation creates a new ResponseExpectation with default values.
func NewResponseExpectation() *ResponseExpectation {
	return &ResponseExpectation{
		StatusCode: http.StatusOK,
		Headers:    make(map[string]string),
		Body:       NewNoBodyValidator(), // Default to expecting no body
	}
}

// NewRequestExpectation creates a new RequestExpectation with default values.
func NewRequestExpectation() *RequestExpectation {
	return &RequestExpectation{
		Method:  http.MethodGet,
		Headers: make(map[string]string),
		Body:    NewNoBodyValidator(), // Default to expecting no body
		Query:   make(map[string]string),
	}
}

// WithStatus sets the expected HTTP status code.
func (e *ResponseExpectation) WithStatus(code int) *ResponseExpectation {
	e.StatusCode = code
	return e
}

// WithHeader adds an expected header to the response.
func (e *ResponseExpectation) WithHeader(key, value string) *ResponseExpectation {
	e.Headers[key] = value
	return e
}

// WithJSONBody sets the expected JSON body using a Go struct for schema validation
// or a raw JSON string for exact content comparison.
// If 'body' is a pointer to a struct, it will be used for schema validation (disallowing unknown fields).
// If 'body' is a string, it will be treated as raw JSON for deep comparison.
// It returns an error if the body cannot be handled by a suitable validator.
func (e *ResponseExpectation) WithJSONBody(body interface{}) (*ResponseExpectation, error) {
	var validator BodyValidator
	var err error

	switch v := body.(type) {
	case string:
		validator = NewJSONRawValidator(v)
	case nil:
		validator = NewNoBodyValidator()
	default:
		// Assume it's a struct (or other data structure) for schema validation if not a string/nil
		// NewJSONStructValidator expects a pointer to a struct for reflection to work correctly.
		if reflect.TypeOf(v).Kind() != reflect.Ptr || reflect.TypeOf(v).Elem().Kind() != reflect.Struct {
			return e, fmt.Errorf("WithJSONBody with non-string/non-nil expects a pointer to a struct for schema validation, got %T", v)
		}
		validator, err = NewJSONStructValidator(v)
		if err != nil {
			return e, err
		}
	}
	e.Body = validator
	return e, nil
}

// WithBodyValidator sets a custom BodyValidator directly.
func (e *ResponseExpectation) WithBodyValidator(validator BodyValidator) *ResponseExpectation {
	e.Body = validator
	return e
}

// Validate compares the actual HTTP response against this expectation.
// It returns an error if any part of the response does not match the expectation.
func (e *ResponseExpectation) Validate(actual *http.Response) error {
	// Always ensure the actual body is closed, as it is a resource provided by the HTTP response.
	// This ensures no leaks, regardless of whether the validator reads it.
	// The defer needs to be right after we get the actual response, before any potential early returns.
	// However, the HTTP client typically handles this if the body is fully read or ignored. But for safety
	// within the validation context, and to ensure consistent behavior for tests, we close it.
	if actual.Body != nil && actual.Body != http.NoBody {
		defer actual.Body.Close()
	}

	if actual.StatusCode != e.StatusCode {
		return &StatusMismatchError{Expected: e.StatusCode, Actual: actual.StatusCode}
	}

	for key, expectedValue := range e.Headers {
		actualValue := actual.Header.Get(key)
		if actualValue != expectedValue {
			return &HeaderMismatchError{Key: key, Expected: expectedValue, Actual: actualValue}
		}
	}

	// If a body validator is set, use it. Otherwise, assume no specific body validation is required.
	// The default NewNoBodyValidator ensures that if no body is explicitly set, an empty body is expected.
	if e.Body != nil {
		if err := e.Body.Validate(actual.Body); err != nil {
			// Pass the original actual.Body reader. The validator might have read it, but the error struct
			// might need to reference it for logging (though it's usually consumed).
			return &BodyMismatchError{Expected: e.Body.ExpectedBodyValue(), ActualBodyReader: actual.Body, Err: err}
		}
	}

	return nil
}

// --- Fluent API for RequestExpectation (Simplified for now) ---

// WithMethod sets the expected HTTP method.
func (e *RequestExpectation) WithMethod(method string) *RequestExpectation {
	e.Method = method
	return e
}

// WithPath sets the expected request path.
func (e *RequestExpectation) WithPath(path string) *RequestExpectation {
	e.Path = path
	return e
}

// WithQueryParam adds an expected query parameter.
func (e *RequestExpectation) WithQueryParam(key, value string) *RequestExpectation {
	e.Query[key] = value
	return e
}

// WithHeader adds an expected header to the request.
func (e *RequestExpectation) WithHeader(key, value string) *RequestExpectation {
	e.Headers[key] = value
	return e
}

// WithJSONBody sets the expected JSON body for the request, using the same logic as ResponseExpectation.
func (e *RequestExpectation) WithJSONBody(body interface{}) (*RequestExpectation, error) {
	var validator BodyValidator
	var err error

	switch v := body.(type) {
	case string:
		validator = NewJSONRawValidator(v)
	case nil:
		validator = NewNoBodyValidator()
	default:
		// Assume it's a struct for schema validation
		if reflect.TypeOf(v).Kind() != reflect.Ptr || reflect.TypeOf(v).Elem().Kind() != reflect.Struct {
			return e, fmt.Errorf("WithJSONBody with non-string/non-nil expects a pointer to a struct for schema validation, got %T", v)
		}
		validator, err = NewJSONStructValidator(v)
		if err != nil {
			return e, err
		}
	}
	e.Body = validator
	return e, nil
}

// WithBodyValidator sets a custom BodyValidator for the request.
func (e *RequestExpectation) WithBodyValidator(validator BodyValidator) *RequestExpectation {
	e.Body = validator
	return e
}
