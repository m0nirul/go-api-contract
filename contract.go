package contract

import (
	"fmt"
	"io"
	"net/http"
	"testing"
)

// Contract represents an API contract definition.
type Contract struct {
	t        *testing.T // For reporting errors directly to testing.T
	Request  *RequestExpectation
	Response *ResponseExpectation
}

// NewContract creates a new API contract for a given test.
func NewContract(t *testing.T) *Contract {
	return &Contract{
		t:        t,
		Request:  NewRequestExpectation(),
		Response: NewResponseExpectation(),
	}
}

// ExpectRequest sets up the expected request for the contract.
func (c *Contract) ExpectRequest(builder func(req *RequestExpectation) *RequestExpectation) *Contract {
	c.Request = builder(NewRequestExpectation())
	return c
}

// ExpectResponse sets up the expected response for the contract.
// The builder function can return an error if the expectation itself is invalid (e.g., malformed JSON struct).
func (c *Contract) ExpectResponse(builder func(resp *ResponseExpectation) (*ResponseExpectation, error)) *Contract {
	var err error
	c.Response, err = builder(NewResponseExpectation())
	if err != nil {
		c.t.Errorf("Failed to build response expectation: %v", err)
		c.t.FailNow() // Stop the test if the contract definition is invalid
	}
	return c
}

// AssertResponse compares an actual HTTP response against the defined contract response expectation.
// It reports any discrepancies as test errors.
func (c *Contract) AssertResponse(actual *http.Response) {
	if c.Response == nil {
		c.t.Fatal("Response expectation not defined for contract. Use ExpectResponse.")
	}

	err := c.Response.Validate(actual)
	if err != nil {
		c.t.Errorf("Contract validation failed: %v", err)
	}
}

// --- Error Types for Contract Validation --- 
// These error types define specific contract validation failures, providing structured error information.

// StatusMismatchError occurs when the HTTP status code does not match the expectation.
type StatusMismatchError struct {
	Expected int
	Actual   int
}

func (e *StatusMismatchError) Error() string {
	return fmt.Sprintf("status code mismatch: expected %d, got %d", e.Expected, e.Actual)
}

// HeaderMismatchError occurs when an HTTP header value does not match the expectation.
type HeaderMismatchError struct {
	Key      string
	Expected string
	Actual   string
}

func (e *HeaderMismatchError) Error() string {
	return fmt.Sprintf("header '%s' mismatch: expected '%s', got '%s'", e.Key, e.Expected, e.Actual)
}

// BodyMismatchError occurs when the HTTP body does not match the expectation.
// It wraps an underlying validation error for specific details.
type BodyMismatchError struct {
	Expected         interface{} // The expected body value or schema for context
	ActualBodyReader io.Reader   // The actual body reader, might be consumed if validator read it.
	Err              error       // The underlying validation error from BodyValidator
}

func (e *BodyMismatchError) Error() string {
	// The underlying error already provides specific details.
	return fmt.Sprintf("body mismatch: %v", e.Err)
}

// Unwrap allows for error chaining and inspection with errors.As, errors.Is
func (e *BodyMismatchError) Unwrap() error {
	return e.Err
}
