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
| Approvals | Decided in the platform | Each tenant chooses per environment whether to prevent or detect provider bypass (section 8) |
| Component catalog | Authoritative in the portal's catalog | The API imports a validated copy and protects security-sensitive fields |
| Portal product | Undecided | The catalog feed and portal contract are product-neutral |
| Service creation | Outside version 1 | Version 1 starts from existing services |
| Caller identity | Platform-issued tokens bound to one tenant or to installation authority | The identity provider proves who signed in, and the platform decides what the caller may act on |
| Credential gateway | One gateway and one vault per worker zone | Enrollment completes inside the zone, and the core keeps only references |
| Service principals | Created by the installation operator inside one tenant | Automation uses the same role model and can never enroll or approve |
| Tenants | Created by the installation operator with a first administrator | Someone is responsible for a tenant's access from its first day |
| Instance retirement and migration | Retirement is an instance state and migration is an operator-run operation | History survives both, and nothing moves silently |

### Tenancy

A tenant is an isolated business unit inside one organization. It owns applications, components, environments, bindings, policies and approval groups. The installation has one operator team that owns contracts, implementations and shared instances.

- A tenant token carries exactly one tenant. An installation operator uses a separate installation token that carries no tenant and cannot read tenant content. No token has both. A person who belongs to two tenants uses two tokens. A tenant is never chosen by a request header or body.
- An instance is either tenant-owned or shared. A shared instance is available to a tenant only through a **scope claim**: a GitHub organization, Jenkins folder, Argo CD project, Kargo project, Terraform Enterprise organization or registry namespace.
- Scope claims on one instance cannot overlap, including by path prefix. Publication rejects an overlap.
- A native object has one owning tenant across the installation. Another tenant can hold a read-only reference through an explicit share.
- Version 1 has no cross-tenant mutations or cross-tenant promotions.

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
  Workers[Private adapter workers] -->|Lease tasks and report results| WorkerAPI[Worker API]
  WorkerAPI --> Ledger
  Workers -->|Observations| Ingest[Observation API]
  Ingest --> Index
  Users[User browser] -->|Private enrollment| Gateway[Credential gateway]
  Gateway -->|Session and completion| WorkerAPI
  Gateway -->|Store credential| Vault[(Credential vault)]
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

**Trust zones.** The core holds intent, routing and audit. The worker boundary holds provider credentials and provider network access. A compromise of the core can request approved typed work, but cannot read a provider token. A compromise of one worker zone exposes only the instances assigned to that zone. Use a separate zone, vault and worker identity for infrastructure instances.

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
| Platform | /operations, /approval-requests, /protected-changes, /delegated-grants, /enrollment-sessions, /tenants, /service-principals, /provider-instances, /provider-bindings, /resource-migrations, /scope-claims, /action-evaluations, /search-results, /events, /event-streams, /event-subscriptions | Execution, approval, delegation, discovery, provenance and administration |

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

### Retirement and migration

**Retirement.** An operator retires an instance through `PATCH /provider-instances/{id}` with the expected revision. A retired instance accepts no new bindings, scope claims or worker sessions. Work queued for it is cancelled before submission, and reconciling work finishes first. Its resources, observations and historical references stay, so audit records and gates that depend on earlier results keep working. Retirement can be undone while the instance's scope claims remain.

**Migration.** Moving resources between instances is an installation operation, because it changes who owns native objects across every tenant.

1. An operator creates a migration with `POST /resource-migrations`, naming the source and destination instances, a kind and a native scope. The destination must be approved, compatible and free of an overlapping scope claim.
2. The core freezes new mutations on the affected resources and waits for their outstanding work to end or expire.
3. The core verifies that each resource exists on the destination with the expected native identity and that the destination's manifest covers its capabilities. A resource that cannot be verified stays on the source and is reported.
4. The core switches the owning instance with an expected revision and records the previous owner, so historical links survive.
5. A resource that is genuinely new on the destination receives a new platform ID and a successor relationship.

Each phase records its progress. An operator can stop a migration before the switch with no effect, and `GET /resource-migrations/{id}` reports the counts and the resources that stayed behind. Migration is outside milestone 1 (section 14).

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
- **Temporary elevation** creates an assignment with a reason, approval and mandatory expiry. Until the approval engine exists, the approval is a protected change as defined for milestone 1 (section 14).
- **Recovery** of a tenant with no remaining administrator is an audited operator action.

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

