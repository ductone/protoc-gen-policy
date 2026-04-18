package example

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ductone/protoc-gen-policy/policy"
)

// TestPolicyResource_WithPropertyOptions tests using PropertyOption helpers
func TestPolicyResource_WithPropertyOptions(t *testing.T) {
	user := &User{
		TenantId:     "tenant123",
		Id:           "user456",
		Email:        "user@example.com",
		DisplayName:  "Test User",
		PasswordHash: "hashed",
		Ssn:          "123-45-6789",
	}

	t.Run("DefaultKeysOnly", func(t *testing.T) {
		resource := user.PolicyResource()
		require.NotNil(t, resource)

		props := resource.Properties.AsMap()
		// Should include key fields
		assert.Equal(t, "tenant123", props["tenant_id"])
		assert.Equal(t, "user456", props["id"])

		// Should NOT include other fields by default
		assert.NotContains(t, props, "email")
		assert.NotContains(t, props, "display_name")
		assert.NotContains(t, props, "password_hash")
		assert.NotContains(t, props, "ssn")
	})

	t.Run("WithBasicView", func(t *testing.T) {
		resource := user.PolicyResource(
			policy.WithString("email", user.Email),
			policy.WithString("display_name", user.DisplayName),
		)

		props := resource.Properties.AsMap()
		// Should include key fields
		assert.Equal(t, "tenant123", props["tenant_id"])
		assert.Equal(t, "user456", props["id"])

		// Should include basic view fields
		assert.Equal(t, "user@example.com", props["email"])
		assert.Equal(t, "Test User", props["display_name"])

		// Should NOT include sensitive fields
		assert.NotContains(t, props, "password_hash")
		assert.NotContains(t, props, "ssn")
	})

	t.Run("WithFullView", func(t *testing.T) {
		resource := user.PolicyResource(
			policy.WithString("email", user.Email),
			policy.WithString("display_name", user.DisplayName),
			policy.WithString("password_hash", user.PasswordHash),
			policy.WithString("ssn", user.Ssn),
		)

		props := resource.Properties.AsMap()
		// Should include ALL fields
		assert.Equal(t, "tenant123", props["tenant_id"])
		assert.Equal(t, "user456", props["id"])
		assert.Equal(t, "user@example.com", props["email"])
		assert.Equal(t, "Test User", props["display_name"])
		assert.Equal(t, "hashed", props["password_hash"])
		assert.Equal(t, "123-45-6789", props["ssn"])
	})
}

// TestPolicySubject_WithPropertyOptions tests using PropertyOption helpers with Subject
func TestPolicySubject_WithPropertyOptions(t *testing.T) {
	user := &User{
		TenantId:    "tenant123",
		Id:          "user456",
		Email:       "user@example.com",
		DisplayName: "Test User",
	}

	t.Run("DefaultKeysOnly", func(t *testing.T) {
		subject := user.PolicySubject()
		require.NotNil(t, subject)

		props := subject.Properties.AsMap()
		assert.Equal(t, "tenant123", props["tenant_id"])
		assert.Equal(t, "user456", props["id"])
		assert.NotContains(t, props, "email")
	})

	t.Run("WithAdditionalProperties", func(t *testing.T) {
		subject := user.PolicySubject(
			policy.WithString("email", user.Email),
			policy.WithString("display_name", user.DisplayName),
		)

		props := subject.Properties.AsMap()
		assert.Equal(t, "user@example.com", props["email"])
		assert.Equal(t, "Test User", props["display_name"])
	})
}

