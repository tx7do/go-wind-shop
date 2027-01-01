package mixin

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMixins_Fields(t *testing.T) {
	tests := []struct {
		name      string
		fieldsFn  func() int
		fieldName string
		check     func(t *testing.T)
	}{
		{
			name:      "BusinessRefId",
			fieldName: "business_ref_id",
			check: func(t *testing.T) {
				fields := (BusinessRefId{}).Fields()
				require.Len(t, fields, 1)
				assert.Equal(t, "business_ref_id", fields[0].Descriptor().Name)
				assert.True(t, fields[0].Descriptor().Optional)
				assert.True(t, fields[0].Descriptor().Nillable)
			},
		},
		{
			name:      "BusinessType",
			fieldName: "business_type",
			check: func(t *testing.T) {
				fields := (BusinessType{}).Fields()
				require.Len(t, fields, 1)
				assert.Equal(t, "business_type", fields[0].Descriptor().Name)
				assert.True(t, fields[0].Descriptor().Optional)
				assert.True(t, fields[0].Descriptor().Nillable)
				assert.Len(t, fields[0].Descriptor().Enums, 7)
			},
		},
		{
			name:      "Currency",
			fieldName: "currency",
			check: func(t *testing.T) {
				fields := (Currency{}).Fields()
				require.Len(t, fields, 1)
				assert.Equal(t, "currency", fields[0].Descriptor().Name)
				assert.True(t, fields[0].Descriptor().Optional)
				assert.True(t, fields[0].Descriptor().Nillable)
				assert.Equal(t, "CNY", fields[0].Descriptor().Default)
			},
		},
		{
			name:      "EditorType",
			fieldName: "editor_type",
			check: func(t *testing.T) {
				fields := (EditorType{}).Fields()
				require.Len(t, fields, 1)
				assert.Equal(t, "editor_type", fields[0].Descriptor().Name)
				assert.True(t, fields[0].Descriptor().Optional)
				assert.True(t, fields[0].Descriptor().Nillable)
				assert.Equal(t, "EDITOR_TYPE_MARKDOWN", fields[0].Descriptor().Default)
				assert.Len(t, fields[0].Descriptor().Enums, 6)
			},
		},
		{
			name:      "IdempotencyKey",
			fieldName: "idempotency_key",
			check: func(t *testing.T) {
				fields := (IdempotencyKey{}).Fields()
				require.Len(t, fields, 1)
				assert.Equal(t, "idempotency_key", fields[0].Descriptor().Name)
				assert.True(t, fields[0].Descriptor().Optional)
				assert.True(t, fields[0].Descriptor().Nillable)
			},
		},
		{
			name:      "PaymentMethod",
			fieldName: "payment_method",
			check: func(t *testing.T) {
				fields := (PaymentMethod{}).Fields()
				require.Len(t, fields, 1)
				assert.Equal(t, "payment_method", fields[0].Descriptor().Name)
				assert.True(t, fields[0].Descriptor().Optional)
				assert.True(t, fields[0].Descriptor().Nillable)
				assert.Len(t, fields[0].Descriptor().Enums, 10)
			},
		},
		{
			name:      "Seo",
			fieldName: "seo",
			check: func(t *testing.T) {
				fields := (Seo{}).Fields()
				require.Len(t, fields, 1)
				assert.Equal(t, "seo", fields[0].Descriptor().Name)
				assert.True(t, fields[0].Descriptor().Optional)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.check(t)
		})
	}
}