**Restricted resources.** A tenant administrator can mark a repository or other resource restricted. It then needs provider confirmation, or a named exception where confirmation is unsupported, at every tier. Everyone else gets 404, and it is left out of lists, search, summaries, counts, events and coverage. Lists include a restricted resource only while a cached confirmation exists. Opening its direct URL can create that confirmation. A resource with an unknown restriction state is treated as restricted until it is mapped to a component. The flag is owned by the API and the catalog feed cannot clear it.

### Decisions and review

| Endpoint | Purpose |
|---|---|
| /permissions | Published permission catalog with descriptions and risk level |
| /roles, /role-assignments, /guardrails | Versioned administration with If-Match |
| /access-evaluations | Explain one decision, or test a role change without applying it |
| /access-reviews | Periodic review of assignments, elevated access and unused permissions |

- A normal caller learns only the denial code. An administrator can see which layer denied the request.
- Record the assignments, attributes, guardrails and policy revision used for each write.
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

Enrolled tokens are the weakest mode. They are long-lived, often broad and entered by hand. Require an expiry where the provider supports one, and let operators disable this mode per instance.

### Enrollment

1. A write needs a grant that does not exist. The API returns 403 with code `DELEGATION_REQUIRED` and the instance ID. It creates no operation and no enrollment session.
2. The client calls `POST /enrollment-sessions`. The core creates a single-use session and returns its `enrollment_url`. The session is bound to the tenant, principal, instance and expiry.
3. The user's browser opens the credential gateway in the worker boundary. The gateway authenticates the user again and verifies that they match the session. This prevents one user from completing another user's enrollment (section 11).
4. The user authorizes the provider or enrolls a token. The callback terminates at the gateway, never at the core.
5. The gateway asks the provider which account the credential belongs to and stores it in the vault.
6. The core records the grant: principal, instance, provider account, mode, scopes, state and an opaque vault reference.

The gateway must be reachable from user browsers on the private network. It does not need a public listener.

### Grant lifecycle

| State | Meaning | Effect on work |
|---|---|---|
| ACTIVE | Usable, refresh succeeded recently | Work can run |
| REAUTH_REQUIRED | Refresh failed or the provider rejected the credential | Work moves to AWAITING_CREDENTIAL |
| SUSPENDED | Principal is disabled or an operator intervened | New work is rejected and queued work pauses |
| REVOKED | User or operator ended the grant | Queued work is cancelled before submission |

- **Refresh is single-flight.** GitHub and GitLab invalidate the old refresh token, so two worker replicas refreshing together can destroy a grant. The vault takes a per-grant lock, stores the new pair durably, then releases a token.
- **Workers receive access tokens only.** The vault checks the lease, task, instance and grant before each release. Refresh tokens never leave it.
- **Offboarding is immediate.** Disabling a principal in the identity provider suspends every grant. Recheck principal state at submission, not only at admission.
- **Authority has a maximum age.** Work older than its limit moves to PAUSED until the requester reconfirms it, even with a valid token. The age counts from admission or the last reconfirmation. Reconfirming unchanged work does not invalidate its approval.

### Fallback policy

An operator sets `service_identity` to `DENY` or `ALLOW` per instance and capability. The default is `DENY`. When it is allowed, the platform still enforces the caller's role, conditions and guardrails, and the worker adds the requester to provider metadata where a field exists.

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
- Decisions use `POST /approval-requests/{id}/decisions` with the digest the approver reviewed. A mismatched digest returns 409.
- Policy is evaluated at admission and again at submission. Approval does not bypass caller authorization, placement constraints or grant checks.
- Emergency access is a separate capability with its own grant, a required reason and mandatory later review. It does not disable audit.

### What platform-only approval can guarantee

Acting as the real user requires that user to hold native write permission. The same permission lets them go directly to Kargo or Terraform Enterprise and skip the platform. Native auto-promotion and auto-apply also skip it. Each approval-gated instance capability must therefore declare its enforcement level.

| Enforcement | Provider setup | Guarantee |
|---|---|---|
| DETECTIVE | Users keep native write permission | Bypass is possible, detected and reported |
| EXCLUSIVE | Only the platform service account can write; native automation is off | Bypass requires a provider administrator |

EXCLUSIVE uses SERVICE mode, so the provider records the platform and the platform records the person. It is the only setup here that prevents a bypass. DETECTIVE preserves the real user.

**Tenant choice.** A tenant sets the level per environment and capability. New environments start as DETECTIVE. EXCLUSIVE is recommended for production promotions and infrastructure applies.

