# Provider-neutral platform API

Open-source architecture proposal • Draft 0.9

## 1. Design objective

An organization can run any number of implementations of a software delivery contract and any number of instances of each implementation. Clients can list resources across those instances, address a specific object unambiguously, and create new work without knowing vendor URLs, credentials or native identifiers.

A contributor can add a provider independently of the core project. A new domain requires a published contract and semantics. A new instance of an existing implementation requires configuration only.

The core owns global identity, routing, authorization, operation tracking and a searchable index. Each backend owns its native resources and execution semantics. A domain may also have platform-owned objects, such as a release manifest assembled from several artifacts. Each field with multiple possible sources has an explicit owner or is a separately attributed observation.

**Scope.** This document covers the HTTP API, domain contracts, provider protocol, routing, persistence, security, fault handling and OSS governance. A developer portal is the primary client, so the API includes the contracts a portal needs (section 10). The document excludes the portal's own visual design and technology, workflow authoring, infrastructure modules and code. All named products are example integrations.

### Decisions in this draft

| Decision | Choice | Main consequence |
|---|---|---|
| Primary client | A developer portal in front of the API | The API supplies page summaries, action availability, form schemas and live status |
| Tenancy | One organization, many isolated tenants | Provider instances can be shared, so native scopes need exclusive ownership |
| Version 1 scope | Source control, CI, CD, release, infrastructure, artifacts and evidence | Contracts are designed together and delivered in four milestones |
| First milestone | Source control and CI | Two CI providers prove routing, delegation and recovery |
| Stage ownership | Provider-managed and platform-managed | One client-visible shape covers both modes |
| Execution identity | The actual user | Delegated grants become a core concept |
| Provider authentication | Every method an endpoint supports, including personal tokens | Instances list enabled methods in order; selection is explicit and recorded |
| Authorization | Hybrid RBAC and ABAC with custom roles | Roles grant, attributes narrow, and the platform enforces least privilege (section 6) |
| Teams | Identity provider and portal catalog | Each team has one membership source, and catalog additions that grant access need approval |
| Delegated administration | Application administrators manage their own application's access | Tenant administrators set what they may hand out |
| Visibility | Basic status by platform role; details need provider confirmation | Details stay out of the index, and restricted resources are hidden entirely |
| Catalog administration | Tenant administrators | They classify environments and approve protected ownership changes |
| No user delegation available | Operator policy per instance and capability, default reject | The identity mode is explicit and recorded |
| Long-lived authority | Vault inside the worker boundary | The core stores references, never provider tokens |
| Approvals | Decided in the platform | Production promotions and infrastructure applies prevent provider bypass by default; elsewhere each tenant chooses per environment (section 8) |
| Use of provider credentials | Needs evidence the core cannot forge | The vault checks a signed decision, the requester's intent token and, where required, approver assertions (section 6) |
| Component catalog | Authoritative in the portal's catalog | The API imports a validated copy and protects security-sensitive fields |
| Portal product | Undecided | The catalog feed and portal contract are product-neutral |
| Service creation | Outside version 1 | Version 1 starts from existing services |

### Tenancy

A tenant is an isolated business unit inside one organization. It owns applications, components, environments, bindings, policies and approval groups. The installation has one operator team that owns contracts, implementations and shared instances.

- A tenant token carries exactly one tenant. An installation operator uses a separate installation token that carries no tenant and cannot read tenant content. No token has both. A person who belongs to two tenants uses two tokens. A tenant is never chosen by a request header or body.
- An instance is either tenant-owned or shared. A shared instance is available to a tenant only through a **scope claim**: a GitHub organization, Jenkins folder, Argo CD project, Kargo project, Terraform Enterprise organization or registry namespace.
- Scope claims on one instance cannot overlap, including by path prefix. Publication rejects an overlap.
- A native object has one owning tenant across the installation. Another tenant can hold a read-only reference through an explicit share.
- Version 1 has no cross-tenant mutations or cross-tenant promotions.
- A **share** is created by an administrator of the owning tenant and accepted by an administrator of the receiving tenant. It names the resources, grants BASIC visibility only and has a mandatory expiry. Either side can revoke it, which takes effect within the read-path revocation window (section 6). Restricted resources cannot be shared. Both tenants' audit views record the share.

## 2. Architecture

```mermaid
flowchart TB
  Portal[Developer portal] -->|User-bound token| HTTP[Resource API]
  Clients[CLI and automation clients] --> HTTP
  HTTP --> Policy[Identity and policy]
  Policy --> Approvals[Approval engine]
  Approvals --> Ledger
  Policy --> Reads[Queries and relationships]
  Policy --> Router[Capability router]
  Reads --> Index[(Resource index)]
  Router --> Registry[(Instances and bindings)]
  Router --> Ledger[(Operations and outbox)]
  Router --> Signer[Decision signer]
  Workers[Private adapter workers] -->|Lease tasks and report results| WorkerAPI[Worker API]
  WorkerAPI --> Ledger
  Workers -->|Observations| Ingest[Observation API]
  Ingest --> Index
  Users[User browser] -->|Private enrollment| Vault[(Credential vault)]
  Workers -->|Short-lived provider credential| Vault
  Hooks[Provider webhooks] -->|Refresh hints| Workers
  Workers --> SCM[SCM instances]
  Workers --> CI[CI instances]
  Workers --> CD[CD and promotion instances]
  Workers --> Infra[Infrastructure instances]
  Workers --> More[Other registered implementations]
```

One logical API can run as a modular service with independent worker processes. A relational database can initially hold the registry, index, ledger and transactional outbox. Broker, orchestration engine, cloud, programming language and identity provider are deployment choices. The first release can support outbound HTTPS worker sessions as its single adapter transport. An additional transport must preserve the same semantics.

Private workers establish connections to a reachable internal API and call local providers. Private Terraform Enterprise, Kargo and Argo CD require no public listener. Network segments without a path to a shared private endpoint need an approved relay or an independent installation. No remote adapter can request an arbitrary destination from a client payload.

**Trust zones.** The core holds intent, routing and audit. A separate decision signer holds the only key that signs task decisions. The worker boundary holds provider credentials and provider network access. Keeping tokens out of the core protects their confidentiality, not their use, so the vault does not rely on the core alone to decide whether a credential may be used. It verifies the signed decision and evidence from the person or approvers that the core cannot create (section 6, "Decision signing and user intent"). A compromise of the core can therefore use only the authority of people whose unexpired intent it captures. A compromise of one worker zone exposes only the instances assigned to that zone. Use a separate zone, vault and worker identity for infrastructure instances.

**Workload authentication.** The core, decision signer, workers, vault and credential gateway authenticate each other with mutual TLS using workload identities, such as SPIFFE IDs issued per zone. Worker session tokens are bound to the client certificate (RFC 8705), so a stolen session token cannot be used from another workload. Every call between zones, including vault calls to the core, is mutually authenticated. No zone accepts a bearer credential alone.

## 3. Extension model

| Concept | Meaning | Example |
|---|---|---|
| Domain | Coherent vocabulary and lifecycle rules | CI |
| Kind | Versioned resource schema | PipelineRun |
| Capability | One typed operation on a kind | ci.pipeline-runs.create |
| Implementation | Adapter package implementing a subset of contracts | Jenkins adapter |
| Instance | Configured installation or account with an immutable identity | Jenkins East |
| Worker | Authenticated process serving one or more allowed instances | Two replicas serving Jenkins East |
| Binding | Approved mapping from scope and capability to an instance | Billing builds use Jenkins East |
| Resource reference | Global ID mapped to native identity | run_72 maps to job billing, build 482 |
| Observation | Attributed fact about a resource at a time | Running digest reported by a regional collector |
| Scope claim | Exclusive tenant ownership of a native scope on an instance | Payments owns Jenkins folder /payments |
| Delegated grant | Reference to a user's provider authority on one instance | Ana on github-main, active until revoked |
| Execution identity | Who the provider sees for one write | USER, SERVICE or AUTOMATION |

Domains and implementations have a many-to-many relationship. One GitHub adapter can expose SCM and CI. Multiple GitHub organizations and Jenkins controllers can implement CI concurrently. An individual instance may be read-only. Worker replicas share the same instance identity and can balance load between themselves.

The effective surface is the intersection of the reviewed contract, implementation manifest, instance configuration, binding grants and caller permissions. Availability is evaluated separately. A temporary outage cannot change routing ownership.

### Contract package

Each domain owns its operations and schemas. The release composes them into one OpenAPI document per audience: consumer, administration and worker boundary. Each domain also publishes JSON schemas for commands and observations, lifecycle rules, error mappings, event definitions, compatibility fixtures and conformance tests. A contract defines which operations are mandatory for each advertised capability. Read, list, create, cancel, retry, verify and watch can evolve independently.

A manifest declares implementation ID, release version, supported contract ranges, capabilities by kind, configuration schema, required credential classes, discovery modes and write guarantees. Each write declares whether the adapter can forward an idempotency key, recover an execution by correlation ID, or only report an ambiguous outcome. An operator approves the package and instance before workers can register. Configuration includes an opaque credential reference resolved inside the worker boundary.

An abbreviated manifest for one capability:

```json
{
  "implementation_id": "jenkins",
  "version": "0.3.0",
  "contracts": [{"domain": "ci", "range": ">=1.0 <2.0"}],
  "capabilities": [{
    "id": "ci.pipeline-runs.create",
    "identity_modes": ["USER_ENROLLED_TOKEN", "SERVICE"],
    "write_guarantee": "CORRELATION_LOOKUP",
    "revision_guarantee": "VERIFIED",
    "cancel_supported": true
  }],
  "discovery_modes": ["SWEEP", "WEBHOOK_HINT"],
  "native_scope_kind": "JENKINS_FOLDER"
}
```

A manifest states what the software can do. Instance configuration can only narrow it. For example, an operator removes `USER_ENROLLED_TOKEN` when a controller forbids personal API tokens.

**Extension boundaries.** An adapter cannot add routes, write directly into the platform database, rewrite policy or redefine a core schema. Community extensions use registered namespaced schemas. A new domain package receives unique paths, kinds and operation IDs after compatibility review. Projects can distribute adapters separately and implement them in any language.

## 4. Domain catalog

| Domain | Canonical collections | Contract boundary and candidate adapters |
|---|---|---|
| Source control | /source-repositories, /commits, /ref-resolutions, /change-requests, /commit-checks | Resolve immutable revisions and reviewed changes. GitHub, GitLab |
| CI | /pipelines, /pipeline-runs, /pipeline-jobs, /test-results, /log-retrievals, /detail-retrievals | Build attempts, checked-out revision, outputs and outcome. Actions, Jenkins |
| CD | /deployments, /deployment-targets, /deployment-reconciliations | Desired, reconciled and observed state per target. Argo CD, Flux |
| Release | /releases, /release-stages, /release-promotions, /promotion-executions, /release-verifications | Immutable release set, stage graph, promotions and gates. Kargo |
| Artifacts | /artifact-repositories, /artifacts, /artifact-versions, /artifact-locations | Coordinates, assets, immutable digests and replicas. ECR, CodeArtifact, OCI registries |
| Evidence | /evidence-documents, /signatures, /attestations, /evidence-verifications | Original content, subject binding and trust result. OCI stores, Sigstore, Witness |
| Security | /security-findings, /security-evaluations, /security-exceptions | Source-attributed analysis, triage and expiry. Dependency-Track, other scanners |
| Infrastructure | /infrastructure-requests, /infrastructure-plans, /infrastructure-applies, /infrastructure-resources | Requested intent, execution scope, exact plan and state owner. TFE |
| Observability | /monitored-services, /slos, /incidents, /metric-queries | Time-bounded observations, coverage and source. Datadog, Prometheus |
| Identity and placement | /teams, /applications, /components, /environments, /relationships, /component-summaries, /catalog-sources, /catalog-snapshots, /roles, /role-assignments, /guardrails, /access-evaluations, /access-reviews | Ownership, target context and typed relationships |
| Platform | /operations, /approval-requests, /protected-changes, /delegated-grants, /enrollment-sessions, /provider-instances, /provider-bindings, /scope-claims, /action-evaluations, /search-results, /events, /event-streams, /event-subscriptions | Execution, approval, delegation, discovery, provenance and administration |

