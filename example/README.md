# Example

A small self-contained demonstration of `protoc-gen-policy`. The `example.proto` defines five message shapes that exercise the interesting annotation patterns; `example_test.go` round-trips each one through the generator.

## Messages and their `PolicyID` shape

| Message | Keys | `PolicyID()` returns |
|---|---|---|
| `User` — multi-tenant | `tenant_id`, `id` | `user:tenant123:id=user456;tenant_id=tenant123` |
| `App` — single-tenant | `id` | `app::id=app789` |
| `Resource` — composite key | `tenant_id`, `app_id`, `resource_type_id`, `id` | `resource:tenant123:app_id=app456;id=res012;resource_type_id=type789` |
| `Grant` — relationship entity | `tenant_id`, `user_id`, `resource_id` | `grant:tenant123:resource_id=resource789;user_id=user456` |
| `Config` — global | `name` | `config::name=max_connections` |

Key fields are sorted alphabetically in the serialized form for deterministic output.

## Generated methods

For each annotated message the plugin emits:

| Method | Purpose |
|---|---|
| `PolicyID() policy.PolicyID` | Canonical serialized identifier. |
| `PolicyType() policy.PolicyType` | The `name` from the annotation. |
| `GetPolicyKey() []string` | The declared `key_fields`. |
| `PolicyResource(opts...) *authzen.Resource` | AuthZEN resource view. |
| `PolicySubject(opts...) *authzen.Subject` | AuthZEN subject view. |

## Round-trip

```go
user := &User{TenantId: "tenant123", Id: "user456"}

id := user.PolicyID()

policyType, msg, err := policy.Parse(id)
restored := msg.(*User)

assert.Equal(t, id, restored.PolicyID())
```

## Registry

All annotated types self-register at init time via the generated file's `init()`:

```go
import _ "github.com/ductone/protoc-gen-policy/example"

info, _ := policy.LookupByPolicyType("user")
info, _ := policy.LookupByProtoName("example.User")
all := policy.AllPolicyTypes()
```

## Running the tests

```bash
go test ./...
```

Covers generation, key extraction, round-trip, multi-tenant vs single-tenant, composite keys, escaping of reserved characters, and registry lookups.

## Regenerating

```bash
make build   # rebuilds ./build/protoc-gen-policy
protoc -I=protos -I=example \
  --go_out=example --go_opt=paths=source_relative \
  --plugin=protoc-gen-policy=./build/protoc-gen-policy \
  --policy_out=example --policy_opt=paths=source_relative \
  example/example.proto
```