- The level applies to a scope claim, because provider permissions are set on native scopes. If production and staging share a native scope, they must share a level or be split.
- EXCLUSIVE needs operator approval for SERVICE mode on that capability. The tenant cannot enable a service identity alone.
- An operator can set a minimum level. A tenant can be stricter, never weaker.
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

`revision_match` becomes MATCHED, MISMATCHED or UNVERIFIABLE. A mismatched run is cancelled when supported. Its results and artifacts can never satisfy a gate for the requested commit. The default is EXACT, so a caller must accept the weaker guarantee explicitly.

### Federated collections

GET /pipeline-runs?application_id=app_billing&limit=25&sort=-created_at returns a page from the index. Use an opaque keyset cursor bound to filters, sort, tenant and access context. Sort only by immutable fields in version 1, with stable ID as the tie-breaker. This keeps existing items from being skipped or repeated without retaining index snapshots. Status can still change between pages. Recheck grants on each page. A changed authorization scope invalidates the cursor. Avoid a cross-provider live scan on every page.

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
2. A worker fetches the content and writes it to a tenant-scoped object store.
3. The resource returns a short-lived download URL. For a running job, a client can request the next range from the last offset.

Logs can contain secrets that the provider failed to mask. Keep them briefly, never copy them into events or errors, and audit each retrieval. For a running job, `follow: true` lets one task keep appending output until the job ends or a time limit passes. The client polls by offset instead of creating a task per refresh. Push-based log streaming is outside version 1.

### Event subscriptions

`GET /events` provides a cursor feed. `POST /event-subscriptions` delivers the same events to an operator-approved HTTPS endpoint.

- Delivery is at least once. Events carry an ID and a per-resource sequence, with no ordering across resources.
- Recheck the subscriber's grants at delivery, not only at creation.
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
| INSTANCE_UNAVAILABLE | 503 | Retry after the indicated delay |

A rejection before admission does not consume the idempotency key. Provider rejections after admission appear on the operation as a typed error, because the original HTTP request already succeeded.

## 10. Portal contract

### Boundary

The portal owns navigation, presentation and session handling. The API owns state, authorization, routing, approvals and audit. A portal must be replaceable, and a CLI must be able to do everything the portal can. The portal never calls a provider, holds a provider credential or reimplements a policy rule.

The contracts below are ordinary API resources. There is no private portal endpoint and no trusted portal bypass.

### Authentication

Use a portal backend that keeps tokens out of browser storage. It exchanges the signed-in user's session for a short-lived API token that names the user as subject, the portal as actor, and one tenant.

- Portal pages have no standing authority. Without a user token they can read only public API metadata. The catalog publisher described below is a separate, narrow identity.
- Audit records both the person and the portal. Rate limits apply per user, so one busy page cannot exhaust the quota for everyone.
- Switching tenant obtains a new token. A page never combines two tenants in one request.
- Production approvals and infrastructure applies can require recent strong authentication. This limits what a stolen portal session can do.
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

- `GET /event-streams` offers server-sent events for a bounded set of resource IDs. It resumes from a cursor, and grants are rechecked while it is open.
- An event says that a resource changed. The portal then reads the resource, so there is one representation of state.
- Polling with ETag and `Retry-After` is the supported fallback.
- After a write, the portal navigates to the returned resource immediately. The API reads new local resources from the primary store, so the page does not depend on index lag.

### Display and safety

- Resources include `display_name`, `description` and, where known, `native_url` for "Open in provider". The API accepts only HTTPS links whose host matches the registered instance.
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
| Repository and pipeline associations | Portal catalog proposes; the API checks scope claims |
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

- **Protected changes** are an owner change for a component that has production targets or whose owner is used by an access condition, a change to its application, a team's membership source, or a member added to a team that holds a role. They change who can see or approve work.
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
| POST /lease-verifications | Let the vault confirm that a lease is current before it releases a credential |
| GET /enrollment-sessions/{id} and POST /enrollment-sessions/{id}/completions | Let the gateway read a session and record the connected account |
| POST /delegated-grants/{id}/state-reports | Let the vault report a failed refresh or revocation |
| POST /resource-observations | Submit validated observations, source revisions and discovery checkpoints |

Adapters can publish only authorized kinds and instances. Workers obtain credentials locally. Replica selection can use least-loaded eligible worker or pull-based leasing. Workers processing general builds receive no infrastructure authority.

