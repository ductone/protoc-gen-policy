package policy

import (
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
)

// PolicyID is a typed string that represents a unique identifier scoped for policy usage
type PolicyID string

func (p PolicyID) String() string {
	return string(p)
}

func (p PolicyID) IsZero() bool {
	return p == ""
}

// Parts returns the parsed components of a PolicyID
// Returns: policyType, tenantID, keyMap, error
func (p PolicyID) Parts() (PolicyType, string, map[string]string, error) {
	policyType, tenantID, keyMap, err := ParseParts(p)
	return policyType, tenantID, keyMap, err
}

func (p PolicyID) MustTenantID() string {
	_, tenantID, _, err := p.Parts()
	if err != nil {
		panic(err)
	}
	return tenantID
}

func (p PolicyID) PolicyType() (PolicyType, error) {
	policyType, _, _, err := p.Parts()
	if err != nil {
		return "", err
	}
	return policyType, nil
}

// escapeValueTo escapes special characters (=, ;, :, \) in field values
func escapeValueTo(b *strings.Builder, value string) error {
	b.Grow(len(value) * 2)

	for _, r := range value {
		var err error
		switch r {
		case '\\':
			_, err = b.WriteString("\\\\")
		case ':':
			_, err = b.WriteString("\\:")
		case '=':
			_, err = b.WriteString("\\=")
		case ';':
			_, err = b.WriteString("\\;")
		default:
			_, err = b.WriteRune(r)
		}
		if err != nil {
			return fmt.Errorf("failed to escape value: %w", err)
		}
	}
	return nil
}

// unescapeValueTo reverses the escaping
func unescapeValueTo(b *strings.Builder, value string) {
	b.Grow(len(value))

	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+1 < len(value) {
			next := value[i+1]
			switch next {
			case '\\', ':', '=', ';':
				b.WriteByte(next)
				i++ // skip the next character
			default:
				// Not a recognized escape sequence, write the backslash as-is
				b.WriteByte('\\')
			}
		} else {
			b.WriteByte(value[i])
		}
	}
}

// splitUnescaped splits a string on the given delimiter, but only on unescaped instances
func splitUnescaped(s string, delimiter rune) []string {
	var result []string
	var current strings.Builder

	for i := 0; i < len(s); i++ {
		r := rune(s[i])
		if r == '\\' && i+1 < len(s) {
			// This is an escape character, include it and the next character
			current.WriteRune(r)
			i++
			if i < len(s) {
				current.WriteRune(rune(s[i]))
			}
		} else if r == delimiter {
			// This is an unescaped delimiter
			result = append(result, current.String())
			current.Reset()
		} else {
			current.WriteRune(r)
		}
	}

	// Add the last part
	result = append(result, current.String())
	return result
}

// convertToString converts any scalar value to string
func convertToString(v any) (string, error) {
	switch val := v.(type) {
	case string:
		return val, nil
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", val), nil
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val), nil
	case float32, float64:
		return fmt.Sprintf("%g", val), nil
	case bool:
		return fmt.Sprintf("%t", val), nil
	case []byte:
		return string(val), nil
	default:
		return "", fmt.Errorf("policyid: unsupported field type: %T", v)
	}
}

// MakeFromParts creates a PolicyID from its component parts
// Format: <policy_type>:<tenant_id>:<key1=val1;key2=val2;...>
// If tenant_id is empty, it will still be included as an empty segment
// The fields map accepts scalar values (string, int, bool, float, etc.) which are converted to strings
func MakeFromParts(policyType PolicyType, tenantID string, fields map[string]any) (PolicyID, error) {
	var b strings.Builder
	var err error

	if policyType == "" {
		return "", fmt.Errorf("policyid: policy_type not set")
	}
	if err = escapeValueTo(&b, string(policyType)); err != nil {
		return "", err
	}
	if _, err = b.WriteRune(':'); err != nil {
		return "", err
	}
	// tenant_id is optional - write empty string if not provided
	if err = escapeValueTo(&b, tenantID); err != nil {
		return "", err
	}
	if _, err = b.WriteRune(':'); err != nil {
		return "", err
	}

	// Key fields as key=value pairs separated by semicolons
	// Sort keys for deterministic output
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	first := true
	for _, key := range keys {
		if !first {
			if _, err = b.WriteRune(';'); err != nil {
				return "", err
			}
		}
		first = false

		if err = escapeValueTo(&b, key); err != nil {
			return "", err
		}
		if _, err = b.WriteRune('='); err != nil {
			return "", err
		}

		// Convert value to string
		strVal, err := convertToString(fields[key])
		if err != nil {
			return "", fmt.Errorf("policyid: field %q: %w", key, err)
		}

		if err = escapeValueTo(&b, strVal); err != nil {
			return "", err
		}
	}

	result := b.String()
	return PolicyID(result), nil
}

