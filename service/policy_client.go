package service

import (
	"context"

	policypb "github.com/ductone/protoc-gen-policy/pb/policy/v1"
)

// PolicyClient wraps a PolicyServiceServer implementation for embedded use
type PolicyClient struct {
	server policypb.PolicyServiceServer
}

// NewPolicyClient creates a new policy client that wraps a server implementation
func NewPolicyClient(server policypb.PolicyServiceServer) *PolicyClient {
	return &PolicyClient{
		server: server,
	}
}

// AccessEvaluation performs a single authorization decision
func (c *PolicyClient) AccessEvaluation(ctx context.Context, req *policypb.AccessEvaluationRequest) (*policypb.AccessEvaluationResponse, error) {
	return c.server.AccessEvaluation(ctx, req)
}

// AccessEvaluations performs multiple authorization decisions (batching)
func (c *PolicyClient) AccessEvaluations(ctx context.Context, req *policypb.AccessEvaluationsRequest) (*policypb.AccessEvaluationsResponse, error) {
	return c.server.AccessEvaluations(ctx, req)
}

// SubjectSearch finds subjects with permissions
func (c *PolicyClient) SubjectSearch(ctx context.Context, req *policypb.SubjectSearchRequest) (*policypb.SubjectSearchResponse, error) {
	return c.server.SubjectSearch(ctx, req)
}

// ResourceSearch finds resources accessible to subjects
func (c *PolicyClient) ResourceSearch(ctx context.Context, req *policypb.ResourceSearchRequest) (*policypb.ResourceSearchResponse, error) {
	return c.server.ResourceSearch(ctx, req)
}

// ActionSearch finds actions available to subjects
func (c *PolicyClient) ActionSearch(ctx context.Context, req *policypb.ActionSearchRequest) (*policypb.ActionSearchResponse, error) {
	return c.server.ActionSearch(ctx, req)
}