### Vault protocol

The vault is a private service inside each worker zone. A zone's vault holds credentials only for the instances assigned to that zone, so a compromised zone exposes nothing else. The core never calls the vault and stores only the opaque reference of each credential.

| Endpoint | Caller | Responsibility |
|---|---|---|
| POST /credentials | Credential gateway | Store a credential for the grant the core just recorded and return its opaque reference |
| POST /credentials/releases | Worker | Check the lease, task, instance, grant and remaining lease time, then return one short-lived access token |

- A release presents the worker's workload token, the task decision and the lease. The vault confirms the lease through `POST /lease-verifications` before it releases anything.
- An access token is short-lived and bound to the task. Refresh tokens never leave the vault.
- A release that finds an expired access token takes a per-grant lock, refreshes, stores the new pair durably and then returns a token. A second worker for the same grant waits on the lock (section 7).
- A failed refresh or a provider rejection becomes a grant state report to the core through `POST /delegated-grants/{id}/state-reports`.
- A release for a grant that is not ACTIVE is refused, and the vault deletes the credential.
- The vault accepts calls only from workload tokens whose zone matches and whose role is WORKER or GATEWAY.

### Credential gateway

The credential gateway completes enrollment from a browser. It runs once in each worker zone and needs no public listener. An operator registers each zone's gateway address, and `enrollment_url` points there.

| Route | Purpose |
|---|---|
| GET /enrollments/{session_id} | Read the session from the core, then sign the user in again |
| GET /enrollments/{session_id}/authorization | Start the provider's authorization flow for USER_OAUTH and USER_OIDC |
| POST /enrollments/{session_id}/token | Accept a personal token for USER_ENROLLED_TOKEN |
| POST /enrollments/{session_id}/callback | Receive the provider's authorization response |

- The gateway is a client of the platform sign-in. It requires a fresh authentication and compares the resulting principal with the session's principal. A mismatch is refused and audited.
- A session is single-use. A failed enrollment needs a new session.
- The provider's authorization response carries a state value bound to the session, so a callback for one session cannot complete another.
- The return address comes from the operator allowlist registered for the zone.
- A personal token is submitted once over HTTPS, written straight to the vault and never logged. The gateway asks the provider which account it belongs to before storing it.
- After the credential is stored, the gateway posts the connected account to `POST /enrollment-sessions/{id}/completions`, and the core records the grant.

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

**Provider webhooks.** Treat a webhook as a hint to refresh, not as state. A receiver in the worker boundary verifies its signature, removes duplicates and requests a scoped read. SaaS providers that cannot reach a private receiver need an approved relay or polling. Scheduled sweeps run in every case, because webhooks can be lost.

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
| Rules | A retry creates a new attempt and preserves the old one. Inputs marked sensitive are rejected; secrets belong in the provider |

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
| Rules | The API returns locations, never artifact bytes. Missing evidence is INDETERMINATE, not PASSED. A result expires when its trust policy changes |

## 13. State, security and operations

| Logical store | Required invariant |
|---|---|
| Contracts, implementations, instances and bindings | Immutable approved revisions and compatible capabilities |
| Resources, native references and relationships | Unique scoped identities, reverse lookup and historical ownership |
| Observations and checkpoints | Explicit authority, freshness and scan completeness |
| Requests, operations, attempts and leases | One selected destination per child and stale result rejection |
| Decisions and audit | Actor, tenant, inputs, routing decision, policy revision and result |
| Inbox, outbox and idempotency records | Atomic intent persistence and replay protection |
| Scope claims | No overlapping claims on one instance |
| Roles, assignments and guardrails | Versioned, within the operator ceiling and never self-granted |
| Delegated grants | One active grant per principal, instance and mode; opaque vault reference only |
| Approval requests and decisions | Append-only decisions bound to an action digest |
| Tenants, principals and service principals | A recorded first administrator for each tenant, and service principal secrets held only as digests |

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

### Reference database

The reference implementation targets PostgreSQL 16 or later. The schema is one database with a namespace per area: core, registry, catalog, access, delegation, inventory, ledger, events and audit. The vault is a separate store inside the worker boundary.

