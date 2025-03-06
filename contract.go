package contract

// Contract defines a complete API interaction, comprising an expected request
// and its corresponding expected response.
type Contract struct {
	request  *RequestExpectation
	response *ResponseExpectation
}

// NewContract starts a new contract definition.
// This is the entry point for the fluent API.
func NewContract() *Contract {
	return &Contract{}
}

// Request sets the expected request for the contract.
func (c *Contract) Request(req *RequestExpectation) *Contract {
	c.request = req
	return c
}

// Response sets the expected response for the contract.
func (c *Contract) Response(res *ResponseExpectation) *Contract {
	c.response = res
	return c
}