Use small domain specifications with a composed reference. A provider's native fields are mapped to typed common fields, preserved as authorized namespaced extensions or omitted. Unsupported values map to UNKNOWN with the original status available for diagnostics. A CI run may be COMPLETED with a FAILED conclusion. Deployment health, synchronization and runtime identity each have their own status.

## 5. Deterministic routing

### Routing decisions by request type

| Request | Rule | Multiple matches |
|---|---|---|
| GET by resource ID or mutate existing object | Resolve authoritative owner by tenant, kind and ID | Conflicting owners are an integrity error |
| Create a child tied to a native parent | Inherit the parent's owning instance and verify child capability | A missing capability blocks execution |
| Create a new independent resource | Evaluate approved placement bindings | Reject an ambiguous best match |
| Search or list across providers | Query the authorized aggregate index | Union by canonical resource ID |
| Read facts from multiple authorities | Return source-specific observations | Preserve disagreements and timestamps |
| Explicit multi-target operation | Resolve one owner per target, persist parent and children | Each child has a separate outcome |

**Default invariant.** One mutation has exactly one authoritative destination per target. Broadcasting requires an explicit contract that models targets, approvals and partial success.

### Resolution algorithm

1. Authenticate and resolve the tenant. Derive component, environment, region and target from authorized resource references. Reject conflicting client hints.
2. Identify the required capability from the operation definition. Resolve an existing owner or the parent specified by the contract. For example, a pipeline owns creation of a run. A provider-managed release stage owns creation of its promotions, while a platform-managed stage resolves each target separately. The release is an input to the promotion.
3. For independent creation, match the tenant and exact capability. Evaluate the ordered scope classes below and stop at the first class with a match. Conditions inside a class must all match. Do not infer specificity by counting arbitrary labels.
4. Collapse identical routes only when their instance, effective constraints and policy are equivalent. Reject distinct winning routes with 409 AMBIGUOUS_BINDING. Return 422 NO_BINDING for no match. Never use registration order or round-robin between installations.
5. Validate the selected instance's approved capability, placement constraints, compatibility, grants, health, caller access and execution identity. A denial or outage at the selected scope cannot fall through to a broader binding. A synchronous request can receive 503. Durable work can wait for that instance within its deadline.
6. Persist the instance, binding revision, resolved target, adapter contract version, authorization decision and immutable inputs. Recheck at execution. If a change affects the decision, pause for review. Never silently move pending work.

Validate conflicting bindings during publication. Keep runtime ambiguity detection for dynamic scope changes. Provide a read-only diagnostic through POST /routing-evaluations that creates a short-lived evaluation record. It shows the authorized caller the selected rule, relevant capability and safe rejection reasons. It grants no execution rights.

### Scope classes

| Order | Scope class | Typical use |
|---|---|---|
| 1 | Target | One cluster or workspace |
| 2 | Component and environment | Billing in production |
| 3 | Component | Billing everywhere |
| 4 | Environment and region | Production in us-east |
| 5 | Environment | All production work |
| 6 | Tenant default | Everything else |

Region comes from the resolved target or environment. A request that supplies a conflicting region is rejected.

**Placement constraints.** Component rules outrank environment rules, so a component binding could send production work to a non-production instance. A tenant or operator can therefore publish constraints, such as "production CI runs only on instances labelled `production`". Constraints never select an instance. They reject a winner that violates them with 422 `PLACEMENT_CONSTRAINT`, and routing does not try the next class.

### Worked routing example

| Binding | Capability | Scope | Instance |
|---|---|---|---|
| b1 | ci.pipelines.create | Tenant default | actions-main |
| b2 | ci.pipelines.create | Component billing | jenkins-east |
| b3 | ci.pipelines.create | Component billing plus production | jenkins-west |
| b4 | release.promotion-executions.create | Target east | kargo-east |
| b5 | release.promotion-executions.create | Target west | kargo-west |

A new billing production pipeline selects jenkins-west. An existing billing pipeline on jenkins-east continues to start runs there after b3 is added. If jenkins-west goes offline, new billing production pipeline creation waits or fails. A second winning production binding to a different instance triggers a conflict. A worker replica for jenkins-west may resume safe work for that same instance.

Bindings b4 and b5 apply only to platform-managed stages. A provider-managed stage already belongs to an instance, so its promotions never consult a binding.

### Release stage ownership

Each stage has an immutable `management_mode`. Changing it is a migration.

| Behavior | PROVIDER_MANAGED | PLATFORM_MANAGED |
|---|---|---|
| Source of truth | Native stage, such as a Kargo Stage | Platform stage definition |
| Targets | Exactly one owning instance | One or more explicit targets |
| Routing | Inherited from the stage | One binding resolution per target |
| Stage graph | Observed and read-only | Edited with PATCH and If-Match |
| Promotion executions | Always one | One per target |
| Provider-initiated promotion | Recorded with origin PROVIDER | Recorded as drift on the target |

Clients always create `/release-promotions` and read its `/promotion-executions`. They do not need to branch on the mode. A stage graph can mix modes, but an edge between two provider-managed stages on different instances must be platform-owned.

Platform-managed targets use an explicit rollout: `ALL_AT_ONCE` or `SEQUENTIAL` with stop on first failure. Resolve every target before dispatching any of them. If one target has no binding, the whole promotion is rejected. Version 1 does not roll back completed targets automatically. Rollback is a new promotion of an earlier release.

### Identity and migration

Use tenant + kind + platform ID as the primary resource key. A native identity is unique across the whole installation by instance, kind and provider-specific immutable key, including parent keys when native IDs are only locally unique. The owning tenant is an attribute of that identity, not part of the key. Otherwise two tenants sharing an instance could each claim the same object. Two Jenkins jobs can both have build 482. Names, URLs and display labels remain mutable attributes.

If two providers reference the same content, store one authorized content identity and distinct locations. Signature, SBOM, provenance and finding records link to exact subjects. Preserve the original signed representation. Keep verification results separate from an uploaded document. A digest match across tenants never conveys access.

Migration requires an explicit operation. Freeze new mutations, resolve outstanding work, verify destination identity and capability, switch ownership with an expected revision and preserve historical links. A genuinely new resource gets a new ID and a successor relationship. Retiring an instance blocks new placement and retains historical references.

## 6. Authorization

### Principle

Provider credentials are usually broader than the person using the platform. A collector may need to read a whole organization, and an executor may be able to start any job in a folder. That breadth must never become the user's authority. The platform decides what each person can do, and the worker can act only on that decision.

A request is allowed only when every applicable layer agrees:

| Layer | Question | Can it grant? |
|---|---|---|
| Role assignment | Does a role give this permission at this scope? | Yes, and it is the only layer that can |
| Conditions | Do the attributes of this request satisfy the assignment? | No, only narrow |
| Guardrails | Does an operator or tenant rule forbid it? | No, deny always wins |
| Provider | Does the provider allow the execution identity? | No |

The default is deny. In SERVICE mode the provider layer checks the service account, not the person, so the first three layers are the only limit on that person.

### Roles and assignments

- **Permission:** one action on one kind, published by its contract, such as `ci.pipeline-runs.create` or `ci.logs.read`. Wildcards are not accepted, so a new contract version never widens an existing role.
- **Role:** a named, versioned set of permissions. System roles are read-only. Tenant administrators create custom roles from scratch or by copying a system role.
- **Assignment:** a principal, identity provider group or team, one role, one scope, optional conditions and an optional expiry.
- **Scope:** tenant, application, component, environment, or component plus environment. Assignments add together. A narrower assignment does not cancel a broader one; use a guardrail for that.

| System role | Intended authority |
|---|---|
| Viewer | Basic status in scope |
| Developer | Viewer, plus request details and start or cancel non-production runs |
| Releaser | Viewer, plus request promotions |
| Infrastructure operator | Viewer, plus create plans and request applies |
| Approver | View and decide approval requests, with no execution rights |
| Auditor | Read decisions and audit records, with no logs or execution |
| Application administrator | Manage roles and assignments inside one application, within a delegated ceiling |
| Tenant administrator | Manage roles, assignments, catalog classification and tenant policy |
| Installation operator | Manage instances, contracts and installation guardrails, with no tenant content by default |

An administrator does not automatically hold execution, approval or log access.

### Attributes

Example assignment: contractors can start runs only on non-production components owned by their own team, until the contract ends.

```json
{
  "principal": {"type": "GROUP", "id": "grp_contractors"},
  "role_id": "role_run_starter",
  "scope": {"type": "APPLICATION", "id": "app_billing"},
  "conditions": {"all": [
    {"attribute": "resource.owner_team_id", "operator": "IN", "value_from": "subject.team_ids"},
    {"attribute": "environment.classification", "operator": "NOT_EQUALS", "value": "PRODUCTION"}
  ]},
  "expires_at": "2027-03-31T23:59:59Z"
}
```

| Attribute group | Examples | Trusted source |
|---|---|---|
| Subject | Group, employment type, authentication strength | Identity provider |
| Team | Team membership | The team's declared membership source |
| Resource | Owner, tenant, restricted flag | API and validated catalog |
| Environment | Classification, region | API |
| Action | Destroy flag, rollout size, execution identity mode | Server-derived from the request |
| Context | Time, client type | Server |

- A client cannot supply an authorization attribute.
- A missing, unknown or expired attribute never satisfies a grant condition, including `NOT_EQUALS`. An UNCLASSIFIED environment counts as unknown, so it is never treated as non-production. A guardrail that cannot be evaluated denies.
- Conditions use a small typed language: equality, set membership, numeric and time comparison, `all` and `any`. They cannot run code or call external systems.
- An attribute that comes from the portal catalog is as trustworthy as its editors. A role condition can use one only if changes to it are protected (section 10).
- Every condition that applies to reads must translate into an index filter. Filtering after pagination would leak counts and produce short pages.

### Teams and membership

Teams can come from the identity provider or the portal catalog. Each team declares one `membership_source`, so there is always one answer to "who is in this team?"

| Source | Members come from | Catalog supplies |
|---|---|---|
| IDENTITY_PROVIDER | A linked identity provider group | Display name, contacts and owned components |
| CATALOG | The catalog feed | The same, plus the member list |

- Teams are linked by explicit ID. Matching names never merge two teams, because anyone able to name a catalog team could otherwise inherit a group's access.
- Every catalog member must resolve to one active identity provider principal. Unresolved members have no access.
- Disabling a person in the identity provider removes all access, whichever source lists them.
- Adding a member to a CATALOG team that holds a role is an access grant. It waits for approval by an administrator with authority over every role that team holds. Removing a member applies immediately.
- Changing a team's membership source is a protected change and shows the resulting access differences first.
- A guardrail can require IDENTITY_PROVIDER teams for approvals or production access.

### Delegated administration

A tenant administrator can make a team lead an application administrator. That person can assign roles, create application-scoped custom roles and approve membership changes for one application.

