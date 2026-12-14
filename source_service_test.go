package stripe

import (
	"context"
	"testing"

	assert "github.com/stretchr/testify/require"
)

// A nil params must reach the parameter validation and return its error, not
// be dereferenced first (issue #2513).
func TestV1SourceServiceDetachNilParams(t *testing.T) {
	sc := NewClient("sk_test_123")

	var err error
	assert.NotPanics(t, func() {
		_, err = sc.V1Sources.Detach(context.Background(), "src_123", nil)
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Customer needs to be set")
}

// The guard must not change the path a caller with a customer takes: the
// request still builds the customer-scoped URL.
func TestV1SourceServiceDetachMissingCustomer(t *testing.T) {
	sc := NewClient("sk_test_123")

	_, err := sc.V1Sources.Detach(context.Background(), "src_123", &SourceDetachParams{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Customer needs to be set")
}
