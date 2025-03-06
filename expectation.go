package contract

import (
	"net/http"
	"net/url"
)

// RequestExpectation defines the expected properties of an HTTP request.
// It's designed to be built using a fluent API.
type RequestExpectation struct {
	method  string
	path    string
	query   url.Values
	headers http.Header
	body    interface{} // Can be raw data, a struct for JSON schema, or a custom matcher
}

// NewRequestExpectation creates a new RequestExpectation.
func NewRequestExpectation() *RequestExpectation {
	return &RequestExpectation{
		query:   make(url.Values),
		headers: make(http.Header),
	}
}

// WithMethod sets the expected HTTP method for the request.
func (re *RequestExpectation) WithMethod(method string) *RequestExpectation {
	re.method = method
	return re
}

// WithPath sets the expected URL path for the request.
func (re *RequestExpectation) WithPath(path string) *RequestExpectation {
	re.path = path
	return re
}

// WithQueryParam adds an expected query parameter to the request.
// Multiple calls with the same key will add multiple values.
func (re *RequestExpectation) WithQueryParam(key, value string) *RequestExpectation {
	re.query.Add(key, value)
	return re
}

// WithHeader sets an expected header for the request.
// Multiple calls with the same key will add multiple values.
func (re *RequestExpectation) WithHeader(key, value string) *RequestExpectation {
	re.headers.Add(key, value)
	return re
}

// WithBody sets the expected body for the request.
// This can be a simple string, byte slice, or a struct/map for JSON matching.
func (re *RequestExpectation) WithBody(body interface{}) *RequestExpectation {
	re.body = body
	return re
}

// ResponseExpectation defines the expected properties of an HTTP response.
// It's designed to be built using a fluent API.
type ResponseExpectation struct {
	statusCode int
	headers    http.Header
	body       interface{} // Can be raw data, a struct for JSON schema, or a custom matcher
}

// NewResponseExpectation creates a new ResponseExpectation.
func NewResponseExpectation() *ResponseExpectation {
	return &ResponseExpectation{
		headers: make(http.Header),
	}
}

// WithStatusCode sets the expected HTTP status code for the response.
func (re *ResponseExpectation) WithStatusCode(code int) *ResponseExpectation {
	re.statusCode = code
	return re
}

// WithHeader sets an expected header for the response.
// Multiple calls with the same key will add multiple values.
func (re *ResponseExpectation) WithHeader(key, value string) *ResponseExpectation {
	re.headers.Add(key, value)
	return re
}

// WithBody sets the expected body for the response.
// This can be a simple string, byte slice, or a struct/map for JSON matching.
func (re *ResponseExpectation) WithBody(body interface{}) *ResponseExpectation {
	re.body = body
	return re
}