- **Ceiling.** The tenant administrator selects the permissions that can be handed out. The ceiling is always inside the tenant's own ceiling. Approval, content-read and production permissions are excluded unless selected.
- **Scope.** Assignments must stay within the application or its components and environments.
- **Not included.** Application administrators cannot change guardrails, bindings, environment classification, restricted flags, component ownership or their own access. They cannot appoint other administrators.
- **Ceiling reductions** immediately suspend permissions above the new limit, in every existing assignment.
- **Departure.** Assignments belong to the application, not the person who made them. They remain active when that administrator leaves and are flagged for review.
- **Moved components.** Access inherited from the old application ends at once. Component-level assignments are suspended until the new application's administrator accepts them.

### Limits on administrators

- **No escalation.** A tenant administrator can assign only permissions inside the ceiling set by the operator, and an application administrator only those inside the delegated ceiling. Creating, widening or assigning a role checks the resulting permissions, not the role name.
- **No self-grant.** An administrator cannot change their own effective access. Another administrator must do it.
- **Separation of duties.** Policy can forbid combinations, such as managing a component's binding and approving its production release. The approval engine also blocks approving one's own request.
- **Guardrails** come from the operator for every tenant or from a tenant for itself. A tenant cannot weaken an operator guardrail.
- **Temporary elevation** creates an assignment with a reason, approval and mandatory expiry.
- **Recovery** of a tenant with no remaining administrator needs two installation operators and notifies every tenant member who held an administrator role.
- **Operator changes need two people.** Installation operators hold indirect power over tenant content: an approved adapter runs with real provider authority. These actions need one operator to propose and a different operator to approve: approving an implementation package or instance, changing an instance's credential reference, setting `service_identity` to `ALLOW`, setting `detail_check` to `PLATFORM_ROLE`, lowering a minimum enforcement level and tenant recovery.
- **Tenants see operator actions.** Any operator action that affects a tenant's scope claims, instances or guardrails appears in that tenant's audit view and notifies its tenant administrators. A tenant can refuse a `detail_check` override and can ask for a shared instance to be replaced with a tenant-owned one.
- **Step-up authentication** is mandatory, not optional, for approval decisions, infrastructure applies, production promotions, personal token enrollment, role and assignment changes, guardrail changes and emergency access. The API checks `auth_time` and `acr` in the token. The default maximum age is 10 minutes.

### Emergency access

Emergency access is a separate capability, `platform.emergency-access.activate`, held only through an explicit assignment with an expiry.

- Activation needs a reason, step-up authentication and an incident reference. It grants a named set of permissions for at most 4 hours.
- Activation immediately alerts the tenant administrators and the security contact. A second administrator must review every activation within 24 hours. An unreviewed activation blocks the person's next one.
- Emergency access can bypass an approval quorum. It cannot bypass audit, placement constraints, grant checks, the restricted flag or the vault's evidence checks. The requester's intent token is still required, and the decision records the emergency activation instead of approval assertions.

### Containing provider privilege

| Control | Effect |
|---|---|
| Separate collector and executor credentials | Reading an organization does not allow writing to it |
| Executor credentials split by capability and scope | A CI credential cannot apply infrastructure |
| Permissions declared per capability in the manifest | Operators can see and reject excessive requests |
| Down-scoped tokens where the provider supports them | One task gets access to its target only |
| Signed decision in each task | The worker verifies the capability, target, input digest, identity mode, policy revision and expiry before it asks the vault for a credential |
| Typed operations only | No client can pass a provider method, path or query |
| Field filtering in the worker | Fields the task did not request never leave the worker boundary |

Workers can verify a signed decision but cannot create one. A user gets a refusal from the platform even when the worker's credential would have succeeded. An excess-privilege report compares each credential's declared permissions with the capabilities enabled for it.

### Decision signing and user intent

The core decides, but it cannot by itself authorize the use of a credential. Three pieces of evidence travel with each task, and the vault checks all of them before it releases a credential:

| Evidence | Issued by | Proves |
|---|---|---|
| Signed decision | Decision signer, with a non-exportable key in an HSM or cloud KMS | The platform's policy, routing and approval checks passed for this action digest |
| Intent token | The identity provider, by token exchange (RFC 8693) of the requester's own token | The requester asked for this exact action |
| Approval assertions | The identity provider, one per approver, from a step-up session | Each counted approver reviewed this exact action digest |

- **Decision signer.** A separate service with its own workload identity and deployment. It signs only decisions that carry a valid intent token and, where policy requires approval, the required approval assertions. It logs every signature to the audit store independently of the core. The core holds no signing key.
- **Intent token.** At admission the core exchanges the requester's API token at the identity provider for a short-lived token whose audience is the vault and whose `authorization_details` (RFC 9396) hold the action digest. The core cannot mint one without a live token from that person. Its lifetime equals the maximum authority age. Reconfirmation (section 7) issues a new one. AUTOMATION callers present their own workload token the same way.
- **Approval assertions.** An approval decision is accepted only with an identity provider token for the approver, issued by a recent strong authentication and bound to the digest the approver reviewed.
- **Vault checks.** The vault verifies the decision signature, asks the core whether the lease is current, verifies the intent token's issuer, audience, subject and digest, checks that the subject owns the grant, and for SERVICE mode on an approval-gated capability verifies the approval assertions, or an emergency activation assertion from the requester's step-up session. A mismatch refuses the credential and raises an alert.
- **Vault limits.** The vault keeps per-grant and per-instance rate limits and alerts on anomalies, such as a grant used against a target it has never touched or far above its usual volume.

### Pipeline refs and inputs

A run exposes provider secrets to whatever code the ref contains and whatever inputs it receives. In user modes the provider also applies its own branch and environment protection. In SERVICE mode only the platform stands in the way.

- Each pipeline has an `allowed_refs` policy per environment classification: explicit branches, tag patterns or "protected refs only". SERVICE mode requires one. A run request outside it is denied with 403 `REF_NOT_ALLOWED`.
- For PRODUCTION environments the default is protected refs only.
- Inputs are validated against the pipeline's schema before dispatch. In SERVICE mode every string input needs an enumeration or a pattern. Free-form strings are rejected, because workflows often interpolate inputs into shell commands.
- The correlation ID has a fixed format, `^[a-z0-9_]{8,64}$`, and adapters document how the pipeline consumes it safely.

### Visibility tiers

| Tier | Contents | Requirement |
|---|---|---|
| BASIC | Resource name, kind, status, conclusion, times, commit SHA | A role with basic view in scope |
| DETAIL | Branch names, commit messages, run inputs, the person who started it, job names, test names and output, plan summaries | A role with detail view and provider confirmation |
| CONTENT | Logs and evidence documents | A role with content read and provider confirmation |

Collectors index BASIC fields only and drop the rest. DETAIL and CONTENT are fetched on demand through a worker, so they are not searchable. The core cannot call a private worker synchronously, so `POST /detail-retrievals` and `POST /log-retrievals` create short-lived resources that the client polls. Only the person who created one can read it. A recent confirmation can make the result available at once. Artifact digests and verification results are BASIC, because release gates depend on them.

**Provider confirmation** asks whether this person can read this resource, using their connected account. Cache a positive answer for 5 minutes and a negative answer for 1 minute. If the provider is down or the person has not connected an account, return the BASIC tier and a reason. Do not use the collector's own access as the answer.

Some providers cannot answer for an individual. DETAIL and CONTENT stay hidden by default. An operator can override this by setting `detail_check` to `PLATFORM_ROLE` for an instance capability:

- The override needs a reason and an expiry, and it appears in audit and access reviews.
- The role, conditions and guardrails still apply, so the override does not grant access to anyone.
- A tenant can refuse the override for its own scope claims.
- It applies only where the adapter declares that confirmation is unsupported. It is not used when a provider is down or a person has not connected an account.
- It never covers restricted resources. For those, a tenant administrator can name individual people, with an expiry.

**Restricted resources.** A tenant administrator can mark a repository or other resource restricted. It then needs provider confirmation, or a named exception where confirmation is unsupported, at every tier. Everyone else gets 404, and it is left out of lists, search, summaries, counts, events and coverage. Lists include a restricted resource only while a cached confirmation exists. Opening its direct URL can create that confirmation. A resource with an unknown restriction state is treated as restricted until a tenant administrator classifies it, directly or through an operator-reviewed mapping rule. Association with a component through the catalog feed does not classify it. The flag is owned by the API and the catalog feed cannot set or clear it.

### Decisions and review

| Endpoint | Purpose |
|---|---|
| /permissions | Published permission catalog with descriptions and risk level |
| /roles, /role-assignments, /guardrails | Versioned administration with If-Match |
| /access-evaluations | Explain one decision, or test a role change without applying it |
| /access-reviews | Periodic review of assignments, elevated access and unused permissions |

- A normal caller learns only the denial code. An administrator can see which layer denied the request.
- Record the assignments, attributes, guardrails and policy revision used for each write. Record denied requests too, including the denying layer. A burst of identical denials is aggregated into one record with a count, so denials cannot flood the audit store.
- Check writes at admission and again at submission. A revocation reaches read paths within 60 seconds and closes affected event streams.
- Service principals use the same model. They cannot hold approval permissions.
- The policy engine sits behind an interface, but the role model, evaluation order and conformance tests are part of the specification.

## 7. Delegated identity

### Principle

A write reaches the provider as the person who asked for it. The effective authority is the intersection of the platform grant, the person's own provider permission and the permission of the platform's provider application. Passing one check never substitutes for another.

### Identity modes

| Mode | Provider sees | Used when |
|---|---|---|
| USER_OAUTH | The user, through an application grant | The provider offers user authorization and refresh |
| USER_OIDC | The user, through the shared identity provider | The provider accepts the organization's OIDC tokens |
| USER_ENROLLED_TOKEN | The user, through a personal token they enroll | The provider has user tokens but no delegation flow |
| SERVICE | A platform service account | Operator policy allows it for that instance and capability |
| AUTOMATION | The calling workload's own service principal | The caller is a machine |

Administrator impersonation, such as GitLab `sudo`, is not a supported mode. It would let one worker credential act as anyone.

### Several methods on one endpoint

An instance can enable every method that its provider and adapter both support. For example, one GitLab instance can accept OAuth and personal tokens for people, plus a service account for approved automation. Adding a method is instance configuration when the adapter already implements it, and an adapter release when it does not. It never changes the core.

1. The manifest lists the methods the adapter implements for each capability.
2. The operator enables a subset per instance and sets the order.
3. A person can connect any enabled user method and choose a default if they connect several.
4. At admission, use the person's default if it supports the capability. Otherwise use the first connected method in operator order.
5. Record the chosen method. If it fails later, wait for that credential to be repaired. Never switch methods mid-operation, and never move from a user method to SERVICE.

Different methods can carry different permissions for the same person, so switching silently could change what a write is allowed to do. Signing in to the platform is separate: it uses the organization's identity provider whatever method an endpoint uses.

### Provider fit

| Provider | Likely mode | Constraint that shapes the design |
|---|---|---|
| GitHub | USER_OAUTH | Expiring user tokens last eight hours, with a six-month refresh token that is replaced on every use [1] |
| GitLab | USER_OAUTH | Access tokens last two hours, and a refresh invalidates the previous pair [2] |
| Jenkins | USER_ENROLLED_TOKEN | Scripted clients authenticate with a username and personal API token [3] |
| Argo CD | USER_OIDC | An identity provider's ID token works only when Argo CD uses that provider directly; Dex setups need token exchange [4] |
| Kargo | USER_OIDC, to be confirmed by a spike | Promotion depends on a custom `promote` permission per stage [5] |
| Terraform Enterprise | USER_ENROLLED_TOKEN | An organization can disable user tokens, which leaves only SERVICE through a team token [6] |