// MustMakeFromParts is like MakeFromParts but panics on error
func MustMakeFromParts(policyType PolicyType, tenantID string, fields map[string]any) PolicyID {
	policyid, err := MakeFromParts(policyType, tenantID, fields)
	if err != nil {
		panic(err)
	}
	return policyid
}

// Make creates a PolicyID from a proto message using reflection
func Make(o PolicyObject) (PolicyID, error) {
	// Get the policy type from the annotation
	policyTypeName, err := GetPolicyName(o)
	if err != nil {
		return "", fmt.Errorf("policyid: failed to get policy type: %w", err)
	}
	if policyTypeName == "" {
		return "", fmt.Errorf("policyid: %T: policy.v1.msg annotation not found or name not set", o)
	}
	policyType := PolicyType(policyTypeName)

	// Get policy key information
	keyFields, err := GetPolicyKey(o)
	if err != nil {
		return "", fmt.Errorf("policyid: %w", err)
	}

	// Get tenant_id if available (optional)
	tenantID := ""
	if tenantIDVals, err := GetByName(o, []string{"tenant_id"}); err == nil && len(tenantIDVals) > 0 {
		tenantID = tenantIDVals[0]
	}

	// Get key field values
	keyVals, err := GetByName(o, keyFields)
	if err != nil {
		return "", fmt.Errorf("policyid: %T: failed to get key values: %w", o, err)
	}

	// Build map of fields
	fields := make(map[string]any)
	for i, fieldName := range keyFields {
		fields[fieldName] = keyVals[i]
	}

	return MakeFromParts(policyType, tenantID, fields)
}

// MustMake is like Make but panics on error
func MustMake(o PolicyObject) PolicyID {
	policyid, err := Make(o)
	if err != nil {
		panic(err)
	}
	return policyid
}

// ParseParts parses a PolicyID and returns its components
// Returns: policyType, tenantID, keyMap, error
func ParseParts(policyid PolicyID) (PolicyType, string, map[string]string, error) {
	parts := splitUnescaped(string(policyid), ':')
	if len(parts) != 3 {
		return "", "", nil, fmt.Errorf("policyid: invalid format, expected 3 colon-separated parts, got %d", len(parts))
	}

	// Unescape policy type
	var policyTypeBuilder strings.Builder
	unescapeValueTo(&policyTypeBuilder, parts[0])
	policyType := PolicyType(policyTypeBuilder.String())

	// Unescape tenant_id (can be empty)
	var tenantIDBuilder strings.Builder
	unescapeValueTo(&tenantIDBuilder, parts[1])
	tenantID := tenantIDBuilder.String()

	// Parse key=value pairs
	keyMap := make(map[string]string)
	if parts[2] != "" {
		keyPairs := splitUnescaped(parts[2], ';')
		for _, pair := range keyPairs {
			kvParts := splitUnescaped(pair, '=')
			if len(kvParts) != 2 {
				return "", "", nil, fmt.Errorf("policyid: invalid key pair format: %s", pair)
			}
			var keyBuilder, valBuilder strings.Builder
			unescapeValueTo(&keyBuilder, kvParts[0])
			unescapeValueTo(&valBuilder, kvParts[1])
			keyMap[keyBuilder.String()] = valBuilder.String()
		}
	}

	return policyType, tenantID, keyMap, nil
}

// Parse parses a PolicyID string and returns a proto message with the fields set
func Parse(policyid PolicyID) (string, proto.Message, error) {
	policyType, tenantID, keyMap, err := ParseParts(policyid)
	if err != nil {
		return "", nil, err
	}

	// Look up the type in the registry
	typeInfo, err := LookupByPolicyType(policyType)
	if err != nil {
		return "", nil, fmt.Errorf("policyid: %w", err)
	}

	// Create a new instance of the message
	msg := typeInfo.NewFunc()

	// Set key fields from the map
	for fieldName, fieldValue := range keyMap {
		if err := SetByName(msg, []string{fieldName}, []string{fieldValue}); err != nil {
			return "", nil, fmt.Errorf("policyid: failed to set key field %s: %w", fieldName, err)
		}
	}

	return tenantID, msg, nil
}

// MakeFromString validates and creates a PolicyID from a string
func MakeFromString(s string) (PolicyID, error) {
	id := PolicyID(s)
	_, _, _, err := ParseParts(id)
	if err != nil {
		return "", fmt.Errorf("policyid: failed to parse: %w", err)
	}
	return id, nil
}