- **Four database roles** separate API requests, operator administration, catalog imports and the worker side. The API role cannot record a provider outcome, the operator role cannot read tenant content, and the catalog importer cannot classify an environment.
- **Tenant isolation** uses composite foreign keys and row-level security. Each API transaction sets the tenant and principal. With neither set, no rows are visible.
- **The worker protocol** is implemented as database functions, so leases, submissions, results and recovery change state in one transaction.
- **Event order** comes from a single publisher that stamps positions after commit. A reader's cursor therefore cannot skip a slow transaction.
- **Application checks remain** for policy evaluation, role ceilings, self-grants through a group or team, and binding choice. The database does not evaluate conditions or guardrails.

### Caller identity

The platform issues its own access tokens. The identity provider proves who signed in. It does not decide what that caller may act on, and the API accepts no identity provider token directly.

| Claim | Meaning |
|---|---|
| `iss`, `aud` | The platform, and the audience. The audience is the resource API or the worker API, and a token for one is invalid at the other |
| `sub` | The principal ID assigned by the platform |
| `tenant_id` | The one tenant. Present on a tenant token and absent on an installation token |
| `installation` | `true` on an installation token and absent otherwise. Exactly one of `tenant_id` and `installation` is present |
| `client_id` | The acting client, such as the portal or a CLI. Audit records it beside the principal |
| `groups` | The identity provider groups of the person at sign-in, for audit and diagnostics |
| `auth_time`, `acr` | When and how strongly the person last authenticated |
| `exp`, `jti` | The expiry and a unique token ID |

**Exchange.** The portal backend and a CLI sign the person in through the organization's identity provider. The platform's token endpoint completes the sign-in and lists the tenants that person belongs to. The caller selects one, and the exchange returns a token bound to it. A request never carries a tenant, and switching tenant means a new exchange (section 10).

**Revocation.** Tokens last 10 minutes. Expiry alone cannot meet the 60-second revocation target, so the platform keeps a revocation list of disabled principals, revoked service principals and suspended tenants, and checks it on every request.

**Group membership.** The platform holds each principal's current groups. Sign-in refreshes them, an identity provider change updates them at once and a periodic resync covers a lost change. A role condition reads that record and never the `groups` claim, which is a snapshot for audit.

**Workload tokens.** Workers, the vault and the gateway authenticate with the same token format and a different audience. `worker_zone` names one zone and `workload_role` is WORKER, VAULT or GATEWAY. A task decision's `aud` is the worker zone, so a decision is valid in one zone only. How a workload first proves its identity is open decision 8.

### Signing keys

The core signs access tokens and task decisions. It publishes its public keys at a JWKS endpoint, and workers, the vault and the gateway fetch them at startup and refresh them hourly. Keys rotate every 90 days. During rotation the previous key stays published for 24 hours, which exceeds every lifetime the core signs. A compromised key is removed from the published set at once, and the audit records the removal. Provider webhook signatures are verified with the provider's own key, which is held in the worker zone and never in the core.

### Service principals

Automation authenticates as a service principal. It uses the same tokens, roles, conditions and guardrails as a person, with three differences: it cannot enroll or hold a delegated grant, it cannot hold approval permissions (section 6), and it cannot sign in through the identity provider.

- An installation operator creates a service principal with `POST /service-principals`, naming an owner, one tenant and an optional expiry. Every service principal is bound to one tenant, and `installation` is never issued to one.
- The platform issues one secret at creation, shows it once and stores only its digest. A service principal exchanges its secret for an access token at the platform's token endpoint.
- `POST /service-principals/{id}/credential-rotations` creates a new secret, and the old one stops working after 24 hours. `POST /service-principals/{id}/revocations` ends the principal at once.
- Roles come only from assignments, which a tenant administrator grants like any other principal. The operator who created the service principal holds no authority over it beyond revocation, and the audit records both.
- The catalog publisher for milestone 1 is a service principal limited to catalog snapshots for named tenants (section 10).

### Tenants

The installation operator creates and suspends tenants. Tenant content stays with tenant tokens.

- `POST /tenants` creates a tenant and names its first tenant administrator in the same request.
- **Recovery.** When a tenant has no remaining administrator, an operator adds one with `POST /tenants/{id}/administrators`. The request needs a reason, and the audit record names the operator and the new administrator. The operator still cannot read tenant content.
- **Suspension.** `PATCH /tenants/{id}` suspends a tenant. Suspension rejects every write and keeps reads for audit, and it takes effect within 60 seconds like a revocation. The same operation restores a tenant.
- Version 1 does not delete a tenant. Its history remains, because operations, approvals and audit refer to it.

### Security model

