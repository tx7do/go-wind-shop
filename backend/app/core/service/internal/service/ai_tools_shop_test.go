package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression test for BUG-50: search_products must NOT append "OR p.tenant_id = $2"
// inside the keyword matching parentheses (which matched every product in the tenant).
func TestBuildSearchProductsSQL(t *testing.T) {
	sqlNoTenant, argsNoTenant := buildSearchProductsSQL("shoe", 0, 10)
	assert.NotContains(t, sqlNoTenant, "OR p.tenant_id")
	assert.NotContains(t, sqlNoTenant, "AND p.tenant_id")
	assert.Equal(t, []any{"%shoe%", 10}, argsNoTenant)

	sqlTenant, argsTenant := buildSearchProductsSQL("shoe", 7, 15)
	assert.NotContains(t, sqlTenant, "OR p.tenant_id")
	assert.Contains(t, sqlTenant, ") AND p.tenant_id = $2")
	assert.Contains(t, sqlTenant, "LIMIT $3")
	assert.Equal(t, []any{"%shoe%", int64(7), 15}, argsTenant)

	// shopToolDefs sanity
	defs := shopToolDefs()
	require.Len(t, defs, 4)
}