// TestPropertyOptions_AllTypes tests all PropertyOption helper functions
func TestPropertyOptions_AllTypes(t *testing.T) {
	resource := &Resource{
		TenantId:       "tenant123",
		AppId:          "app456",
		ResourceTypeId: "type789",
		Id:             "resource012",
		Name:           "Test Resource",
		Description:    "A test resource",
		Metadata:       map[string]string{"key": "value"},
		InternalToken:  "secret-token",
	}

	t.Run("MultiplePropertyTypes", func(t *testing.T) {
		policyResource := resource.PolicyResource(
			policy.WithString("name", resource.Name),
			policy.WithString("description", resource.Description),
			policy.WithBool("is_active", true),
			policy.WithInt64("created_at", 1234567890),
			policy.WithFloat64("score", 98.5),
			policy.WithStringSlice("tags", []string{"tag1", "tag2", "tag3"}),
		)

		props := policyResource.Properties.AsMap()

		// Check all property types
		assert.Equal(t, "Test Resource", props["name"])
		assert.Equal(t, "A test resource", props["description"])
		assert.Equal(t, true, props["is_active"])
		// Note: structpb converts int64 to float64
		assert.Equal(t, float64(1234567890), props["created_at"])
		assert.Equal(t, 98.5, props["score"])

		tags, ok := props["tags"].([]interface{})
		require.True(t, ok)
		assert.Len(t, tags, 3)
		assert.Equal(t, "tag1", tags[0])
		assert.Equal(t, "tag2", tags[1])
		assert.Equal(t, "tag3", tags[2])
	})

	t.Run("IntAndFloatSlices", func(t *testing.T) {
		policyResource := resource.PolicyResource(
			policy.WithInt64Slice("version_history", []int64{1, 2, 3, 4, 5}),
			policy.WithFloat64Slice("scores", []float64{1.1, 2.2, 3.3}),
		)

		props := policyResource.Properties.AsMap()

		versions, ok := props["version_history"].([]interface{})
		require.True(t, ok)
		assert.Len(t, versions, 5)

		scores, ok := props["scores"].([]interface{})
		require.True(t, ok)
		assert.Len(t, scores, 3)
	})

	t.Run("PolicyIDSlice", func(t *testing.T) {
		relatedIds := []string{
			"user:tenant123:id=user1",
			"user:tenant123:id=user2",
			"user:tenant123:id=user3",
		}

		policyResource := resource.PolicyResource(
			policy.WithPolicyIDSlice("related_users", relatedIds),
		)

		props := policyResource.Properties.AsMap()

		ids, ok := props["related_users"].([]interface{})
		require.True(t, ok)
		assert.Len(t, ids, 3)
		assert.Equal(t, relatedIds[0], ids[0])
	})
}

// TestPropertyOptions_Overwrite tests that later options can overwrite earlier ones
func TestPropertyOptions_Overwrite(t *testing.T) {
	user := &User{
		TenantId: "tenant123",
		Id:       "user456",
	}

	resource := user.PolicyResource(
		policy.WithString("custom_field", "original"),
		policy.WithString("custom_field", "overwritten"),
	)

	props := resource.Properties.AsMap()
	assert.Equal(t, "overwritten", props["custom_field"])
}

// TestPropertyOptions_CustomFunction tests that custom option functions work
func TestPropertyOptions_CustomFunction(t *testing.T) {
	user := &User{
		TenantId: "tenant123",
		Id:       "user456",
	}

	// Custom option function
	addCustomData := func(props map[string]interface{}) {
		props["custom_timestamp"] = int64(999999)
		props["custom_flag"] = true
		props["custom_nested"] = map[string]interface{}{
			"nested_key": "nested_value",
		}
	}

	resource := user.PolicyResource(
		policy.PropertyOption(addCustomData),
	)

	props := resource.Properties.AsMap()
	// Note: structpb converts int64 to float64
	assert.Equal(t, float64(999999), props["custom_timestamp"])
	assert.Equal(t, true, props["custom_flag"])

	nested, ok := props["custom_nested"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "nested_value", nested["nested_key"])
}

// TestPropertyOptions_EmptyOptions tests that empty options work correctly
func TestPropertyOptions_EmptyOptions(t *testing.T) {
	user := &User{
		TenantId: "tenant123",
		Id:       "user456",
	}

	// Call with no options - should just have keys
	resource := user.PolicyResource()
	props := resource.Properties.AsMap()
	assert.Len(t, props, 2) // Just tenant_id and id

	// Call with empty slice
	resource2 := user.PolicyResource([]policy.PropertyOption{}...)
	props2 := resource2.Properties.AsMap()
	assert.Len(t, props2, 2)
}
