package example

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ductone/protoc-gen-policy/policy"
)

// TestUser_GeneratedMethods tests the core generated methods for User
func TestUser_GeneratedMethods(t *testing.T) {
	user := &User{
		TenantId:    "tenant123",
		Id:          "user456",
		Email:       "user@example.com",
		DisplayName: "Test User",
	}

	t.Run("PolicyType", func(t *testing.T) {
		assert.Equal(t, policy.PolicyType("user"), user.PolicyType())
	})

	t.Run("GetPolicyKey", func(t *testing.T) {
		keys := user.GetPolicyKey()
		assert.Equal(t, []string{"tenant_id", "id"}, keys)
	})

	t.Run("PolicyID", func(t *testing.T) {
		policyid := user.PolicyID()
		assert.NotEmpty(t, policyid)
		assert.Contains(t, string(policyid), "user")
		assert.Contains(t, string(policyid), "tenant123")
		assert.Contains(t, string(policyid), "user456")

		// Should be parseable
		policyType, tenantID, keyMap, err := policyid.Parts()
		require.NoError(t, err)
		assert.Equal(t, policy.PolicyType("user"), policyType)
		assert.Equal(t, "tenant123", tenantID)
		assert.Equal(t, "user456", keyMap["id"])
		assert.Equal(t, "tenant123", keyMap["tenant_id"])
	})
}

// TestApp_SingleTenant tests single-tenant App with no tenant_id
func TestApp_SingleTenant(t *testing.T) {
	app := &App{
		Id:          "app789",
		Name:        "My App",
		Description: "Test application",
	}

	t.Run("PolicyType", func(t *testing.T) {
		assert.Equal(t, policy.PolicyType("app"), app.PolicyType())
	})

	t.Run("GetPolicyKey", func(t *testing.T) {
		keys := app.GetPolicyKey()
		assert.Equal(t, []string{"id"}, keys)
	})

	t.Run("PolicyID_NoTenant", func(t *testing.T) {
		policyid := app.PolicyID()
		assert.NotEmpty(t, policyid)
		assert.Contains(t, string(policyid), "app")
		assert.Contains(t, string(policyid), "app789")

		// Should have empty tenant_id
		policyType, tenantID, keyMap, err := policyid.Parts()
		require.NoError(t, err)
		assert.Equal(t, policy.PolicyType("app"), policyType)
		assert.Equal(t, "", tenantID) // No tenant for single-tenant app
		assert.Equal(t, "app789", keyMap["id"])
	})
}

// TestResource_CompositeKeys tests composite key handling
func TestResource_CompositeKeys(t *testing.T) {
	resource := &Resource{
		TenantId:       "tenant123",
		AppId:          "app456",
		ResourceTypeId: "type789",
		Id:             "resource012",
		Name:           "Test Resource",
		Metadata:       map[string]string{"key": "value"},
	}

	t.Run("GetPolicyKey_CompositeKeys", func(t *testing.T) {
		keys := resource.GetPolicyKey()
		assert.Equal(t, []string{"tenant_id", "app_id", "resource_type_id", "id"}, keys)
	})

	t.Run("PolicyID_AllKeysPresent", func(t *testing.T) {
		policyid := resource.PolicyID()
		assert.NotEmpty(t, policyid)

		// All composite key parts should be in the PolicyID
		pidStr := string(policyid)
		assert.Contains(t, pidStr, "tenant123")
		assert.Contains(t, pidStr, "app456")
		assert.Contains(t, pidStr, "type789")
		assert.Contains(t, pidStr, "resource012")

		// Verify parsing
		policyType, tenantID, keyMap, err := policyid.Parts()
		require.NoError(t, err)
		assert.Equal(t, policy.PolicyType("resource"), policyType)
		assert.Equal(t, "tenant123", tenantID)
		assert.Equal(t, "app456", keyMap["app_id"])
		assert.Equal(t, "type789", keyMap["resource_type_id"])
		assert.Equal(t, "resource012", keyMap["id"])
	})
}

// TestGrant_DifferentCompositePattern tests another composite key pattern
func TestGrant_DifferentCompositePattern(t *testing.T) {
	grant := &Grant{
		TenantId:   "tenant123",
		UserId:     "user456",
		ResourceId: "resource789",
		Permission: "read",
		ExpiresAt:  1234567890,
	}

	t.Run("GetPolicyKey", func(t *testing.T) {
		keys := grant.GetPolicyKey()
		assert.Equal(t, []string{"tenant_id", "user_id", "resource_id"}, keys)
	})

	t.Run("PolicyID", func(t *testing.T) {
		policyid := grant.PolicyID()
		assert.NotEmpty(t, policyid)

		policyType, tenantID, keyMap, err := policyid.Parts()
		require.NoError(t, err)
		assert.Equal(t, policy.PolicyType("grant"), policyType)
		assert.Equal(t, "tenant123", tenantID)
		assert.Equal(t, "user456", keyMap["user_id"])
		assert.Equal(t, "resource789", keyMap["resource_id"])
	})
}

