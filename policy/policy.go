package policy

import (
	"google.golang.org/protobuf/proto"

	pbpolicy "github.com/ductone/protoc-gen-policy/pb/policy/v1"
)

// PolicyType represents a policy entity type name
type PolicyType string

// GroupName represents a shared policy group name.
type GroupName string

// PolicyObject is the interface that all proto messages with policy support implement.
// This interface is satisfied by the generated PolicyResource/PolicySubject methods.
type PolicyObject interface {
	proto.Message

	// PolicyID returns the canonical PolicyID for this object
	PolicyID() PolicyID

	// PolicyType returns the entity type name
	PolicyType() PolicyType

	// PolicyResource converts to a policy Resource with optional additional properties
	PolicyResource(opts ...PropertyOption) *pbpolicy.Resource

	// PolicySubject converts to a policy Subject with optional additional properties
	PolicySubject(opts ...PropertyOption) *pbpolicy.Subject
}

// GroupedPolicyObject is implemented by policy objects that opt into grouped policy evaluation.
type GroupedPolicyObject interface {
	PolicyObject

	// PolicyGroupName returns the shared policy group name.
	PolicyGroupName() GroupName

	// GetPolicyKey returns the list of key fields for this object.
	GetPolicyKey() []string
}
