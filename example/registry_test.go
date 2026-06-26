package example

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/ductone/protoc-gen-policy/policy"
)

// TestRegistry_LookupByPolicyType tests looking up types by their policy type
func TestRegistry_LookupByPolicyType(t *testing.T) {
	testCases := []struct {
		policyType    string
		expectedProto string
	}{
		{"user", "example.User"},
		{"app", "example.App"},
		{"resource", "example.Resource"},
		{"grant", "example.Grant"},
		{"config", "example.Config"},
	}

	for _, tc := range testCases {
		t.Run(tc.policyType, func(t *testing.T) {
			typeInfo, err := policy.LookupByPolicyType(policy.PolicyType(tc.policyType))
			require.NoError(t, err, "Should find type for policy type: %s", tc.policyType)
			assert.Equal(t, tc.policyType, string(typeInfo.PolicyType))
			assert.Contains(t, string(typeInfo.ProtoFullName), tc.expectedProto)
			assert.NotNil(t, typeInfo.NewFunc)

			// Verify we can create an instance
			instance := typeInfo.NewFunc()
			require.NotNil(t, instance)

			// Verify the instance has the correct type
			assert.Contains(t, string(instance.ProtoReflect().Descriptor().FullName()), tc.expectedProto)
		})
	}
}

// TestRegistry_LookupByGroupName tests looking up types by shared policy group.
func TestRegistry_LookupByGroupName(t *testing.T) {
	typeInfos, err := policy.LookupByGroupName("apps")
	require.NoError(t, err)
	require.Len(t, typeInfos, 1)

	typeInfo := typeInfos[0]
	assert.Equal(t, policy.PolicyType("app"), typeInfo.PolicyType)
	assert.Equal(t, policy.GroupName("apps"), typeInfo.GroupName)
	assert.Equal(t, []string{"id"}, typeInfo.KeyFields)
	assert.Equal(t, protoreflect.FullName("example.App"), typeInfo.ProtoFullName)
}

// TestGroupedPolicyObject verifies objects with group_name implement the grouped policy interface.
func TestGroupedPolicyObject(t *testing.T) {
	app := &App{Id: "app1"}

	grouped, ok := any(app).(policy.GroupedPolicyObject)
	require.True(t, ok)
	assert.Equal(t, policy.GroupName("apps"), grouped.PolicyGroupName())
	assert.Equal(t, []string{"id"}, grouped.GetPolicyKey())
}

// TestRegistry_LookupByProtoName tests looking up types by their proto full name
func TestRegistry_LookupByProtoName(t *testing.T) {
	testCases := []struct {
		protoName      protoreflect.FullName
		expectedPolicy string
	}{
		{"example.User", "user"},
		{"example.App", "app"},
		{"example.Resource", "resource"},
		{"example.Grant", "grant"},
		{"example.Config", "config"},
	}

	for _, tc := range testCases {
		t.Run(string(tc.protoName), func(t *testing.T) {
			typeInfo, err := policy.LookupByProtoName(tc.protoName)
			require.NoError(t, err, "Should find type for proto name: %s", tc.protoName)
			assert.Equal(t, tc.expectedPolicy, string(typeInfo.PolicyType))
			assert.Equal(t, tc.protoName, typeInfo.ProtoFullName)
			assert.NotNil(t, typeInfo.NewFunc)
		})
	}
}

// TestRegistry_AllPolicyTypes tests listing all registered policy types
func TestRegistry_AllPolicyTypes(t *testing.T) {
	allTypes := policy.AllPolicyTypes()

	expectedTypes := []policy.PolicyType{"user", "app", "resource", "grant", "config"}

	// Check that all expected types are present
	for _, expected := range expectedTypes {
		assert.Contains(t, allTypes, expected, "Registry should contain policy type: %s", expected)
	}

	// Registry should have at least our expected types
	// (might have more from other packages)
	assert.GreaterOrEqual(t, len(allTypes), len(expectedTypes))
}

// TestRegistry_AllProtoNames tests listing all registered proto full names
func TestRegistry_AllProtoNames(t *testing.T) {
	allNames := policy.AllProtoNames()

	expectedNames := []protoreflect.FullName{
		"example.User",
		"example.App",
		"example.Resource",
		"example.Grant",
		"example.Config",
	}

	// Check that all expected names are present
	for _, expected := range expectedNames {
		assert.Contains(t, allNames, expected, "Registry should contain proto name: %s", expected)
	}

	// Registry should have at least our expected types
	assert.GreaterOrEqual(t, len(allNames), len(expectedNames))
}

// TestRegistry_Count tests the registry count
func TestRegistry_Count(t *testing.T) {
	count := policy.Count()

	// Should have at least our 5 example types
	assert.GreaterOrEqual(t, count, 5)

	// Sanity check - shouldn't be absurdly large
	assert.LessOrEqual(t, count, 1000)
}