// TestConfig_GlobalEntity tests global config (no tenant_id, single key)
func TestConfig_GlobalEntity(t *testing.T) {
	config := &Config{
		Name:  "max_connections",
		Value: "100",
	}

	t.Run("GetPolicyKey", func(t *testing.T) {
		keys := config.GetPolicyKey()
		assert.Equal(t, []string{"name"}, keys)
	})

	t.Run("PolicyID_NoTenant", func(t *testing.T) {
		policyid := config.PolicyID()
		assert.NotEmpty(t, policyid)

		policyType, tenantID, keyMap, err := policyid.Parts()
		require.NoError(t, err)
		assert.Equal(t, policy.PolicyType("config"), policyType)
		assert.Equal(t, "", tenantID) // Global config has no tenant
		assert.Equal(t, "max_connections", keyMap["name"])
	})
}

// TestPolicyID_RoundTrip tests that we can create a PolicyID and parse it back
func TestPolicyID_RoundTrip(t *testing.T) {
	testCases := []struct {
		name    string
		message policy.PolicyObject
	}{
		{
			name: "User",
			message: &User{
				TenantId: "tenant123",
				Id:       "user456",
			},
		},
		{
			name: "App",
			message: &App{
				Id: "app789",
			},
		},
		{
			name: "Resource",
			message: &Resource{
				TenantId:       "tenant123",
				AppId:          "app456",
				ResourceTypeId: "type789",
				Id:             "resource012",
			},
		},
		{
			name: "Grant",
			message: &Grant{
				TenantId:   "tenant123",
				UserId:     "user456",
				ResourceId: "resource789",
			},
		},
		{
			name: "Config",
			message: &Config{
				Name: "setting",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create PolicyID
			original, err := policy.Make(tc.message)
			require.NoError(t, err)
			assert.NotEmpty(t, original)

			// Parse it back
			tenantID, parsed, err := policy.Parse(original)
			require.NoError(t, err)
			require.NotNil(t, parsed)
			_ = tenantID // tenantID is extracted separately

			// Create PolicyID from parsed message
			reconstructed, err := policy.Make(parsed.(policy.PolicyObject))
			require.NoError(t, err)

			// Should be identical
			assert.Equal(t, original, reconstructed)
		})
	}
}

// TestRegistry_AllTypesRegistered tests that all types are registered at init
func TestRegistry_AllTypesRegistered(t *testing.T) {
	expectedTypes := []policy.PolicyType{"user", "app", "resource", "grant", "config"}

	registeredTypes := policy.AllPolicyTypes()

	for _, expected := range expectedTypes {
		assert.Contains(t, registeredTypes, expected, "Type %s should be registered", expected)
	}

	// Test lookup by policy type
	for _, policyType := range expectedTypes {
		typeInfo, err := policy.LookupByPolicyType(policyType)
		require.NoError(t, err, "Should find type for policy type: %s", policyType)
		assert.Equal(t, policyType, typeInfo.PolicyType)
		assert.NotNil(t, typeInfo.NewFunc)

		// Verify we can create an instance
		instance := typeInfo.NewFunc()
		assert.NotNil(t, instance)
	}
}

// TestSpecialCharacters tests escaping in PolicyIDs
func TestSpecialCharacters(t *testing.T) {
	user := &User{
		TenantId:    "tenant:with:colons",
		Id:          "user=with=equals",
		Email:       "test;semicolon@example.com",
		DisplayName: "User\\with\\backslash",
	}

	policyid := user.PolicyID()
	assert.NotEmpty(t, policyid)

	// Should be parseable
	policyType, tenantID, keyMap, err := policyid.Parts()
	require.NoError(t, err)

	// Values should be correctly unescaped
	assert.Equal(t, policy.PolicyType("user"), policyType)
	assert.Equal(t, "tenant:with:colons", tenantID)
	assert.Equal(t, "user=with=equals", keyMap["id"])
}

// TestEmptyValues tests handling of empty field values
func TestEmptyValues(t *testing.T) {
	user := &User{
		TenantId: "",
		Id:       "",
	}

	// Should still create a PolicyID (though not very useful)
	policyid := user.PolicyID()
	assert.NotEmpty(t, policyid)

	policyType, tenantID, keyMap, err := policyid.Parts()
	require.NoError(t, err)
	assert.Equal(t, policy.PolicyType("user"), policyType)
	assert.Equal(t, "", tenantID)
	assert.Equal(t, "", keyMap["id"])
}
