package policy

import (
	"fmt"
	"strconv"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	descriptor "google.golang.org/protobuf/types/descriptorpb"

	policypb "github.com/ductone/protoc-gen-policy/pb/policy/v1"
)

// PolicyAnnotation represents the policy.v1.msg annotation
type PolicyAnnotation struct {
	Enabled   bool
	Name      string
	GroupName string
}

// GetPolicyAnnotation extracts the policy.v1.msg annotation from a proto message.
// Returns nil if the message doesn't have the annotation or if it's not enabled.
func GetPolicyAnnotation(msg PolicyObject) (*PolicyAnnotation, error) {
	desc := msg.ProtoReflect().Descriptor()
	opts, ok := desc.Options().(*descriptor.MessageOptions)
	if !ok {
		return nil, fmt.Errorf("prototools: %T: missing message options", msg)
	}

	// Check if the policy.v1.msg extension is present
	if !proto.HasExtension(opts, policypb.E_Msg) {
		return nil, nil // No policy annotation
	}

	// Get the extension value
	ext := proto.GetExtension(opts, policypb.E_Msg).(*policypb.MessageOptions)
	if ext == nil {
		return nil, nil
	}

	// Only return annotation if enabled
	if !ext.Enabled {
		return nil, nil
	}

	return &PolicyAnnotation{
		Enabled:   ext.Enabled,
		Name:      ext.Name,
		GroupName: ext.GroupName,
	}, nil
}

// GetPolicyName extracts just the policy name from the policy.v1.msg annotation.
// Returns empty string if the annotation is not present or not enabled.
func GetPolicyName(msg PolicyObject) (string, error) {
	ann, err := GetPolicyAnnotation(msg)
	if err != nil {
		return "", err
	}
	if ann == nil {
		return "", nil
	}
	return ann.Name, nil
}

// GetPolicyKey extracts the list of key fields from a proto message's policy.v1.msg annotation.
// This is used to determine which fields compose the composite primary key of the message.
// Returns the list of field names in order.
func GetPolicyKey(msg proto.Message) ([]string, error) {
	opts, ok := msg.ProtoReflect().Descriptor().Options().(*descriptor.MessageOptions)
	if !ok {
		return nil, fmt.Errorf("prototools: %T: missing message options", msg)
	}

	if !proto.HasExtension(opts, policypb.E_Msg) {
		return nil, fmt.Errorf("prototools: %T: missing policy extension", msg)
	}

	ext := proto.GetExtension(opts, policypb.E_Msg).(*policypb.MessageOptions)
	if ext == nil {
		return nil, fmt.Errorf("prototools: %T: policy extension is nil", msg)
	}

	if len(ext.KeyFields) == 0 {
		return nil, fmt.Errorf("prototools: %T: no key_fields defined in policy annotation", msg)
	}

	return ext.KeyFields, nil
}

// stringToScalar safely converts a string to a protoreflect.Value based on field kind
func stringToScalar(field protoreflect.FieldDescriptor, value string) (protoreflect.Value, error) {
	kind := field.Kind()
	switch kind {
	case protoreflect.BoolKind:
		if value == "true" || value == "1" {
			return protoreflect.ValueOfBool(true), nil
		} else if value == "false" || value == "0" {
			return protoreflect.ValueOfBool(false), nil
		}
		return protoreflect.Value{}, fmt.Errorf("invalid bool value: %s", value)
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		i, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return protoreflect.Value{}, err
		}
		return protoreflect.ValueOfInt32(int32(i)), nil
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		i, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return protoreflect.Value{}, err
		}
		return protoreflect.ValueOfInt64(i), nil
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		u, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return protoreflect.Value{}, err
		}
		return protoreflect.ValueOfUint32(uint32(u)), nil
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		u, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return protoreflect.Value{}, err
		}
		return protoreflect.ValueOfUint64(u), nil
	case protoreflect.FloatKind:
		f, err := strconv.ParseFloat(value, 32)
		if err != nil {
			return protoreflect.Value{}, err
		}
		return protoreflect.ValueOfFloat32(float32(f)), nil
	case protoreflect.DoubleKind:
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return protoreflect.Value{}, err
		}
		return protoreflect.ValueOfFloat64(f), nil
	case protoreflect.StringKind:
		return protoreflect.ValueOfString(value), nil
	case protoreflect.BytesKind:
		return protoreflect.ValueOfBytes([]byte(value)), nil
	case protoreflect.EnumKind:
		enumDesc := field.Enum()
		enumValue := enumDesc.Values().ByName(protoreflect.Name(value))
		if enumValue != nil {
			return protoreflect.ValueOfEnum(enumValue.Number()), nil
		}
		// Try parsing as number if name lookup failed
		if num, err := strconv.ParseInt(value, 10, 32); err == nil {
			return protoreflect.ValueOfEnum(protoreflect.EnumNumber(num)), nil
		}
		return protoreflect.Value{}, fmt.Errorf("invalid enum value: %s", value)
	default:
		return protoreflect.Value{}, fmt.Errorf("unsupported scalar kind: %s", kind)
	}
}