Enrolled tokens are the weakest mode. They are long-lived, often broad and entered by hand, and the credential the worker receives is the long-lived token itself.

- Require an expiry where the provider supports one, with a maximum of 90 days. The gateway rejects a token without one.
- Where the provider cannot set an expiry, the mode needs explicit operator approval for that instance, and the vault marks the grant REAUTH_REQUIRED after 90 days.
- Operators can disable this mode per instance.
- Where the adapter supports **credential injection**, a broker in the vault zone attaches the credential to the adapter's outbound request at the egress proxy, so the adapter process never holds it. This is the preferred setup for enrolled and SERVICE tokens.

### Enrollment

1. A write needs a grant that does not exist. The API returns 403 with code `DELEGATION_REQUIRED` and the instance ID. It creates no operation and no enrollment session.
2. The client calls `POST /enrollment-sessions`. The core creates a single-use session and returns its `enrollment_url`. The session is bound to the tenant, principal, instance and expiry.
3. The user's browser opens the credential gateway in the worker boundary. The gateway authenticates the user again with step-up authentication and verifies that they match the session. This prevents one user from completing another user's enrollment.
4. The user authorizes the provider or enrolls a token. OAuth flows use PKCE and a `state` value bound to the enrollment session and the gateway's browser session, so an authorization code started by someone else is rejected. The callback terminates at the gateway, never at the core.
5. The gateway asks the provider which account the credential belongs to and checks that the account belongs to the person (below). It stores the credential in the vault only if it does.
6. The core records the grant: principal, instance, provider account, mode, scopes, state and an opaque vault reference.

The gateway must be reachable from user browsers on the private network. It does not need a public listener.

**Account binding.** A grant is valid only when the provider account belongs to the principal who enrolls it. Otherwise a person could enroll a colleague's leaked token or a shared administrator token, act with its permissions and pass provider confirmation as someone else. Each instance declares one `account_binding` method:

| Method | Check |
|---|---|
| FEDERATED_SUBJECT | The provider account is linked to the same identity provider, and its external identity equals the principal's subject. Examples are GitHub Enterprise Managed Users, GitLab SAML identities and Argo CD with the same OIDC issuer |
| VERIFIED_EMAIL | The provider reports a verified email that equals the principal's identity provider email. Usable only where the provider verifies addresses |
| OPERATOR_MAPPING | An operator-maintained mapping from provider account to principal, changed through a two-person operator action |

- A mismatch rejects the enrollment with `ACCOUNT_MISMATCH` and an audit record. It is never overridden by the user.
- One provider account can back active grants for only one principal on an instance. A second principal enrolling the same account is rejected.
- Accounts that the operator marks as service or shared accounts cannot be enrolled in a user mode.
- The binding is checked again at each refresh. A provider account that changes its linked identity moves the grant to SUSPENDED.

### Grant lifecycle

| State | Meaning | Effect on work |
|---|---|---|
| ACTIVE | Usable, refresh succeeded recently | Work can run |
| REAUTH_REQUIRED | Refresh failed or the provider rejected the credential | Work moves to AWAITING_CREDENTIAL |
| SUSPENDED | Principal is disabled or an operator intervened | New work is rejected and queued work pauses |
| REVOKED | User or operator ended the grant | Queued work is cancelled before submission |

- **Refresh is single-flight.** GitHub and GitLab invalidate the old refresh token, so two worker replicas refreshing together can destroy a grant. The vault takes a per-grant lock, stores the new pair durably, then releases a token.
- **Workers receive access tokens only.** The vault checks the lease, task, instance and grant before each release. Refresh tokens never leave it.
- **Offboarding is prompt and bounded.** The identity provider pushes deprovisioning through SCIM and session and credential changes through the Shared Signals Framework (CAEP). A disabled principal has every grant suspended and every platform token rejected as soon as the signal arrives. The core also polls principal state every 5 minutes as a backstop. Submission rechecks principal state and refuses work when the last confirmed state is older than 5 minutes, so the worst-case delay is 5 minutes even if push signals are lost.
- **Authority has a maximum age.** Work older than its limit moves to PAUSED until the requester reconfirms it, even with a valid token. The age counts from admission or the last reconfirmation. Reconfirming unchanged work does not invalidate its approval.

### Fallback policy

An operator sets `service_identity` to `DENY` or `ALLOW` per instance and capability. The default is `DENY`. When it is allowed, the platform still enforces the caller's role, conditions and guardrails, and the worker adds the requester to provider metadata where a field exists. Because the provider no longer checks the person, a CI capability in SERVICE mode also requires an `allowed_refs` policy and constrained inputs (section 6, "Pipeline refs and inputs"). Setting `ALLOW` is a two-person operator action.

The mode is resolved at admission, stored with the operation and shown as `execution_identity`. A failed user credential never silently becomes a service credential. Automation uses its own principal and cannot borrow a person's grant.

### Reads

Index collection uses a read-only collector credential per instance and stores BASIC fields only. Platform roles decide who sees them. Details and content follow the visibility tiers in section 6, with confirmation through the person's connected account. Resources with no application mapping are visible only to instance administrators.

## 8. Approvals

### Model

Approval is a platform decision about one exact, immutable action. An approver authorizes the action. They do not lend their identity to it, and the write still runs as the requester.

An approval request stores a digest of the capability, resolved targets and instances, binding revisions, normalized inputs, execution identity, policy revision and any plan or release digest. If one of those changes, the request becomes STALE and needs a new decision.

| State | Reached when |
|---|---|
| PENDING | Policy requires a decision |
| APPROVED | Every rule has its quorum |
| REJECTED | Any eligible approver rejects |
| EXPIRED | No decision before the deadline |
| STALE | The bound action changed |

- A policy names eligible groups, quorum, expiry, excluded people and evidence requirements for a capability and scope.
- The requester cannot approve their own production action by default. One person counts once, even through several groups.
- Decisions use `POST /approval-requests/{id}/decisions` with the digest the approver reviewed and an approval assertion from a step-up session (section 6). A mismatched digest returns 409.
- The summary an approver sees is generated by the API from the digest-bound action. Requester-supplied text, such as a description, commit message or branch name, appears only in a separate field labelled as untrusted and never in the summary's headline.
- Approver eligibility is checked by person, not by principal. An automation principal owned or last changed by the requester counts as the requester.
- Policy is evaluated at admission and again at submission. Approval does not bypass caller authorization, placement constraints or grant checks.
- Emergency access is a separate capability with its own grant, a required reason and mandatory later review (section 6, "Emergency access"). It does not disable audit.

### What platform-only approval can guarantee

Acting as the real user requires that user to hold native write permission. The same permission lets them go directly to Kargo or Terraform Enterprise and skip the platform. Native auto-promotion and auto-apply also skip it. Each approval-gated instance capability must therefore declare its enforcement level.

| Enforcement | Provider setup | Guarantee |
|---|---|---|
| DETECTIVE | Users keep native write permission | Bypass is possible, detected and reported |
| EXCLUSIVE | Only the platform service account can write; native automation is off | Bypass requires a provider administrator |

EXCLUSIVE uses SERVICE mode, so the provider records the platform and the platform records the person. It is the only setup here that prevents a bypass. DETECTIVE preserves the real user.

**Default levels.** Under DETECTIVE, platform approvals can be bypassed by anyone with native write permission. They are therefore not the default for production.

| Environment classification | Capability | Default level | Installation minimum |
|---|---|---|---|
| PRODUCTION | Release promotions and infrastructure applies | EXCLUSIVE | EXCLUSIVE |
| PRODUCTION | Other approval-gated capabilities | EXCLUSIVE | DETECTIVE |
| Any other | Any approval-gated capability | DETECTIVE | DETECTIVE |

- The level applies to a scope claim, because provider permissions are set on native scopes. If production and staging share a native scope, they must share a level or be split.
- EXCLUSIVE needs operator approval for SERVICE mode on that capability. The tenant cannot enable a service identity alone. Because EXCLUSIVE concentrates authority in the service account, its writes need approval assertions that the vault verifies (section 6).
- An operator can raise a minimum. Lowering an installation minimum is a two-person operator action with a reason and an expiry, and it notifies every affected tenant.
- A tenant can be stricter than the minimum, never weaker. A tenant that chooses DETECTIVE for a production capability above the minimum does so through a protected change in which a tenant administrator acknowledges that approvals become advisory.
- A production environment whose provider setup cannot yet meet EXCLUSIVE cannot receive gated writes until it does or until the minimum is lowered as above.
- Before activation, the adapter checks what it can: service account access, native automation and direct user write access. Anything it cannot read needs an operator attestation with an expiry.
- Activation and each later check record `enforcement_status` as VERIFIED, ATTESTED or BROKEN. A BROKEN scope blocks new gated writes and alerts the tenant.
- Changing the level makes pending approvals STALE, because the execution identity changes. Lowering it needs its own approval.

Under DETECTIVE, a native change with no matching operation creates an `UNGATED_CHANGE` event and marks the resource. It is never matched to an approval after the fact.

## 9. HTTP API profile

Apply Zalando conventions to the HTTP wire format and Stripe patterns to SDK ergonomics, request IDs and retry behavior. Organization-specific hostnames, mandatory idempotency for consequential creates and the event envelope are local decisions.

- Separate consumer, administrative and worker audiences. Publish OpenAPI 3.2 contracts with stable API IDs, ownership, audience, semantic versions, operation IDs, scopes, documented responses and examples.
- Use plural kebab-case paths without URL versions, JSON objects, snake_case fields, opaque prefixed string IDs, UTC RFC 3339 timestamps, empty arrays and extensible uppercase status strings.
- Use application/json initially. Negotiate incompatible representations through Accept and Content-Type. Preserve URI and method semantics and publish deprecation and sunset schedules.
- Use POST for execution resources such as /pipeline-runs/{id}/cancellations and /approval-requests/{id}/decisions. Use PATCH with If-Match for mutable bindings. A stale revision returns 412 and a missing If-Match returns 428.
- Return 201 and absolute Location for a persisted job. GET of the job returns 200 with lifecycle state. Reserve 202 for deferred creation with a documented status URL.
- Provide Request-Id per attempt and propagate X-Flow-ID through operations and events. Require Idempotency-Key on consequential POST calls. SDKs retain the same key across retries and expose typed problems, safe polling and cursor iterators.
- Never accept a credential in a URL. Tokens travel only in the Authorization header or, for the portal backend, in a cookie it manages. A request with a token in its query string is rejected with 400, and query strings are not logged.
- API tokens are short-lived, at most 15 minutes for user tokens. CLI users sign in with the OAuth device authorization grant and receive refresh tokens from the identity provider, not long-lived platform tokens. Automation uses workload identity federation rather than stored secrets where its platform supports it.

### Start a run

```http
POST /pipeline-runs HTTP/1.1
Host: platform-api.example.com
Authorization: Bearer <token>
Content-Type: application/json
Idempotency-Key: 828d31f7-021a-49eb-a548-6af632ac64e3

{"pipeline_id":"pipe_billing","ref":"refs/heads/main","revision":"80a95b41e939fdfe914dc62aa76f58d01c4d6751","revision_policy":"VERIFY"}
```

```http
HTTP/1.1 201 Created
Location: https://platform-api.example.com/pipeline-runs/run_72
Content-Type: application/json
Request-Id: req_72

{"id":"run_72","object":"PIPELINE_RUN","pipeline_id":"pipe_billing","component_id":"comp_billing","status":"QUEUED","conclusion":null,"attempt":1,"origin":"PLATFORM","created_at":"2026-12-26T14:05:00Z","revision_match":"PENDING","execution_identity":{"mode":"USER_ENROLLED_TOKEN"},"operation_id":"op_72"}
```

