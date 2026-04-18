package policy

// PropertyOption is a function that adds properties to a map.
// Used with generated PolicyResource() and PolicySubject() methods.
type PropertyOption func(map[string]interface{})

// WithString adds a string property.
func WithString(key, value string) PropertyOption {
	return func(props map[string]interface{}) {
		props[key] = value
	}
}

// WithStringSlice adds a string slice property.
func WithStringSlice(key string, value []string) PropertyOption {
	return func(props map[string]interface{}) {
		// Convert []string to []interface{} for structpb compatibility
		ifaces := make([]interface{}, len(value))
		for i, v := range value {
			ifaces[i] = v
		}
		props[key] = ifaces
	}
}

// WithInt64 adds an int64 property.
func WithInt64(key string, value int64) PropertyOption {
	return func(props map[string]interface{}) {
		props[key] = value
	}
}

// WithInt64Slice adds an int64 slice property.
func WithInt64Slice(key string, value []int64) PropertyOption {
	return func(props map[string]interface{}) {
		// Convert []int64 to []interface{} for structpb compatibility
		ifaces := make([]interface{}, len(value))
		for i, v := range value {
			ifaces[i] = v
		}
		props[key] = ifaces
	}
}

// WithBool adds a bool property.
func WithBool(key string, value bool) PropertyOption {
	return func(props map[string]interface{}) {
		props[key] = value
	}
}

// WithFloat64 adds a float64 property.
func WithFloat64(key string, value float64) PropertyOption {
	return func(props map[string]interface{}) {
		props[key] = value
	}
}

// WithFloat64Slice adds a float64 slice property.
func WithFloat64Slice(key string, value []float64) PropertyOption {
	return func(props map[string]interface{}) {
		// Convert []float64 to []interface{} for structpb compatibility
		ifaces := make([]interface{}, len(value))
		for i, v := range value {
			ifaces[i] = v
		}
		props[key] = ifaces
	}
}

// WithPolicyIDSlice adds a slice of PolicyID strings as a property.
// Useful for relationships like manager_ids, roles, etc.
func WithPolicyIDSlice(key string, value []string) PropertyOption {
	return func(props map[string]interface{}) {
		// Convert []string to []interface{} for structpb compatibility
		ifaces := make([]interface{}, len(value))
		for i, v := range value {
			ifaces[i] = v
		}
		props[key] = ifaces
	}
}
