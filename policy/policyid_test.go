package policy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMakeFromParts_WithTenantID(t *testing.T) {
	policyid, err := MakeFromParts("user", "tenant123", map[string]any{"id": "user456"})
	require.NoError(t, err)

	assert.Equal(t, "user:tenant123:id=user456", string(policyid))
}

func TestMakeFromParts_WithoutTenantID(t *testing.T) {
	policyid, err := MakeFromParts("app", "", map[string]any{"id": "app789"})
	require.NoError(t, err)
	assert.Equal(t, "app::id=app789", string(policyid))
}

func TestMakeFromParts_CompositeKey(t *testing.T) {
	policyid, err := MakeFromParts(
		"resource",
		"tenant123",
		map[string]any{
			"app_id":           "app456",
			"resource_type_id": "type789",
			"id":               "resource012",
		},
	)
	require.NoError(t, err)
	// Keys are sorted, so order is: app_id, id, resource_type_id
	assert.Equal(t, "resource:tenant123:app_id=app456;id=resource012;resource_type_id=type789", string(policyid))
}

func TestMakeFromParts_EscapingSpecialChars(t *testing.T) {
	policyid, err := MakeFromParts(
		"user",
		"tenant:123",
		map[string]any{"id": "user=456;test"},
	)
	require.NoError(t, err)

	// Should escape : = ;
	assert.Contains(t, string(policyid), "tenant\\:123")
	assert.Contains(t, string(policyid), "user\\=456\\;test")
}

func TestParseParts_WithTenantID(t *testing.T) {
	policyid := PolicyID("user:tenant123:id=user456")
	policyType, tenantID, keyMap, err := ParseParts(policyid)
	require.NoError(t, err)

	assert.Equal(t, PolicyType("user"), policyType)
	assert.Equal(t, "tenant123", tenantID)
	assert.Equal(t, map[string]string{"id": "user456"}, keyMap)
}

func TestParseParts_WithoutTenantID(t *testing.T) {
	policyid := PolicyID("app::id=app789")
	policyType, tenantID, keyMap, err := ParseParts(policyid)
	require.NoError(t, err)

	assert.Equal(t, PolicyType("app"), policyType)
	assert.Equal(t, "", tenantID)
	assert.Equal(t, map[string]string{"id": "app789"}, keyMap)
}

func TestParseParts_CompositeKey(t *testing.T) {
	policyid := PolicyID("resource:tenant123:app_id=app456;resource_type_id=type789;id=resource012")
	policyType, tenantID, keyMap, err := ParseParts(policyid)
	require.NoError(t, err)

	assert.Equal(t, PolicyType("resource"), policyType)
	assert.Equal(t, "tenant123", tenantID)
	assert.Equal(t, map[string]string{
		"app_id":           "app456",
		"resource_type_id": "type789",
		"id":               "resource012",
	}, keyMap)
}

func TestParseParts_UnescapingSpecialChars(t *testing.T) {
	policyid := PolicyID("user:tenant\\:123:id=user\\=456\\;test")
	policyType, tenantID, keyMap, err := ParseParts(policyid)
	require.NoError(t, err)

	assert.Equal(t, PolicyType("user"), policyType)
	assert.Equal(t, "tenant:123", tenantID)
	assert.Equal(t, map[string]string{"id": "user=456;test"}, keyMap)
}

func TestRoundTrip_WithTenantID(t *testing.T) {
	original, err := MakeFromParts("user", "tenant123", map[string]any{"id": "user456"})
	require.NoError(t, err)

	policyType, tenantID, keyMap, err := ParseParts(original)
	require.NoError(t, err)

	// Reconstruct with same values
	reconstructed, err := MakeFromParts(policyType, tenantID, map[string]any{"id": keyMap["id"]})
	require.NoError(t, err)

	assert.Equal(t, original, reconstructed)
}

func TestRoundTrip_WithoutTenantID(t *testing.T) {
	original, err := MakeFromParts("app", "", map[string]any{"id": "app789"})
	require.NoError(t, err)

	policyType, tenantID, keyMap, err := ParseParts(original)
	require.NoError(t, err)

	assert.Equal(t, "", tenantID)

	// Reconstruct with same values
	reconstructed, err := MakeFromParts(policyType, tenantID, map[string]any{"id": keyMap["id"]})
	require.NoError(t, err)

	assert.Equal(t, original, reconstructed)
}

func TestPolicyID_Parts(t *testing.T) {
	policyid := PolicyID("user:tenant123:id=user456")
	policyType, tenantID, keyMap, err := policyid.Parts()
	require.NoError(t, err)

	assert.Equal(t, PolicyType("user"), policyType)
	assert.Equal(t, "tenant123", tenantID)
	assert.Equal(t, map[string]string{"id": "user456"}, keyMap)
}

func TestPolicyID_MustTenantID(t *testing.T) {
	policyid := PolicyID("user:tenant123:id=user456")
	tenantID := policyid.MustTenantID()
	assert.Equal(t, "tenant123", tenantID)
}

func TestPolicyID_PolicyType(t *testing.T) {
	policyid := PolicyID("user:tenant123:id=user456")
	policyType, err := policyid.PolicyType()
	require.NoError(t, err)
	assert.Equal(t, PolicyType("user"), policyType)
}

func TestMakeFromString_Valid(t *testing.T) {
	policyid, err := MakeFromString("user:tenant123:id=user456")
	require.NoError(t, err)
	assert.Equal(t, PolicyID("user:tenant123:id=user456"), policyid)
}

func TestMakeFromString_Invalid(t *testing.T) {
	_, err := MakeFromString("invalid:format")
	assert.Error(t, err)
}

func TestMustMakeFromParts_Panics(t *testing.T) {
	assert.Panics(t, func() {
		// Missing policy type should panic
		MustMakeFromParts("", "tenant123", map[string]any{"id": "user456"})
	})
}

func TestMakeFromParts_EmptyKey(t *testing.T) {
	// Should work with empty key
	policyid, err := MakeFromParts("user", "tenant123", map[string]any{})
	require.NoError(t, err)
	assert.Equal(t, "user:tenant123:", string(policyid))
}

func TestMakeFromParts_VariousTypes(t *testing.T) {
	// Test various scalar types
	policyid, err := MakeFromParts("test", "tenant123", map[string]any{
		"str":   "value",
		"int":   42,
		"bool":  true,
		"float": 3.14,
	})
	require.NoError(t, err)
	// Keys are sorted: bool, float, int, str
	assert.Contains(t, string(policyid), "bool=true")
	assert.Contains(t, string(policyid), "float=3.14")
	assert.Contains(t, string(policyid), "int=42")
	assert.Contains(t, string(policyid), "str=value")
}

func TestParseParts_InvalidFormat(t *testing.T) {
	// Too few parts
	_, _, _, err := ParseParts(PolicyID("user:tenant"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expected 3 colon-separated parts")
}