The example shows only BASIC fields. The person who started the run is DETAIL, and the requested ref is left out because branch names are DETAIL too. The API creates the local run and operation before dispatch. The worker resolves the pinned pipeline on its owning instance and reports the native execution reference when available. The SDK can wait on run_72 regardless of provider.

**Revision guarantee.** A request for an exact commit is not something every provider can honor. The GitHub dispatch and GitLab create-pipeline endpoints document `ref` as a branch or tag [7][8]. The branch can move between the check and the dispatch.

| revision_policy | Behavior |
|---|---|
| EXACT | Requires an adapter that can start the given commit. Otherwise 422 `REVISION_NOT_PINNABLE` |
| VERIFY | Dispatches the ref, then compares the commit the provider reports |

`revision_match` becomes MATCHED, MISMATCHED or UNVERIFIABLE. The CI adapter's report alone is not enough for MATCHED when the run feeds a gate (section 12, "Gate inputs"). A mismatched run is cancelled when supported. Its results and artifacts can never satisfy a gate for the requested commit. The default is EXACT, so a caller must accept the weaker guarantee explicitly.

### Federated collections

GET /pipeline-runs?application_id=app_billing&limit=25&sort=-created_at returns a page from the index. Use an opaque keyset cursor bound to filters, sort, tenant and access context. The cursor is encrypted and authenticated with a server key, so a client can neither read nor alter it, and a tampered cursor returns 400. Sort only by immutable fields in version 1, with stable ID as the tie-breaker. This keeps existing items from being skipped or repeated without retaining index snapshots. Status can still change between pages. Recheck grants on each page. A changed authorization scope invalidates the cursor. Avoid a cross-provider live scan on every page.

```json
{
  "self": "https://platform-api.example.com/pipeline-runs?application_id=app_billing&limit=25&sort=-created_at",
  "items": [{"id":"run_72","object":"PIPELINE_RUN","pipeline_id":"pipe_billing","status":"QUEUED"}],
  "coverage": {"status":"STALE","observed_at":"2026-12-26T14:00:00Z","sources":[{"instance_id":"inst_jenkins_east","status":"STALE","observed_at":"2026-12-26T14:00:00Z"}]}
}
```

Return an absolute next link only when more items exist. Coverage describes authorized sources only. Distinguish COMPLETE, STALE and PARTIAL. Empty results with partial coverage cannot establish absence. Enforce bounds on fields, embed, page size and query cost. An optional embed adds typed objects alongside stable reference fields. A request requiring current evidence triggers a scoped refresh or fails if the required source cannot be checked.

### Logs

Logs are not indexed. The core cannot call into a private network, so retrieval is a task:

1. `POST /log-retrievals` names a run or job and an optional byte range or tail. It requires `ci.logs.read` and the CONTENT tier checks in section 6.
2. A worker fetches the content, masks values that match known secret patterns as a best effort, and writes it to a tenant-scoped object store encrypted with a per-tenant key.
3. The client downloads the content with `GET /log-retrievals/{id}/content`, using its own API token. The API checks that the caller created the retrieval and streams the content. Where an object store must serve it directly, the API issues a single-use URL that expires after 60 seconds and is bound to the retrieval. For a running job, a client can request the next range from the last offset.

Log content is served as `text/plain; charset=utf-8` with `X-Content-Type-Options: nosniff`, `Content-Disposition: attachment`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store` and a `Content-Security-Policy` of `default-src 'none'`. It is never served from the portal's origin, so log content cannot run as script in the portal.

Logs can contain secrets that the provider failed to mask. Keep them briefly, never copy them into events or errors, and audit each retrieval. For a running job, `follow: true` lets one task keep appending output until the job ends or a time limit passes. The client polls by offset instead of creating a task per refresh. Push-based log streaming is outside version 1.

### Event subscriptions

`GET /events` provides a cursor feed. `POST /event-subscriptions` delivers the same events to an operator-approved HTTPS endpoint.

- Delivery is at least once. Events carry an ID and a per-resource sequence, with no ordering across resources.
- Recheck the subscriber's grants at delivery, not only at creation.
- Delivery goes through the same egress controls as workers: HTTPS only, no redirects, and the destination address is checked after DNS resolution on every delivery. Loopback, link-local, metadata and private ranges are refused unless the operator approved that exact endpoint for the tenant.
- Sign each delivery with a timestamp and rotating key. Retry with backoff, then pause the subscription and keep its cursor.
- Events contain identifiers and a link, but no state, logs, evidence or provider payloads. The subscriber reads the resource, so access is always checked against current rules.

### Failure contract

Use RFC 9457 application/problem+json with stable type, title, status, code, safe detail and request_id. Return 400 for malformed requests, 401 for missing credentials, 403 for denied actions, 404 for hidden or absent objects, 409 for conflicting placement or state, 422 for unsupported capability, 429 with Retry-After for throttling and 503 for temporary unavailability. Never relay raw upstream errors.

| Code | Status | Caller action |
|---|---|---|
| AMBIGUOUS_BINDING | 409 | Ask a binding administrator to resolve the conflict |
| IDEMPOTENCY_CONFLICT | 409 | Use a new key for different input |
| APPROVAL_STALE | 409 | Review the changed action |
| NO_BINDING, PLACEMENT_CONSTRAINT | 422 | Fix placement; retrying will not help |
| INPUT_SCHEMA_CHANGED | 409 | Reload the form and resubmit |
| REVISION_NOT_PINNABLE | 422 | Choose VERIFY or another pipeline |
| DELEGATION_REQUIRED | 403 | Create an enrollment session, connect the account and retry with the same key |
| IDENTITY_MODE_NOT_ALLOWED | 403 | Ask the operator; no fallback is permitted |
| REF_NOT_ALLOWED | 403 | Use a ref the pipeline's policy allows for that environment |
| STEP_UP_REQUIRED | 401 | Authenticate again with a stronger method and retry with the same key |
| ACCOUNT_MISMATCH | 403 | Connect the provider account that belongs to you |
| INSTANCE_UNAVAILABLE | 503 | Retry after the indicated delay |

A rejection before admission does not consume the idempotency key. Provider rejections after admission appear on the operation as a typed error, because the original HTTP request already succeeded.

## 10. Portal contract

### Boundary

The portal owns navigation, presentation and session handling. The API owns state, authorization, routing, approvals and audit. A portal must be replaceable, and a CLI must be able to do everything the portal can. The portal never calls a provider, holds a provider credential or reimplements a policy rule.

The contracts below are ordinary API resources. There is no private portal endpoint and no trusted portal bypass.

### Authentication

Use a portal backend that keeps tokens out of browser storage. It exchanges the signed-in user's session for a short-lived API token that names the user as subject, the portal as actor, and one tenant.

- The exchange is an OAuth 2.0 token exchange (RFC 8693) at the platform's token endpoint. The `subject_token` must be a token the identity provider issued to that user for the portal's sign-in. The endpoint verifies its signature, issuer, audience, expiry and `auth_time`. The portal authenticates as the `actor` with its own workload credential. The portal's credential alone cannot mint a token for anyone, so a compromised portal backend can act only for users whose sessions it currently holds.
- The resulting API token lasts at most 15 minutes and cannot outlive the subject token.
- Portal pages have no standing authority. Without a user token they can read only public API metadata. The catalog publisher described below is a separate, narrow identity.
- Audit records both the person and the portal. Rate limits apply per user, so one busy page cannot exhaust the quota for everyone.
- Switching tenant obtains a new token. A page never combines two tenants in one request.
- Production approvals, infrastructure applies and the other actions listed in section 6 require recent strong authentication. The API returns 401 `STEP_UP_REQUIRED`, and the portal sends the user back to the identity provider. This limits what a stolen portal session can do.
- Provider enrollment opens the credential gateway in the browser. The return address comes from an operator allowlist, never from an arbitrary URL.

### What each page needs

| Portal page | API contract |
|---|---|
| Component overview | `GET /component-summaries/{component_id}` |
| Service catalog | `GET /components` with owner, lifecycle and environment filters |
| Pipelines and runs | `GET /pipeline-runs?component_id=...` and log retrieval |
| Environments and releases | Stages, promotions, executions and deployments |
| Approval inbox | `GET /approval-requests?eligible_approver=me&status=PENDING` |
| My activity | `GET /operations?requested_by=me` |
| Connected accounts | `GET /delegated-grants`, enrollment and revocation |
| Global search | `GET /search-results?q=...` across BASIC fields of authorized resources |
| Operator console | Instances, coverage, bindings, unassigned resources and `NEEDS_OPERATOR` work |

### Component summary

A component page would otherwise need a request per domain. The summary is a read model built from the index, with one section per domain:

```json
{
  "component_id": "comp_billing",
  "sections": {
    "ci": {"availability": "OK", "latest_run": {"id": "run_72", "status": "COMPLETED", "conclusion": "FAILED"}},
    "cd": {"availability": "STALE", "observed_at": "2026-12-26T14:00:00Z", "deployments": []},
    "infrastructure": {"availability": "NOT_AUTHORIZED"}
  }
}
```

Each section reports `OK`, `STALE`, `PARTIAL`, `NOT_CONFIGURED` or `NOT_AUTHORIZED`. One failed provider degrades one section, not the page. An empty list with stale coverage must not be shown as "no deployments". Use `NOT_AUTHORIZED` only when the caller may know that the domain exists.

### Action availability

A portal needs to know whether to enable a button, and what to say when it cannot. `POST /action-evaluations` takes a capability and target and returns an answer without executing anything:

```json
{
  "capability": "release.release-promotions.create",
  "outcome": "NEEDS_ENROLLMENT",
  "reason_code": "DELEGATION_REQUIRED",
  "execution_identity_mode": "USER_OIDC",
  "approval_required": true,
  "evaluated_at": "2026-12-26T14:05:00Z"
}
```

Outcomes are ALLOWED, NEEDS_ENROLLMENT, DENIED, UNSUPPORTED and UNAVAILABLE. The evaluation covers policy, routing, grants, adapter capability and instance health. It is advice, not a reservation: the write repeats every check. Evaluate on resource pages and dialogs, not for every row of a list. A denial must not reveal a hidden resource.

`/routing-evaluations` remains the detailed diagnostic for binding administrators.

### Forms

`GET /pipelines/{id}` links to a versioned JSON Schema for its inputs, including labels, defaults, enumerations and required fields. The portal renders the form and submits `input_schema_revision`. If the schema has changed, the API returns 409 with code `INPUT_SCHEMA_CHANGED`. Server validation is authoritative. When an adapter cannot discover inputs, it reports the schema as UNKNOWN rather than empty.

### Live status

- `GET /event-streams` offers server-sent events for a bounded set of resource IDs. It resumes from a cursor, and grants are rechecked while it is open. The browser reaches it through the portal backend, which authenticates with its cookie and adds the Authorization header upstream. Other clients send the header directly. The stream closes when the token expires, and the client reconnects with a new token and its cursor.
- An event says that a resource changed. The portal then reads the resource, so there is one representation of state.
- Polling with ETag and `Retry-After` is the supported fallback.
- After a write, the portal navigates to the returned resource immediately. The API reads new local resources from the primary store, so the page does not depend on index lag.

### Display and safety

- Resources include `display_name`, `description` and, where known, `native_url` for "Open in provider". The API accepts only HTTPS links whose host matches the registered instance.
- Catalog `links` accept only absolute `https` URLs. Other schemes, such as `javascript:` and `data:`, are rejected at import.
- Problem responses carry a stable `code` and safe parameters. The portal owns the wording and translation.
- Approval requests include a structured summary of the target, release, changes and requester, so an approver can review the exact digest-bound action.
- Repository names, commit messages, logs and pipeline labels are untrusted input. Return them as plain text and require the portal to escape them.
- Log download URLs must be reachable from user browsers and allow only the portal origin.

### Catalog ownership

The portal's catalog is authoritative for descriptive data. The API holds a validated, versioned copy because routing and approvals depend on it. Routing never calls the portal, so a portal outage cannot stop work.

| Field | Owner |
|---|---|
| Component name, description, lifecycle, links and dependencies | Portal catalog |
| Component owner and application membership | Portal catalog, subject to protected-change rules |
| Repository and pipeline associations | Portal catalog proposes; the API checks scope claims. A move between components, or a first association of a resource, is a protected change when it can change access |
| Environment existence and display data | Portal catalog |
| Team members, for CATALOG teams | Portal catalog, with approval for additions that grant access |
| Tenant, production classification, approval groups and constraints | API only |
| Bindings, scope claims and grants | API only |

This split matters because catalog editing is usually open to many people. An edit there must not be able to turn a production environment into a non-production one and remove its approvals.

**Feed.** The product is undecided, so the API defines the feed and each portal needs a small publisher:

1. `POST /catalog-snapshots` submits a complete set for one tenant and source, with a source revision and content digest. Entries carry a stable external key, not just a name.
2. The API validates the whole set and returns additions, changes, removals and rejections.
3. Ordinary changes activate atomically. Protected changes wait for approval by a tenant administrator, or by an application administrator for team additions within their ceiling, while the rest proceeds.
4. A stale source revision is rejected. An unusually large removal is held for review.

The publisher uses its own AUTOMATION identity, limited to catalog snapshots for named tenants. It is separate from the portal's user sessions, and it is the only authority the portal holds without a user.

- **Protected changes** are an owner change for a component that has production targets or whose owner is used by an access condition, a change to its application, a team's membership source, or a member added to a team that holds a role. An association change for a repository or pipeline is also protected when the resource is restricted or unclassified, has production targets, or moves to a component with a different owner team or application. Each of these changes who can see or approve work. The review shows the resulting access differences first.
- **Mappings from the feed** never classify a resource's restriction state. An unclassified resource stays hidden until a tenant administrator classifies it (section 6).
- **New environments** arrive UNCLASSIFIED and cannot receive writes until a tenant administrator classifies them.
- **Removal** marks a component RETIRED. It blocks new work and never deletes provider resources or history.
- **Rename** keeps the platform ID when the external key is unchanged. Moving to another portal requires an explicit key mapping.
- **Failure** keeps the last valid version and reports its age. Routing continues on that version.

**Before a portal exists.** Milestone 1 uses the same feed with a command-line publisher that reads files. Choosing a portal later replaces the publisher, not the contract. Each tenant has one active source at a time.

### Creating new services

Creating a service in one action is outside version 1. It spans a repository, pipeline, infrastructure and catalog entry, and can fail partway. The portal should not simulate it with a chain of calls, because no component would own recovery. A later version can add a resumable, API-owned template run as a new domain.

## 11. Worker protocol and reliability

| Private endpoint | Responsibility |
|---|---|
| POST /worker-sessions | Authenticate workload and negotiate approved instance IDs and contract versions |
| POST /worker-sessions/{id}/heartbeats | Report availability, capacity and software version |
| POST /task-leases | Obtain one authorized typed task and its generation, deadline and lease expiry |
| PATCH /task-leases/{id} | Renew a current lease with If-Match |
| POST /tasks/{id}/submissions | Record that an external write is about to start, using the current generation |
| POST /tasks/{id}/results | Commit a typed outcome and native execution reference using the current generation |
| POST /lease-verifications | Let the vault confirm that a lease is current before it releases a credential. The vault separately verifies the signed decision, intent token and approval assertions (section 6) |
| GET /enrollment-sessions/{id} and POST /enrollment-sessions/{id}/completions | Let the gateway read a session and record the connected account |
| POST /delegated-grants/{id}/state-reports | Let the vault report a failed refresh or revocation |
| POST /resource-observations | Submit validated observations, source revisions and discovery checkpoints |

Adapters can publish only authorized kinds and instances. Workers obtain credentials locally. Replica selection can use least-loaded eligible worker or pull-based leasing. Workers processing general builds receive no infrastructure authority.

### Operation and resource status

An operation tracks a command. A resource tracks the thing the command affected. An operation succeeds when the provider has accepted the command and the native reference is recorded. A build that later fails leaves its operation SUCCEEDED and its run COMPLETED with conclusion FAILED.

| Operation state | Meaning | Next |
|---|---|---|
| PENDING | Persisted, checks not finished | AWAITING_APPROVAL, QUEUED, REJECTED, CANCELLED, EXPIRED |
| AWAITING_APPROVAL | Waiting for a platform decision | QUEUED, REJECTED, CANCELLED, EXPIRED, PAUSED |
| AWAITING_CREDENTIAL | User grant needs attention | QUEUED, CANCELLED, EXPIRED |
| PAUSED | A binding, policy or target changed, or authority is too old | PENDING, CANCELLED, EXPIRED |
| QUEUED | Ready for a worker | RUNNING, AWAITING_CREDENTIAL, PAUSED, CANCELLED, EXPIRED |
| RUNNING | Leased by a worker | SUCCEEDED, FAILED, QUEUED, AWAITING_CREDENTIAL, PAUSED, CANCELLED, EXPIRED, RECONCILING |
| RECONCILING | The provider may have acted; outcome unknown | SUCCEEDED, FAILED, QUEUED, NEEDS_OPERATOR |
| NEEDS_OPERATOR | The adapter cannot prove the outcome | SUCCEEDED, FAILED, QUEUED |

SUCCEEDED, FAILED, CANCELLED, REJECTED and EXPIRED are terminal. A multi-target parent derives its state from its children and can end as PARTIALLY_SUCCEEDED. Each child has its own immutable target, request key, status and external reference. A return to QUEUED from reconciliation requires proof that the provider did not act, or a recorded operator decision.

PAUSED, CANCELLED and EXPIRED are reachable from RUNNING only before a submission is recorded. Cancelling an operation stops a command that has not been submitted. Stopping a running build is a separate command through `/pipeline-runs/{id}/cancellations`.

### Crash boundary

A lease expiry alone does not reveal whether the provider was called. The worker therefore records a submission first and waits for the core to commit it.

```mermaid
sequenceDiagram
  participant W as Worker
  participant C as Core
  participant V as Vault
  participant P as Provider
  W->>C: Lease task, generation 4
  W->>V: Request credential for this lease
  V-->>W: Short-lived access token
  W->>C: Record submission, generation 4
  C->>C: Recheck principal, approval and binding
  C-->>W: Committed
  W->>P: Write with correlation ID
  P-->>W: Native reference
  W->>C: Result, generation 4
