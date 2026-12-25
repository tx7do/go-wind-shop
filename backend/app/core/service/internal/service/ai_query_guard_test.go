package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAiQuery_SanitizeSQLFor(t *testing.T) {
	// Valid platform query gets LIMIT clamped
	sqlText, err := sanitizeSQLFor("SELECT id, status FROM mall_orders LIMIT 500", aiQueryTableWhitelist, nil)
	require.NoError(t, err)
	assert.Contains(t, sqlText, "LIMIT 100")

	// Missing LIMIT gets wrapped with LIMIT 100
	sqlText, err = sanitizeSQLFor("SELECT id FROM mall_orders", aiQueryTableWhitelist, nil)
	require.NoError(t, err)
	assert.Contains(t, sqlText, "LIMIT 100")

	// Trailing semicolon + second statement and line comments are stripped by extractSQL
	sqlText, err = sanitizeSQLFor("SELECT * FROM mall_orders; SELECT 1", aiQueryTableWhitelist, nil)
	require.NoError(t, err)
	assert.NotContains(t, sqlText, ";")
	assert.NotContains(t, sqlText, "SELECT 1")

	sqlText, err = sanitizeSQLFor("SELECT * FROM mall_orders -- comment", aiQueryTableWhitelist, nil)
	require.NoError(t, err)
	assert.NotContains(t, sqlText, "--")

	// Forbidden DDL/DML/block-comment/dangerous function/unknown table rejected
	forbidden := []string{
		"DELETE FROM mall_orders",
		"DROP TABLE mall_orders",
		"SELECT * FROM mall_orders /* comment */",
		"SELECT pg_sleep(10) FROM mall_orders",
		"SELECT * FROM unknown_secret_table",
	}
	for _, raw := range forbidden {
		_, err := sanitizeSQLFor(raw, aiQueryTableWhitelist, nil)
		assert.Error(t, err, "expected error for: %s", raw)
	}

	// Tenant whitelist rejects sys_users and requires tenant_id = 7
	tPat := tenantIDPatternFor(7)
	_, err = sanitizeSQLFor("SELECT id FROM sys_users WHERE tenant_id = 7", aiQueryTenantTableWhitelist, tPat)
	assert.Error(t, err)

	_, err = sanitizeSQLFor("SELECT id FROM mall_orders LIMIT 10", aiQueryTenantTableWhitelist, tPat)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "tenant_id")

	sqlText, err = sanitizeSQLFor("SELECT id FROM mall_orders WHERE tenant_id = 7 LIMIT 10", aiQueryTenantTableWhitelist, tPat)
	require.NoError(t, err)
	assert.Contains(t, sqlText, "tenant_id = 7")

	// Cross-tenant / OR tautology bypass attempts must be rejected
	bypasses := []string{
		"SELECT id FROM mall_orders WHERE tenant_id = 7 OR tenant_id = 8 LIMIT 10",
		"SELECT id FROM mall_orders WHERE tenant_id = 7 OR 1=1 LIMIT 10",
		"SELECT id FROM mall_orders WHERE tenant_id = 7 OR true LIMIT 10",
		"SELECT id FROM mall_orders WHERE tenant_id = 7 AND tenant_id != 8 LIMIT 10",
		"SELECT id FROM mall_orders WHERE tenant_id = 7 AND tenant_id = 9 LIMIT 10",
	}
	for _, raw := range bypasses {
		_, err := sanitizeSQLFor(raw, aiQueryTenantTableWhitelist, tPat)
		assert.Error(t, err, "expected bypass error for: %s", raw)
		assert.Error(t, validateTenantSQLFilter(raw, 7), "expected validateTenantSQLFilter error for: %s", raw)
	}
	assert.NoError(t, validateTenantSQLFilter("SELECT id FROM mall_orders WHERE tenant_id = 7 LIMIT 10", 7))
}
