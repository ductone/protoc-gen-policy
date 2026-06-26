# protoc-gen-policy

A protoc plugin that generates policy-aware helpers for annotated Protobuf messages. Given a message annotated with `(policy.v1.msg)`, the plugin emits code to:

- Build a typed `PolicyID` — a self-describing string identifier encoding policy type, optional tenant, and the composite primary key.
- Round-trip messages to/from their `PolicyID`.
- Convert messages to AuthZEN-compatible `Resource` / `Subject` entities.
- Register the type so it can be looked up by policy name or proto full name at runtime.

## Usage

### 1. Annotate a message

```protobuf
syntax = "proto3";

import "policy/v1/options.proto";

message User {
  option (policy.v1.msg) = {
    enabled: true
    name: "user"              // policy type name
    key_fields: ["tenant_id", "id"]  // composite primary key
  };

  string tenant_id = 1;
  string id = 2;
  string email = 3;
}

// Single-tenant: omit tenant_id from key_fields.
message App {
  option (policy.v1.msg) = {
    enabled: true
    name: "app"
    group_name: "apps"       // optional shared policy group
    key_fields: ["id"]
  };

  string id = 1;
  string name = 2;
}
```

### 2. Generate

```bash
protoc --policy_out=. --policy_opt=paths=source_relative your_file.proto
```

### 3. Use generated methods

```go
user := &User{TenantId: "tenant123", Id: "user456"}

id := user.PolicyID()
// user:tenant123:id=user456

resource := user.PolicyResource()  // AuthZEN Resource
subject  := user.PolicySubject()   // AuthZEN Subject
```

## `PolicyID` format

```
<policy_type>:<tenant_id>:<key1=value1;key2=value2;...>
```

- `policy_type` comes from the `name` field of the annotation.
- `tenant_id` is included as an empty segment when a message has no tenant (e.g. `app::id=app789`).
- Key fields are sorted alphabetically for a deterministic encoding.
- Special characters (`:`, `=`, `;`, `\`) in values are backslash-escaped.

Example round-trip:

```go
id := user.PolicyID()

policyType, tenantID, keys, err := id.Parts()
// policyType == "user", tenantID == "tenant123", keys == map[id:user456 tenant_id:tenant123]

_, msg, err := policy.Parse(id)
restored := msg.(*User)
```

## Annotation reference

`(policy.v1.msg)` fields:

| Field | Type | Purpose |
|---|---|---|
| `enabled` | `bool` | Turn generation on for this message. |
| `name` | `string` | Unique policy type name (e.g. `user`, `app`). |
| `key_fields` | `repeated string` | Ordered composite key. Include `tenant_id` here to scope the type per tenant. |
| `group_name` | `string` | Optional shared policy group name for grouped policy evaluation. |

## Registry

All policy-enabled types self-register at init via a blank import of the generated package:

```go
import _ "your/package"

typeInfo, _ := policy.LookupByPolicyName("user")
typeInfo, _ := policy.LookupByProtoName("your.package.User")
names := policy.AllPolicyTypes()
```

## Project layout

- `policy/` — runtime library consumed by generated code and callers (`PolicyID`, registry, property options, parsing).
- `pb/` — generated Go code for the plugin's own proto definitions (`policy/v1/options.proto`).
- `protos/` — plugin-facing `.proto` definitions (annotations + any shared messages).
- `internal/pgpolicy/` — code-generation templates and logic.
- `service/` — optional policy service integration.
- `example/` — a small example module exercising the generator.
- `main.go` — the `protoc-gen-policy` plugin entry point.

## License

`protoc-gen-policy` is licensed under the Apache License 2.0. See [LICENSE](LICENSE) for the full license text.