```

| Worker lost | Recovery |
|---|---|
| Before the submission commits | Return to QUEUED. No provider call was permitted |
| After the submission commits | Move to RECONCILING. Never requeue directly |
| After the provider replies, before the result commits | Same as above; the correlation ID finds the execution |

The worker must hold enough remaining lease time for the call before it submits. Leases protect the ledger. They cannot stop a paused worker from sending a late request, so reconciliation waits longer than the maximum call timeout before it concludes that nothing happened.

Workers, the vault and the gateway have separate workload identities. A lease has a phase: EXECUTE performs the command, while RECONCILE may only look for an earlier execution. A RECONCILE task can report PROVEN_ABSENT, which is the only worker outcome that permits a requeue after submission.

### Write guarantees

| Guarantee | Adapter can | After an ambiguous response |
|---|---|---|
| IDEMPOTENT | Forward a key the provider honors | Repeat with the same key |
| CORRELATION_LOOKUP | Find an execution by an ID it carried | Look up, then complete or requeue |
| CONVERGENT | Set a declared state where repetition is harmless | Read current state, then repeat if needed |
| NONE | Do none of these | NEEDS_OPERATOR |

GitHub can now return a run ID from a dispatch when asked [9]. That removes the search in the normal case, but a lost response still needs correlation. Jenkins answers with a queue item before a build number exists [10], so the adapter records the queue reference first and resolves the build later. For both, carry the correlation ID in a declared pipeline input. A pipeline that does not declare it has guarantee NONE.

### Reliability rules

**Safe replay.** Atomically store scoped idempotency key, validated input fingerprint, resource, operation, audit record and outbox entry. Matching retries return the original creation result after checking current access. Conflicting input yields 409. Scope a key to tenant, principal and operation ID. Protect unresolved work beyond normal response retention. Persist provider correlations before subsequent steps. A stale lease cannot update the ledger. External systems may still execute an earlier request. After an ambiguous response, reconcile the provider execution before retrying. Require operator resolution if the adapter cannot prove the result.

**Observation consistency.** Record source revision, observed time and receipt time. Preserve the last successful observation during outages. Tombstone resources only after an authoritative deletion or complete authorized sweep. Suppress data when grants are revoked. Deduplicate events by source and event ID, order mutations by resource sequence and recover gaps through reconciliation. Replaying observations never creates commands.

**Provider webhooks.** Treat a webhook as a hint to refresh, not as state. A receiver in the worker boundary verifies its signature, rejects a delivery whose signed timestamp is more than 5 minutes old where the provider signs one, removes duplicates by delivery ID and requests a scoped read. SaaS providers that cannot reach a private receiver need an approved relay or polling. A relay holds no provider credentials and forwards the original body and signature headers unchanged, so the private receiver verifies the provider's signature end to end. A relay can only drop, delay or repeat hints, and the sweeps below recover from all three. Scheduled sweeps run in every case, because webhooks can be lost.

**First import.** Adding an instance starts discovery, not control:

1. Register the instance with no bindings and run a read-only sweep.
2. Assign native scopes to tenants through scope claims.
3. Map resources to components through explicit mappings or operator-reviewed rules.
4. Leave unmatched or multiply matched resources UNASSIGNED and visible only to instance administrators.
5. Enable write capabilities and publish bindings after reviewing routing evaluations.

**Event standards.** Publish an AsyncAPI 3.1 document. Use CloudEvents 1.0 envelopes in structured JSON form, with `sequence`, `tenantid` and `flowid` as extension attributes. A mapping to CDEvents types is not defined yet. Preserve external standard formats, including in-toto statements, SLSA provenance and CycloneDX or SPDX documents. Keep large evidence in authorized stores and reference it by digest. Record separate verification outcomes with trust policy revision, signer, subject and time.

## 12. Version 1 domain contracts

Each contract separates mandatory from optional capabilities. An adapter claims a domain profile only when it passes every mandatory one. All kinds share `id`, `object`, `created_at`, `source` (instance, native reference and observed time) and `origin` (PLATFORM or PROVIDER).

### Source control

| Item | Contract |
|---|---|
| Mandatory | Read and list repositories and commits; resolve a ref to a commit |
| Optional | Read change requests; read and create commit checks |
| Key fields | Repository native ID, default branch, full commit SHA, change request head and merge commits |
| Rules | Store full SHAs. A branch is an observation with a time. Merging change requests is outside version 1 |

### CI

| Item | Contract |
|---|---|
| Mandatory | Read and list pipelines and runs; create a run |
| Optional | Create a pipeline; cancel; retry; jobs; test results; log retrieval |
| Run status | QUEUED, RUNNING, COMPLETED, UNKNOWN |
| Run conclusion | SUCCEEDED, FAILED, CANCELLED, TIMED_OUT, SKIPPED, UNKNOWN |
| Key fields | Requested and actual revision, revision_match, attempt, inputs, produced artifact references |
| Rules | A retry creates a new attempt and preserves the old one. Inputs marked sensitive are rejected; secrets belong in the provider. Refs and inputs follow the pipeline's `allowed_refs` and input constraints (section 6) |

### CD

| Item | Contract |
|---|---|
| Mandatory | Read and list deployments and targets; report sync, health and running digest separately |
| Optional | Create a reconciliation |
| Sync | IN_SYNC, OUT_OF_SYNC, UNKNOWN |
| Health | HEALTHY, PROGRESSING, DEGRADED, SUSPENDED, MISSING, UNKNOWN |
| Rules | A reconciliation applies already declared state. Changing the desired revision goes through source control or a promotion, never through a CD override |

### Release

| Item | Contract |
|---|---|
| Mandatory | Read and list releases, stages and promotions; create a promotion; read executions |
| Optional | Create a release; edit a platform-managed stage; create a verification |
| Promotion status | PENDING, RUNNING, SUCCEEDED, FAILED, PARTIALLY_SUCCEEDED, CANCELLED, UNKNOWN |
| Key fields | Release digest, stage, management_mode, rollout, executions, verification results |
| Rules | A release is an immutable set of artifact digests and a config revision. Tags are resolved to digests at creation. A promotion is not successful until its target reports the expected digest |

A Kargo adapter should refuse writes to instances older than 1.9.10, 1.10.9, 1.11.12 or 1.12.0 on their respective release lines. Earlier versions let a user create a promotion through a generic endpoint without the stage-level permission check [11].

### Infrastructure

| Item | Contract |
|---|---|
| Mandatory | Read and list plans and applies; create a plan; apply an exact plan |
| Optional | Discard a plan; read resource inventory; create a request |
| Plan status | QUEUED, RUNNING, PLANNED, NO_CHANGES, FAILED, DISCARDED, SUPERSEDED |
| Apply status | QUEUED, RUNNING, SUCCEEDED, FAILED, CANCELLED, UNKNOWN |
| Key fields | State owner, configuration revision, plan digest or native plan ID, change counts, destroy flag |
| Rules | Approval binds to one plan. A superseded plan cannot be applied. Native auto-apply must be off for governed workspaces. A failed apply is not retried automatically, because it may be partial |

Do not ingest state files, plan values or outputs. They can contain secrets. Inventory holds resource address, type and provider ID only.

### Artifacts and evidence

| Item | Contract |
|---|---|
| Mandatory, artifacts | Read and list repositories and versions; resolve a tag to a digest; list locations |
| Mandatory, evidence | Read documents by subject digest; create a verification |
| Optional | Copy between repositories; attach evidence; quarantine a version |
| Verification result | PASSED, FAILED, INDETERMINATE |
| Key fields | Media type, digest algorithm and value, subject, signer, trust policy revision, verified time |
| Rules | The API returns locations, never artifact bytes. Missing evidence is INDETERMINATE, not PASSED. A result expires when its trust policy changes. Adapters fetch evidence; the platform verifier, not the adapter, decides PASSED |

### Gate inputs

A release gate, approval or promotion decides on facts that workers report. A compromised adapter must not be able to satisfy a gate alone. Each fact a gate uses records its source, and the gate accepts it only as follows:

| Gate input | Accepted when |
|---|---|
| Revision match for a run | The CI adapter reports the commit, the source control adapter confirms that the commit exists in the pipeline's repository and, where the run produces signed provenance, the provenance names the same commit. The first two come from different instances or, where one instance serves both, from different credentials |
| Artifact digest produced by a run | The registry adapter reports the digest and signed build provenance names that digest as a subject. Without provenance, the digest is UNVERIFIED and cannot satisfy a gate that requires provenance |
| Signature, attestation or SBOM verification | The **platform verifier** checks the original document against the trust policy. It runs in the core trust zone, separate from adapter workers, and adapters only deliver the documents. A result reported by an adapter is never trusted |
| Deployment reached the expected digest | A CD observation and, where the gate asks for it, an independent runtime observation agree |

A gate records which source supplied each input and the verifier's trust policy revision. An input that fails these checks is INDETERMINATE, and the gate fails closed.

## 13. State, security and operations

| Logical store | Required invariant |
|---|---|
| Contracts, implementations, instances and bindings | Immutable approved revisions and compatible capabilities |
| Resources, native references and relationships | Unique scoped identities, reverse lookup and historical ownership |
| Observations and checkpoints | Explicit authority, freshness and scan completeness |
| Requests, operations, attempts and leases | One selected destination per child and stale result rejection |
| Decisions and audit | Actor, tenant, inputs, routing decision, policy revision and result, for allowed and denied requests. Append-only and tamper-evident |
| Inbox, outbox and idempotency records | Atomic intent persistence and replay protection |
| Scope claims | No overlapping claims on one instance |
| Roles, assignments and guardrails | Versioned, within the operator ceiling and never self-granted |
| Delegated grants | One active grant per principal, instance and mode; one principal per instance and provider account; opaque vault reference only |
| Approval requests and decisions | Append-only decisions bound to an action digest |

### Database constraints

Enforce the most damaging failures in the relational store, not only in application code.

| Constraint | Prevents |
|---|---|
| Unique (instance, kind, native key) | Two owners for one native object |
| Unique (tenant, principal, operation ID, idempotency key) | Duplicate commands |
| Unique published (tenant, capability, scope class, scope value) | Static binding conflicts |
| Compare-and-set on (task, generation) | Results from a stale lease |
| Same transaction for resource, operation, audit and outbox | Work that runs without a record |
| Tenant row policy on every tenant table | A missed filter leaking data |
| Partial unique (instance, provider account) on active grants | One provider account backing two people |
| No UPDATE or DELETE privilege on audit tables for any role | Rewriting history |

### Reference database

The reference implementation targets PostgreSQL 16 or later. The schema is one database with a namespace per area: core, registry, catalog, access, delegation, inventory, ledger, events and audit. The vault is a separate store inside the worker boundary.

- **Four database roles** separate API requests, operator administration, catalog imports and the worker side. The API role cannot record a provider outcome, the operator role cannot read tenant content, and the catalog importer cannot classify an environment.
- **Tenant isolation** uses composite foreign keys and row-level security. Each API transaction sets the tenant and principal with transaction-scoped settings (`SET LOCAL` or `set_config(..., true)`), so a pooled connection never carries them into another transaction. With neither set, no rows are visible.
- **Row-level security is forced.** Every tenant table uses `FORCE ROW LEVEL SECURITY`, no runtime role owns a table or holds `BYPASSRLS`, and a migration role that owns the schema is never used by a running service.
- **The worker protocol** is implemented as database functions, so leases, submissions, results and recovery change state in one transaction. Functions that run as `SECURITY DEFINER` set a fixed `search_path`, qualify every object with its schema and are executable only by the worker role.
- **Audit** is an append-only table. Each record carries a hash of the previous record in its tenant's chain. Records are also streamed to a write-once store outside the platform's administrative control, and a periodic job compares the two.
- **Event order** comes from a single publisher that stamps positions after commit. A reader's cursor therefore cannot skip a slow transaction.
- **Application checks remain** for policy evaluation, role ceilings, self-grants through a group or team, and binding choice. The database does not evaluate conditions or guardrails.

### Security model

Authenticate callers with short-lived scoped access tokens and workloads with mutual TLS (section 2). Enforce resource-level grants on every path, including relationship traversal, metadata, diagnostics, subscriptions and replay. Separate registration, binding administration, execution and approval rights. An instance credential is never caller-selectable. Restrict egress to operator-approved endpoints. Reject arbitrary proxy paths, methods and headers. Protect audit records and redact payloads before logging.

| Threat | Control | Remaining risk |
|---|---|---|
| Core compromise | No provider tokens or signing key in core; vault verifies decision, intent token and approval assertions; vault anomaly limits | An attacker can use the authority of people whose unexpired intent tokens it captures while compromised |
| Decision signer compromise | Separate service; key in HSM or KMS; signs only with a valid intent token and approvals; independent signature log | Combined with a core compromise, the same as core compromise |
| Worker compromise | Zone isolation; access tokens only; credential injection where supported; vault rate limits | Tokens in use in that zone are exposed, including long-lived enrolled and SERVICE tokens where injection is not used. The response runbook moves the zone's enrolled grants to REAUTH_REQUIRED, rotates its service credentials and revokes tokens at providers that offer an API for it |
| Confused deputy | Signed task decisions; user identity where enabled; no silent service fallback; `allowed_refs` and constrained inputs | SERVICE capabilities depend on platform checks alone |
| Role or attribute escalation | Operator ceiling, no self-grant, protected attributes, protected catalog associations | A compromised identity provider can assert false groups |
| Grant linked to the wrong person | Single-use session, step-up at the gateway, PKCE and bound `state`, account binding, one principal per provider account | An operator mapping entered wrongly by two operators |
| Portal backend compromise | Token exchange needs the user's identity provider token | Sessions active in the portal during the compromise |
| Stolen API token | 15-minute lifetime; no tokens in URLs; step-up for high-risk actions | Low-risk actions until expiry |
| Malicious operator | Two-person operator actions; tenant-visible operator audit | Two colluding operators |
| Direct provider change | EXCLUSIVE enforcement by default for production promotions and applies; drift detection elsewhere | DETECTIVE reports only after the change |
| Forged gate facts | Independent sources per gate input; platform verifier | Collusion of every source a gate relies on |
| Malicious adapter | Approved package digest, signed release, restricted egress, two-person approval | It holds real authority for its instances |
| Audit tampering | Append-only table, hash chain, external write-once copy | Records not yet streamed when the store is compromised |
| Noisy tenant | Per-tenant queues, quotas and lease fairness | Provider rate limits can still be shared |

### Starting limits

These are proposed defaults for load testing, not measured results. Version 1 has no committed scale target. Design for horizontal API and worker replicas, keep one relational writer, and publish the measured limits of the reference deployment with each release.

| Setting | Proposed default |
|---|---|
| Task lease and heartbeat | 60 seconds and 15 seconds |
| Unapproved request expiry | 72 hours |
| Maximum authority age before reconfirmation | 24 hours; 4 hours for infrastructure applies |
| Idempotency retention | 30 days, and always until the operation ends |
| Cursor lifetime | 24 hours |
| Page size | 25 by default, 100 maximum |
| Stale threshold for active runs and deployments | 2 minutes |
| Stale threshold for inventory | 1 hour |
| Retrieved log retention | 24 hours |
| Direct log download URL | Single use, 60 seconds |
| User API token lifetime | 15 minutes |
| Step-up authentication maximum age | 10 minutes |
| Worst-case offboarding delay | 5 minutes |
| Enrolled token maximum lifetime | 90 days |
| Emergency access maximum duration | 4 hours, reviewed within 24 hours |
| Webhook timestamp tolerance | 5 minutes |
| Audit retention | 13 months, subject to compliance review |

### Operations

Deploy stateless API replicas with one consistent writer for ownership and leases. Isolate rate limits and circuit breakers per provider instance. Track routing conflicts, observation lag, oldest queued task, unknown write outcomes and adapter health. On restore, suspend command dispatch until outstanding writes are reconciled with providers. Writes made after the restore point may be missing from the ledger, so match provider executions by correlation ID before dispatch resumes. Revalidate every grant, because the restored core and the vault may disagree. Keep control-plane state independent of replaceable workload clusters.

## 14. Open-source project model and delivery

The proposed license is Apache-2.0, subject to maintainer approval. Keep the specification, conformance kit, reference service and sample adapters publicly buildable without commercial accounts. A release should include local fixtures for overlapping native IDs, incompatible capabilities and delayed provider outcomes.

| Project area | Contents |
|---|---|
| contracts | Domain schemas, HTTP profile, event schemas, compatibility rules and examples |
| core | Routing, policy interfaces, registry, operation ledger and query projections |
| adapter-protocol | Language-neutral worker protocol and capability manifests |
| conformance | Black-box tests and versioned fixtures runnable against any adapter |
| adapters | Independent examples and links to separately maintained integrations |
| governance | Maintainers, contribution process, design proposals, security reporting and release policy |

Version contracts, protocol and implementations independently. Negotiate the highest mutually supported approved contract within a compatible major version. Reject unsupported combinations at registration. Require a proposal for semantic changes, compatibility checks, migration notes and a deprecation window. A community adapter advertises conformance only for the capability versions it passes. Keep vendor-specific SDKs and commercial dependencies outside core.

### Contributor path

1. Select an existing domain contract or propose a new kind with ownership and lifecycle semantics.
2. Publish a manifest and implement only claimed operations. Document native identity, pagination, status mapping, recovery ability and credential requirements.
3. Run the black-box suite with recorded or synthetic fixtures. Publish results for each claimed capability and version.
4. Release the adapter independently. An operator approves it, configures instances and reviews bindings through routing evaluations.

### Delivery milestones

| Milestone | Scope | Exit test |
|---|---|---|
| 1. Source control and CI | GitHub and Jenkins adapters; custom roles, conditions and visibility tiers; routing, delegation with account binding, vault, decision signer and intent tokens, mutual TLS between zones, ledger, index, logs, append-only audit; catalog feed with file publisher; thin reference UI | Kill a worker at each crash boundary with no duplicate or lost run. A user can sign in, enroll, start a run and read its log from the reference UI |
| 2. CD and release | Argo CD and Kargo; approval inbox; both stage modes; approvals; artifact version identity | Promote to two targets with one failure and correct partial status |
| 3. Infrastructure | Terraform Enterprise; exact-plan approval; isolated worker zone | A changed plan cannot use an earlier approval |
| 4. Artifacts and evidence | Registry and signature adapters; evidence gates | A missing or untrusted attestation blocks a promotion |

GitHub and Jenkins make a useful first pair because they differ in identity, native IDs and submission responses. Releases depend on artifact digests, so basic artifact identity moves into milestone 2. Contracts remain pre-1.0 until two different implementations pass each mandatory profile. Kargo and Terraform Enterprise each need a second implementation or a realistic fake before their contracts stabilize.

### Milestone 1 contract boundary

The milestone 1 OpenAPI documents and the AsyncAPI event stream are the normative wire format for that milestone. Webhook delivery appears in the AsyncAPI document as a preview only. These items are deferred from them:

| Deferred | Reason |
|---|---|
| Change requests, commit checks, jobs, test results and run retry | Optional capabilities, not needed for the exit test |
| `/approval-requests` | Arrives with promotions in milestone 2 |
| Event subscriptions | The portal uses the feed and event streams |
| Access reviews | Assignments and evaluations come first |

Catalog changes that grant access need a decision in milestone 1, before the full approval engine exists. `/protected-changes` covers them with a single decision from one authorized administrator. It uses the same digest and staleness rules, so it can later move onto the approval engine.

### Acceptance criteria

| Scenario | Required result |
|---|---|
| Two CI drivers, three instances, identical native run IDs | Distinct scoped identities and deterministic aggregate pages |
| One implementation exposes SCM and CI | Each capability can be granted or disabled independently |
| Add an instance without a binding | No existing routing changes |
| Add a more specific rule | Only eligible new placements change |
| Two distinct winning bindings | Conflict before any provider call |
| Selected instance is unavailable | Work waits or fails against that instance |
| Duplicate POST and worker crash after submission | One logical operation and reconciliation before any repeat execution |
| One regional promotion succeeds and another fails | Independent child outcomes and explicit partial success |
| Provider disappears during discovery | Stale coverage remains visible without false deletions |
| Tenant attempts cross-scope lookup, embed or cursor reuse | No unauthorized data returned |
| A third-party adapter joins | No changes to core routing or existing client contracts |
| One person connects OAuth and a personal token to one instance | The chosen method is recorded and never switched during an operation |
| Worker credential can write but the user's role cannot | Denied before a task exists |
| Worker receives a task whose target differs from its signed decision | Refused before the vault releases a credential |
| Attribute needed by a condition is missing | The assignment does not apply |
| Administrator tries to widen their own access | Rejected |
| Application administrator assigns a permission above their ceiling | Rejected |
| Catalog feed adds a person to a team that holds a role | No access until approved |
| Catalog team has the same name as an identity provider group | Two separate teams; no shared access |
| Provider is down and an override exists | Details stay hidden |
| New contract version adds a permission | No existing role gains it |
| User has a component role but no provider access | Basic status only; no branch, message or log |
| Restricted repository without provider access | 404, with no trace in lists, counts or search |
| Two replicas refresh one grant together | One refresh reaches the provider and the grant stays active |
| User is disabled while work is queued | Work pauses before any provider call |
| User credential fails and service identity is DENY | Request fails or waits; the service account is never used |
| Branch moves between check and dispatch | Run is MISMATCHED and cannot satisfy a gate |
| Approved inputs or plan change | Approval is STALE and the action does not run |
| Promotion made directly in the provider | Recorded with origin PROVIDER and an ungated-change event |
| Two tenants claim overlapping native scopes | Publication is rejected |
| Component binding violates a production constraint | 422, with no fall-through to another binding |
| Provider-managed and platform-managed stages | Same client calls and response shape |
| Portal page calls without a user token | No tenant data and no writes |
| Catalog feed tries to change a production classification | Rejected; existing gates still apply |
| Catalog feed is empty or stale | Large removal is held; last valid version stays active |
| Portal is offline | Routing, CLI work and approvals continue |
| Users regain native write access under EXCLUSIVE | Scope becomes BROKEN and gated writes stop |
| One provider is down on a component page | Only its section is stale |
| Action was available, then a grant is revoked | The write is rejected despite the earlier evaluation |
| The same task is done from the CLI | Same result, with no portal-only endpoint |
| Core forges a decision for a user with no current intent token | Vault refuses the credential and raises an alert |
| Core requests a SERVICE-mode production apply without approver assertions | Decision signer and vault both refuse |
| User enrolls a personal token that belongs to another account | `ACCOUNT_MISMATCH`; no grant is stored |
| Second person enrolls a provider account already linked to someone | Rejected |
| OAuth callback carries a code started by a different session | Rejected at the gateway |
| Catalog feed moves a repository to a component owned by another team | Held as a protected change; no access changes until approved |
| Catalog feed maps an unclassified repository | It stays hidden until a tenant administrator classifies it |
| New production environment with no tenant choice | Promotions and applies are EXCLUSIVE |
| CI adapter reports MATCHED but source control does not know the commit | Revision is not MATCHED; the gate fails |
| Evidence adapter reports PASSED for a bad signature | The platform verifier's result decides; the gate fails |
| Portal backend requests a token without a user's identity provider token | Rejected |
| Token sent in a query string | 400; the token is not logged |
| Log download URL reused | Second use is refused |
| SERVICE-mode run requested on an unprotected branch for production | `REF_NOT_ALLOWED` |
| SERVICE-mode run with a free-form string input | Rejected before a task exists |
| Push deprovisioning signal is lost | Work stops within 5 minutes of the identity provider change |
| One operator approves an adapter package alone | Not activated until a second operator approves |
| Audit row changed directly in the database | Hash chain check fails and the external copy differs |
| Pooled connection reused after a tenant request | Next transaction sees no rows until it sets its own tenant |
| Event subscription endpoint resolves to a private address | Delivery refused |
| Emergency access activated | Tenant administrators alerted; access ends within 4 hours; review required |

## 15. Open decisions and references

The design assumes a centrally indexed read path, one authoritative destination per mutation target and outbound worker connections. No live behavior or implementation is claimed. Provider facts were checked against the linked sources on 26 December 2026 and should be rechecked against deployed versions.

### Open decisions

| # | Question | Draft position | Needed by |
|---|---|---|---|
| 1 | What minimum enforcement level should operators set for production? | Resolved: EXCLUSIVE for production promotions and infrastructure applies, lowered only by a two-person operator action (section 8) | — |
| 2 | Which policy engine implements the authorization interface? | Interface and semantics fixed; engine not selected | Milestone 1 |
| 3 | Which vault and identity provider are the reference choices? | Interfaces only; no product selected. The identity provider must support token exchange (RFC 8693), rich authorization requests (RFC 9396), `acr` and `auth_time` claims, SCIM and Shared Signals | Milestone 1 |
| 8 | What happens with an identity provider that cannot issue digest-bound intent tokens? | A platform-run token service that the identity provider federates to, in its own trust zone. It is not the core | Milestone 1 |
| 9 | Which providers support credential injection at the egress proxy? | Required for the reference adapters where the provider uses header authentication; spike for Jenkins and TFE | Milestone 1 |
| 4 | Are ref-based runs acceptable for release builds? | No; require EXACT or a MATCHED result | Milestone 1 |
| 5 | Protocol support period and license | Apache-2.0 proposed; period undecided | Before 1.0 |
| 6 | Which portal is used? | Undecided; a file publisher stands in | Before the full portal build |
| 7 | When should API-owned service creation be designed? | After version 1 | After milestone 4 |

### Provider facts cited

1. [GitHub: refreshing user access tokens](https://docs.github.com/en/enterprise-server@3.20/apps/creating-github-apps/authenticating-with-a-github-app/refreshing-user-access-tokens)
2. [GitLab: OAuth 2.0 API](https://docs.gitlab.com/api/oauth2) and [REST authentication](https://docs.gitlab.com/api/rest/authentication)
3. [Jenkins: authenticating scripted clients](https://www.jenkins.io/doc/book/system-administration/authenticating-scripted-clients/)
4. [Argo CD: API authorization](https://argo-cd.readthedocs.io/en/stable/developer-guide/api-docs/)
5. [Kargo: access controls](https://docs.kargo.io/user-guide/security/access-controls)
6. [Terraform Enterprise: API tokens](https://developer.hashicorp.com/terraform/enterprise/users-teams-organizations/api-tokens)
7. [GitHub workflow dispatch schema (third-party mirror)](https://makeshift.github.io/github-api-json-schema/latest/actions/create-workflow-dispatch.json)
8. [GitLab: pipelines API](https://docs.gitlab.com/api/pipelines)
9. [GitHub: workflow dispatch returns run IDs](https://github.blog/changelog/2026-02-19-workflow-dispatch-api-now-returns-run-ids)
10. [Jenkins: remote access API](https://www.jenkins.io/doc/book/using/remote-access-api/)
11. [Kargo CVE-2026-77623](https://osv.dev/vulnerability/CVE-2026-77623)

### Standards and guidelines


- [Zalando RESTful API and Event Guidelines](https://opensource.zalando.com/restful-api-guidelines/)
- [Stripe API](https://docs.stripe.com/api), [idempotency](https://docs.stripe.com/api/idempotent_requests) and [pagination](https://docs.stripe.com/api/pagination)
- [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html), [OpenAPI 3.2](https://spec.openapis.org/oas/v3.2.0.html) and [AsyncAPI 3.1](https://www.asyncapi.com/docs/reference/specification/v3.1.0)
- [CloudEvents](https://github.com/cloudevents/spec) and [CDEvents](https://cdevents.dev/)
- [in-toto](https://github.com/in-toto/attestation), [SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance) and [OCI distribution](https://github.com/opencontainers/distribution-spec)