// SetByName sets proto message fields by name using string values.
// This is the inverse of GetByName.
func SetByName(msg proto.Message, fieldNames []string, values []string) error {
	if len(fieldNames) != len(values) {
		return fmt.Errorf("prototools: fieldNames and values length mismatch: %d vs %d", len(fieldNames), len(values))
	}

	ref := msg.ProtoReflect()
	desc := ref.Descriptor()
	fd := desc.Fields()

	for i, name := range fieldNames {
		field := fd.ByName(protoreflect.Name(name))
		if field == nil {
			return fmt.Errorf("prototools: field '%s' not found on message %s", name, desc.Name())
		}

		// Check if field is a scalar type
		if !isScalarKind(field.Kind()) {
			return fmt.Errorf("prototools: field '%s' is not a scalar type (kind: %s)", name, field.Kind())
		}

		protoValue, err := stringToScalar(field, values[i])
		if err != nil {
			return fmt.Errorf("prototools: failed to convert string '%s' for field '%s': %w", values[i], name, err)
		}

		ref.Set(field, protoValue)
	}

	return nil
}

// isScalarKind checks if the given kind is a scalar type
func isScalarKind(kind protoreflect.Kind) bool {
	switch kind {
	case protoreflect.BoolKind,
		protoreflect.Int32Kind, protoreflect.Int64Kind,
		protoreflect.Uint32Kind, protoreflect.Uint64Kind,
		protoreflect.Sint32Kind, protoreflect.Sint64Kind,
		protoreflect.Fixed32Kind, protoreflect.Fixed64Kind,
		protoreflect.Sfixed32Kind, protoreflect.Sfixed64Kind,
		protoreflect.FloatKind, protoreflect.DoubleKind,
		protoreflect.StringKind, protoreflect.BytesKind,
		protoreflect.EnumKind:
		return true
	default:
		return false
	}
}

func GetByName(msg proto.Message, names ...[]string) ([]string, error) {
	ref := msg.ProtoReflect()
	desc := ref.Descriptor()
	fd := desc.Fields()

	// Flatten all names while preserving order
	var allNames []string
	for _, nameSlice := range names {
		allNames = append(allNames, nameSlice...)
	}

	// Get field values in the order provided
	rv := make([]string, 0, len(allNames))
	for _, name := range allNames {
		field := fd.ByName(protoreflect.Name(name))
		if field == nil {
			return nil, fmt.Errorf("prototools: field '%s' not found on message %s", name, desc.Name())
		}

		// Check if field is a scalar type
		if !isScalarKind(field.Kind()) {
			return nil, fmt.Errorf("prototools: field '%s' is not a scalar type (kind: %s)", name, field.Kind())
		}

		value := ref.Get(field)
		stringValue, err := scalarToString(field, value)
		if err != nil {
			return nil, fmt.Errorf("prototools: failed to convert field '%s' to string: %w", name, err)
		}

		rv = append(rv, stringValue)
	}

	return rv, nil
}

// scalarToString safely converts a scalar protoreflect.Value to string
func scalarToString(field protoreflect.FieldDescriptor, value protoreflect.Value) (string, error) {
	kind := field.Kind()
	switch kind {
	case protoreflect.BoolKind:
		return fmt.Sprintf("%t", value.Bool()), nil
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return fmt.Sprintf("%d", value.Int()), nil
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return fmt.Sprintf("%d", value.Int()), nil
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return fmt.Sprintf("%d", value.Uint()), nil
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return fmt.Sprintf("%d", value.Uint()), nil
	case protoreflect.FloatKind:
		return fmt.Sprintf("%g", value.Float()), nil
	case protoreflect.DoubleKind:
		return fmt.Sprintf("%g", value.Float()), nil
	case protoreflect.StringKind:
		return value.String(), nil
	case protoreflect.BytesKind:
		return string(value.Bytes()), nil
	case protoreflect.EnumKind:
		enumDesc := field.Enum()
		enumValue := enumDesc.Values().ByNumber(value.Enum())
		if enumValue == nil {
			return fmt.Sprintf("%d", value.Enum()), nil
		}
		return string(enumValue.Name()), nil
	default:
		return "", fmt.Errorf("unsupported scalar kind: %s", kind)
	}
}
