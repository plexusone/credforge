# ROADMAP: credforge

**Initiative:** INIT-CREDFORGE-001

Phases group the work; each phase's status follows from its items.

## Phase 1: Observe and compare (read-only)

Released in v0.1.0.

| ID | Item | Status |
|---|---|---|
| RMI-CREDFORGE-001 | Core model: keys, scopes, observations, references, findings, and `Compare` with every rule | done |
| RMI-CREDFORGE-002 | `Record`: log unrecorded stores as `created` and changed stores as `deployed` | done |
| RMI-CREDFORGE-003 | Targets file: bindings from store type and account to connections, with a generated schema | done |
| RMI-CREDFORGE-004 | GitHub observers: Actions repository secrets and workflow `secrets.NAME` references | done |
| RMI-CREDFORGE-005 | AWS SSM observer: parameter names and last change, one level per directory | done |
| RMI-CREDFORGE-006 | `credforge check` and the embeddable command tree, with `--record`, `--fail-on` and JSON output | done |

## Phase 2: More of the world

| ID | Item | Status |
|---|---|---|
| RMI-CREDFORGE-007 | GitHub organization and environment secrets, with an organization secret's selected repositories | planned |
| RMI-CREDFORGE-008 | Issuer observations: fine-grained tokens granted to an organization, their expiry and repositories, against entitlements | planned |
| RMI-CREDFORGE-009 | A scheduled check in CI, with the report as an artifact | planned |
| RMI-CREDFORGE-016 | `cli.Check`: the check command alone, for a host tool's own command tree | done |
| RMI-CREDFORGE-017 | Review page: a local page over the registry, event log and live check, saving review decisions and events | done |

## Phase 3: Install and rotate

| ID | Item | Status |
|---|---|---|
| RMI-CREDFORGE-010 | Destinations: write GitHub Actions secrets (sealed) and SSM `SecureString` parameters | done |
| RMI-CREDFORGE-011 | `push`: from a master copy named by an OmniVault URI to every store, recording `deployed` | planned |
| RMI-CREDFORGE-012 | `rotate`: generate self-issued values, write the master copy and every store, record `rotated` | planned |
| RMI-CREDFORGE-013 | Plans: every write listed and confirmed before it applies; `--dry-run` | planned |
| RMI-CREDFORGE-018 | `install`: a value read once from the terminal, written to every store, recorded with its expiry, after its writes are listed and confirmed | done |
| RMI-CREDFORGE-019 | Probes: a GitHub token reads each repository its entitlements name before it is written, and GitHub's reported expiry is recorded | done |
| RMI-CREDFORGE-020 | `generate`: make random values and keys from `generation.format` where no primary store holds one, create-only, recorded as `created` | done |
| RMI-CREDFORGE-021 | `setup`: a systemspec-runbook runbook built from the registry for one system, run, checked and recorded step by step | done |
| RMI-CREDFORGE-022 | `install` refuses a credential whose primary stores are named for different values | done |

## Phase 4: Frameworks

| ID | Item | Status |
|---|---|---|
| RMI-CREDFORGE-014 | App credential manifests: an app declares the credentials it reads, checked against the registry | planned |
| RMI-CREDFORGE-015 | Connection credentials: a connections library reports its stored credentials' metadata as observations | planned |

## Phase 5: Issuer catalog

What a service decides about the credentials it issues, so a registry
built in Go fills in only its deployment's part.

| ID | Item | Status |
|---|---|---|
| RMI-CREDFORGE-023 | `catalog`: a Resend sending key and its sending domain | done |
| RMI-CREDFORGE-024 | A Google OAuth sign-in client and the consent screen it is made under | planned |
| RMI-CREDFORGE-025 | A Stripe restricted key, its webhook signing secret and the webhook endpoint | planned |
| RMI-CREDFORGE-026 | A Slack incoming webhook that posts to one channel | done |
