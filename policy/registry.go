package policy

import (
	"fmt"
	"sync"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// TypeInfo contains information about a registered policy type
type TypeInfo struct {
	// PolicyType is the short policy type (e.g., "user", "app")
	PolicyType PolicyType

	// GroupName is the optional shared policy group name.
	GroupName GroupName

	// KeyFields is the ordered list of fields used to build policy IDs.
	KeyFields []string

	// ProtoFullName is the full proto name (e.g., "c1.models.user.v1.User")
	ProtoFullName protoreflect.FullName

	// NewFunc creates a new instance of this proto type
	NewFunc func() proto.Message
}

// Registry maintains mappings between policy types and proto types
type Registry struct {
	mu           sync.RWMutex
	byPolicyType map[PolicyType]*TypeInfo
	byGroupName  map[GroupName][]*TypeInfo
	byProtoName  map[protoreflect.FullName]*TypeInfo
}

var globalRegistry = &Registry{
	byPolicyType: make(map[PolicyType]*TypeInfo),
	byGroupName:  make(map[GroupName][]*TypeInfo),
	byProtoName:  make(map[protoreflect.FullName]*TypeInfo),
}

// Register registers a new policy type in the global registry.
// This should be called from generated init() functions.
// Returns an error if the policy name is already registered.
func Register(info *TypeInfo) error {
	return globalRegistry.register(info)
}

// MustRegister is like Register but panics on error.
// Use this in generated init() functions for fail-fast behavior.
func MustRegister(info *TypeInfo) {
	if err := Register(info); err != nil {
		panic(err)
	}
}

func (r *Registry) register(info *TypeInfo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check for duplicate policy type
	if existing, ok := r.byPolicyType[info.PolicyType]; ok {
		return fmt.Errorf("policy type %q already registered for proto type %s (attempted to register %s)",
			info.PolicyType, existing.ProtoFullName, info.ProtoFullName)
	}

	// Check for duplicate proto name
	if existing, ok := r.byProtoName[info.ProtoFullName]; ok {
		return fmt.Errorf("proto type %s already registered with policy type %q (attempted to register with %q)",
			info.ProtoFullName, existing.PolicyType, info.PolicyType)
	}

	r.byPolicyType[info.PolicyType] = info
	if info.GroupName != "" {
		r.byGroupName[info.GroupName] = append(r.byGroupName[info.GroupName], info)
	}
	r.byProtoName[info.ProtoFullName] = info

	return nil
}

// LookupByPolicyType looks up a type by its policy type (e.g., "user")
func LookupByPolicyType(policyType PolicyType) (*TypeInfo, error) {
	return globalRegistry.lookupByPolicyType(policyType)
}

func (r *Registry) lookupByPolicyType(policyType PolicyType) (*TypeInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	info, ok := r.byPolicyType[policyType]
	if !ok {
		return nil, fmt.Errorf("policy type %q not found in registry", policyType)
	}
	return info, nil
}

// LookupByProtoName looks up a type by its full proto name (e.g., "c1.models.user.v1.User")
func LookupByProtoName(protoName protoreflect.FullName) (*TypeInfo, error) {
	return globalRegistry.lookupByProtoName(protoName)
}

func (r *Registry) lookupByProtoName(protoName protoreflect.FullName) (*TypeInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	info, ok := r.byProtoName[protoName]
	if !ok {
		return nil, fmt.Errorf("proto name %q not found in registry", protoName)
	}
	return info, nil
}

// LookupByGroupName looks up types by shared policy group name.
func LookupByGroupName(groupName GroupName) ([]*TypeInfo, error) {
	return globalRegistry.lookupByGroupName(groupName)
}

func (r *Registry) lookupByGroupName(groupName GroupName) ([]*TypeInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	infos, ok := r.byGroupName[groupName]
	if !ok {
		return nil, fmt.Errorf("policy group %q not found in registry", groupName)
	}
	return append([]*TypeInfo(nil), infos...), nil
}

// AllPolicyTypes returns all registered policy types
func AllPolicyTypes() []PolicyType {
	return globalRegistry.allPolicyTypes()
}

func (r *Registry) allPolicyTypes() []PolicyType {
	r.mu.RLock()
	defer r.mu.RUnlock()

	types := make([]PolicyType, 0, len(r.byPolicyType))
	for policyType := range r.byPolicyType {
		types = append(types, policyType)
	}
	return types
}

// AllProtoNames returns all registered proto full names
func AllProtoNames() []protoreflect.FullName {
	return globalRegistry.allProtoNames()
}

func (r *Registry) allProtoNames() []protoreflect.FullName {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]protoreflect.FullName, 0, len(r.byProtoName))
	for name := range r.byProtoName {
		names = append(names, name)
	}
	return names
}

// Count returns the number of registered types
func Count() int {
	return globalRegistry.count()
}

func (r *Registry) count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.byPolicyType)
}