// TestRegistry_NewFuncCreatesCorrectType tests that NewFunc creates the correct type
func TestRegistry_NewFuncCreatesCorrectType(t *testing.T) {
	testCases := []struct {
		policyType string
		assertFunc func(*testing.T, interface{})
	}{
		{
			"user",
			func(t *testing.T, msg interface{}) {
				user, ok := msg.(*User)
				require.True(t, ok, "NewFunc should create *User")
				assert.NotNil(t, user)
			},
		},
		{
			"app",
			func(t *testing.T, msg interface{}) {
				app, ok := msg.(*App)
				require.True(t, ok, "NewFunc should create *App")
				assert.NotNil(t, app)
			},
		},
		{
			"resource",
			func(t *testing.T, msg interface{}) {
				resource, ok := msg.(*Resource)
				require.True(t, ok, "NewFunc should create *Resource")
				assert.NotNil(t, resource)
			},
		},
		{
			"grant",
			func(t *testing.T, msg interface{}) {
				grant, ok := msg.(*Grant)
				require.True(t, ok, "NewFunc should create *Grant")
				assert.NotNil(t, grant)
			},
		},
		{
			"config",
			func(t *testing.T, msg interface{}) {
				config, ok := msg.(*Config)
				require.True(t, ok, "NewFunc should create *Config")
				assert.NotNil(t, config)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.policyType, func(t *testing.T) {
			typeInfo, err := policy.LookupByPolicyType(policy.PolicyType(tc.policyType))
			require.NoError(t, err)

			instance := typeInfo.NewFunc()
			tc.assertFunc(t, instance)
		})
	}
}

// TestRegistry_LookupNonExistent tests looking up non-existent types
func TestRegistry_LookupNonExistent(t *testing.T) {
	t.Run("NonExistentPolicyType", func(t *testing.T) {
		_, err := policy.LookupByPolicyType("nonexistent")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("NonExistentProtoName", func(t *testing.T) {
		_, err := policy.LookupByProtoName("nonexistent.Type")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})
}

// TestRegistry_ParsePolicyIDUsesRegistry tests that PolicyID parsing uses the registry
func TestRegistry_ParsePolicyIDUsesRegistry(t *testing.T) {
	// Create a User PolicyID
	user := &User{
		TenantId: "tenant123",
		Id:       "user456",
	}
	userPolicyID := user.PolicyID()

	// Parse it back using the registry
	tenantID, parsed, err := policy.Parse(userPolicyID)
	require.NoError(t, err)
	require.NotNil(t, parsed)
	assert.Equal(t, "tenant123", tenantID)

	// Should be a User
	parsedUser, ok := parsed.(*User)
	require.True(t, ok, "Parsed message should be *User")
	assert.Equal(t, "tenant123", parsedUser.TenantId)
	assert.Equal(t, "user456", parsedUser.Id)
}

// TestRegistry_RoundTripAllTypes tests round-trip for all registered types
func TestRegistry_RoundTripAllTypes(t *testing.T) {
	testCases := []struct {
		name    string
		message policy.PolicyObject
	}{
		{"User", &User{TenantId: "t1", Id: "u1"}},
		{"App", &App{Id: "a1"}},
		{"Resource", &Resource{TenantId: "t1", AppId: "a1", ResourceTypeId: "rt1", Id: "r1"}},
		{"Grant", &Grant{TenantId: "t1", UserId: "u1", ResourceId: "r1"}},
		{"Config", &Config{Name: "cfg1"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create PolicyID
			original, err := policy.Make(tc.message)
			require.NoError(t, err)

			// Parse back using registry
			_, parsed, err := policy.Parse(original)
			require.NoError(t, err)

			// Create PolicyID again
			reconstructed, err := policy.Make(parsed.(policy.PolicyObject))
			require.NoError(t, err)

			// Should match original
			assert.Equal(t, original, reconstructed)
		})
	}
}

// TestRegistry_TypeInfoConsistency tests consistency between lookup methods
func TestRegistry_TypeInfoConsistency(t *testing.T) {
	// Get all policy types
	policyTypes := policy.AllPolicyTypes()

	for _, policyType := range policyTypes {
		// Skip types not from this example package
		typeInfoByPolicy, err := policy.LookupByPolicyType(policyType)
		if err != nil || !contains(string(typeInfoByPolicy.ProtoFullName), "example.") {
			continue
		}

		t.Run(string(policyType), func(t *testing.T) {
			// Lookup by policy type
			typeInfoByPolicy, err := policy.LookupByPolicyType(policyType)
			require.NoError(t, err)

			// Lookup by proto name
			typeInfoByProto, err := policy.LookupByProtoName(typeInfoByPolicy.ProtoFullName)
			require.NoError(t, err)

			// Both should return the same information
			assert.Equal(t, typeInfoByPolicy.PolicyType, typeInfoByProto.PolicyType)
			assert.Equal(t, typeInfoByPolicy.ProtoFullName, typeInfoByProto.ProtoFullName)

			// NewFunc should create the same type
			instance1 := typeInfoByPolicy.NewFunc()
			instance2 := typeInfoByProto.NewFunc()

			assert.Equal(t,
				instance1.ProtoReflect().Descriptor().FullName(),
				instance2.ProtoReflect().Descriptor().FullName(),
			)
		})
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