Authenticate callers with scoped access tokens and workers with workload identities. Enforce resource-level grants on every path, including relationship traversal, metadata, diagnostics, subscriptions and replay. Separate registration, binding administration, execution and approval rights. An instance credential is never caller-selectable. Restrict egress to operator-approved endpoints. Reject arbitrary proxy paths, methods and headers. Protect audit records and redact payloads before logging.

| Threat | Control | Remaining risk |
|---|---|---|
| Core compromise | No provider tokens in core; vault checks each lease | An attacker can request work that active grants allow |
| Worker compromise | Zone isolation; access tokens only; vault rate limits | Tokens in use in that zone are exposed |
| Confused deputy | Signed task decisions; user identity where enabled; no silent service fallback | SERVICE capabilities depend on platform checks alone |
| Role or attribute escalation | Operator ceiling, no self-grant, protected attributes | A compromised identity provider can assert false groups |
| Grant linked to the wrong person | Single-use session and second authentication at the gateway | Shared provider accounts |
| Direct provider change | EXCLUSIVE enforcement or drift detection | DETECTIVE reports only after the change |
| Malicious adapter | Approved package digest, signed release, restricted egress | It holds real authority for its instances |
| Noisy tenant | Per-tenant queues, quotas and lease fairness | Provider rate limits can still be shared |
| Stolen access token | 10-minute lifetime, revocation list and audience separation | Use within its lifetime, bounded by the victim's roles |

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
| Audit retention | 13 months, subject to compliance review |
| Access token lifetime | 10 minutes |
| Service principal credential rotation overlap | 24 hours |
| Signing key rotation | 90 days, with the previous key published for 24 hours |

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
| 1. Source control and CI | GitHub and Jenkins adapters; custom roles, conditions and visibility tiers; routing, delegation, vault, ledger, index, logs; catalog feed with file publisher; thin reference UI | Kill a worker at each crash boundary with no duplicate or lost run. A user can sign in, enroll, start a run and read its log from the reference UI |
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
| `/resource-migrations` | No instance changes hands in the exit test |

Catalog changes that grant access need a decision in milestone 1, before the full approval engine exists. `/protected-changes` covers them with a single decision from one authorized administrator. It uses the same digest and staleness rules, so it can later move onto the approval engine. Temporary elevation uses the same decision (section 6).

Tenant creation and service principals are part of milestone 1, because every exit test needs a tenant and the file publisher is a service principal.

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
| A token carries a tenant and installation authority | Rejected before any evaluation |
| A person is removed from an identity provider group | Assignments that depend on it stop applying within 60 seconds |
| Two workers release one expired grant at once | One refresh reaches the provider and both receive a token |
| A different person opens an enrollment URL | Refused, and no credential is stored |
| A service principal tries to enroll or approve | Rejected |
| An operator retires an instance | New placement is rejected and earlier results still satisfy gates |

## 15. Open decisions and references

The design assumes a centrally indexed read path, one authoritative destination per mutation target and outbound worker connections. No live behavior or implementation is claimed. Provider facts were checked against the linked sources on 26 December 2026 and should be rechecked against deployed versions.

### Open decisions

| # | Question | Draft position | Needed by |
|---|---|---|---|
| 1 | What minimum enforcement level should operators set for production? | None; tenants choose, starting from DETECTIVE | Milestone 2 |
| 2 | Which policy engine implements the authorization interface? | Interface and semantics fixed; engine not selected | Milestone 1 |
| 3 | Which vault and identity provider are the reference choices? | Interfaces fixed in this document; no product selected | Milestone 1 |
| 4 | Are ref-based runs acceptable for release builds? | No; require EXACT or a MATCHED result | Milestone 1 |
| 5 | Protocol support period and license | Apache-2.0 proposed; period undecided | Before 1.0 |
| 6 | Which portal is used? | Undecided; a file publisher stands in | Before the full portal build |
| 7 | When should API-owned service creation be designed? | After version 1 | After milestone 4 |
| 8 | How does a workload prove its identity before it receives a token? | Mutual TLS with a certificate issued per zone; not yet built | Milestone 1 |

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
- [OpenID Connect Core](https://openid.net/specs/openid-connect-core-1_0.html), [RFC 7519](https://www.rfc-editor.org/rfc/rfc7519.html) and [RFC 7517](https://www.rfc-editor.org/rfc/rfc7517.html)
- [in-toto](https://github.com/in-toto/attestation), [SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance) and [OCI distribution](https://github.com/opencontainers/distribution-spec)
