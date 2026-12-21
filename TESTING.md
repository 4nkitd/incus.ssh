# Verification records

## v0.6.1 OpenTunnel certificate hardening

`go vet ./...` and `go test -race -count=1 ./internal/opentunnel/... ./internal/sharing/... ./integration/...` passed on macOS arm64 with Go 1.27.4, along with the six documentation site tests. Unit tests cover trimmed PEM certificates, empty and trailing-newline chain shapes, malformed and reserved chain blocks, reversed issuer order, literal probe SAN rejection, future-dated renewal deferral and normalized on-disk PEM. The fake relay and native/sharing fixtures now return trimmed certificates with PEM chains.

The full unfiltered suite hit the documented macOS PTY timeout in `internal/incus` (unchanged packages), so the Linux builder race suite remains the reference for full coverage. The v0.6.1 archives were cross-built on macOS arm64 with Go 1.27.4 after the cosmic builder became unavailable: the Darwin binary reported `incus.ssh v0.6.1`, archive entry allowlists and SHA-256 checksums matched `scripts/release.sh`, and the Linux binary was built with the same embedded version but not executed natively.

## v0.6.0 direct guest SSH

The Linux amd64 builder passed `go test -race -count=1 ./...`, `go vet ./...` and `go mod verify` with Go 1.27.4. Transport tests used a loopback gateway and a fake backend. A stock OpenSSH client verified binary stdin/stdout, separate stderr and exit code 37. Other tests covered guest selection, wrong keys, ownership, shell versus exec and rejection of the management SFTP subsystem on direct logins. The opt-in native Incus QA suite was not enabled on this builder.

## v0.5.1 browser terminal checkpoint, November 11-12, 2026

The v0.5.1 terminal and table-action changes were tested on an approved disposable Ubuntu host with Incus 7.0.2 and Go 1.27.4. Production credentials and data were not copied to it.

- The complete Linux race suite and vet passed, as did ten repeated terminal race runs, module verification and six site tests.
- Native WebSocket-to-Incus PTY tests passed shell input/output, resize, Ctrl-C, Unicode and exit status. Unit tests cover authentication, foreign-container denial, exact Origin/query rejection, revocation/disconnection, blocked guest input, shared concurrency and output flow control.
- Helium connected through a real Caddy proxy to the shipped hardened non-root gateway service. Browser typing, Ctrl-C and a 60-KiB paste completed in a real Alpine guest. At 390 pixels the terminal stayed inside the page without whole-page horizontal overflow.
- Table Stop and Restart actions worked through confirmation dialogs. Opening Terminal while stopped, then starting from the header, rendered and connected the terminal. Delete rejected a wrong confirmation name, then removed only the disposable fixture when the correct name was entered.
- Signing out ended the native exec operation. No browser errors were recorded. The isolated native test project was empty after cleanup.
- Review fixes added a separate bounded input pump and acknowledged input pacing, and made the terminal panel reconcile a stopped-to-running transition. Tests wait for hijacked HTTP handlers before removing their private state directories.

Terminal input/output is not an audit recording. Detached guest processes may outlive a connection. Release archive checksums, license packaging and native binary smoke tests are verified during `scripts/release.sh v0.5.1`.

## v0.5.0 running-capacity and upgrade checkpoint

November 11, 2026. Testing used an approved disposable Ubuntu builder with Go 1.27.4. No production data or credentials were copied to it.

- Rehearsed Incus 6.0.7 to 7.0.2, rollback to 6.0.7, and another upgrade to 7.0.2. Native Ubuntu and nested-Docker fixtures preserved their original data and writes made after the first upgrade. Rollback restored old packages and the offline database while retaining current guest volumes.
- Full Linux race tests passed with the running-only admission changes. Unit regressions cover stopped inventory, frozen/uncertain states, the minimum memory reservation, restart accounting, concurrent admissions, cancellation before acknowledgement, durable uncertain journals across backend restart, and completed-operation reconciliation.
- Native running-only tests passed with conflicting Incus aggregate quotas removed. Confirmed stopped containers consumed no running budget; starts respected the configured budget.
- A native delayed-start hook proved that disconnecting a client did not free its pending start's reservation. The daemon finished the start, a second admission was refused, and stopping the first container released capacity.
- Native OCI hosting and all five development-box probes passed again on Incus 7.0.2. The opt-in native SCP/private-relay test was not enabled in this checkpoint; its earlier native results are recorded below.
- Independent reviews found cancellation windows before and after operation registration. The fix initializes new containers stopped, journals starts before submitting them, retains mutation ownership after client disconnection, and fails closed on unacknowledged operations. Release-license discovery now uses the same sanitized dependency environment as both packaged targets.
- The actual non-root systemd service passed an uncached BusyBox OCI deployment, UI/authentication checks, guest execution, stop/start/restart and deletion. The shipped `ProtectSystem=strict`, `NoNewPrivileges`, writable-path policy, 384-MiB service memory cap and 128-task cap remained active. Its completed admission journal was empty.
- The final Linux race suite, vet and module verification passed after the Incus 6-compatible start-query fix. `govulncheck@v1.9.0` found no reachable vulnerabilities or affected imported packages; one advisory remained in an unused required module.

Running-only mode is a single-gateway policy, not a host-global scheduler. An unacknowledged start can require operator reconciliation; see [the recovery procedure](docs/ui.md#running-only-resource-budgets). Deployment verification and final archive checks are separate from these source/native results.

## Hosting panel checkpoint, November 11, 2026

No existing server was upgraded or modified during this preview checkpoint. Builds and native tests used an explicitly approved disposable Ubuntu VM with Incus 7.0.2 LTS.

- Full unfiltered Linux race suites passed as an ordinary user and as root with `NO_COLOR=1`. `go vet ./...` and `go mod verify` passed.
- Native tests deployed Nginx from Docker Hub and Podinfo 6.17.0 from an HTTPS GHCR reference. They verified ownership, real HTTP proxying, environment editing without automatic restart, runtime readings, console logs, boot-bound publishing and filesystem persistence across stop/start. Test guests were removed afterward.
- All five requested development boxes stayed running and passed their probes: Kali identified itself as Kali; Alpine reported 3.24.4; Go reported 1.27.4; PHP reported 8.5.12; Python reported 3.15.2 with pip 26.2.2. These are observed versions of floating image tags, not permanent version guarantees.
- Native testing caught two issues that fixtures could not: `oci.entrypoint` requires shell-quoted argv, not a JSON array; and login-shell profiles remove the Go image's toolchain PATH. Fixed startup syntax and non-login OCI shell handling passed repeat native tests. Native system-container shell behavior remains unchanged.
- Actual Incus cache metadata confirmed OCI images are also typed `container`; the legacy native-image catalog now excludes `properties.type=oci`, and native creation rejects cached OCI fingerprints. New tests cover that boundary.
- Browser checks passed the guided custom-registry deployment, environment redaction, pending-restart warnings, log filtering, commands, publishing, restart revocation, deletion confirmation, all five preset entries, icons, theme switching and sign-out. Widths of 390 and 320 pixels had no page-level horizontal overflow. These browser checks use a labelled sample backend, not a deployed server.
- Browser regressions passed external-state reconciliation without losing drafts, delayed mutation completion across tabs/services, disabled actions on stopped services, environment-load retry, visible post-mutation refresh errors, modal-safe toast deferral and removal of stale restart warnings on deletion. No uncaught browser errors were recorded.
- Independent read-only backend and frontend reviews found and verified fixes for valid OCI reference grammar and the asynchronous UI/toast issues. Final reviewed sources had no remaining concrete blockers.

The vulnerability scan found reachable standard-library advisory `GO-2026-6859` in Go 1.27.3. The module now selects Go 1.27.4. The full non-root Linux race suite, vet/module checks and root native hosting/development-box tests passed again with 1.27.4. The final scan found zero reachable vulnerabilities and zero affected imported packages, with one advisory in an unused required module. Previously deployed binaries are not patched by changing the source toolchain.

Final Linux amd64 preview candidate: `v0.5.0-ui-preview`, built with Go 1.27.4, SHA-256 `d3f05cbe1cf7a076d41155c124cc6a9e13f1aaa8e1ef4850811b54742b43066d`. The artifact was retrieved and checksum-verified, the native test project was empty, and the disposable VM was deleted. This is not the subsequently packaged release artifact.

Per-host deployment gates include an approved Incus upgrade where needed, Caddy `/ui` routing, application-domain DNS/TLS configuration, and live acceptance. Public wildcard ACME, WebSockets, private-registry credentials, Compose, backups/volume management and a browser PTY are not claimed.

## Unreleased REST/MCP local checkpoint

November 10, 2026, macOS. No production services, Linux packages, DNS or firewall rules were changed.

- `go test -race ./internal/controlapi ./internal/command ./internal/app ./integration` passed. API package statement coverage is 90.2%. Tests cover hash-only token persistence, principal binding, SSH management commands, token rotation/disable, active-request cancellation, Host/Origin rejection, strict JSON, limits, output truncation, and lifecycle sharing revocation.
- An official Go MCP client connected to a loopback HTTP test server, discovered all eight tools, called lifecycle and execution operations against a fake backend, rejected invalid arguments, and lost access after token rotation. Legacy 2025-06-18 and current 2026-07-28 HTTP fixtures exercise cancellation and deadlines.
- `go run ./cmd/incus-for-devs setup-api --domain api.example.com` printed the no-change plan. Domain/configuration validation and the generated Caddyfile have unit tests. The root-only apply path has not been exercised on Linux.
- `go test -race -count=1 -timeout 90s -skip 'PTY|ProcessGroup|TestSequentialExecsReleasePersistentContextReader' ./...` passed. This is a filtered suite, not a full-suite pass. The sequential-exec test's PTY branch failed on this Mac and failed identically in a separate clean export of untouched `HEAD`. Existing PTY/process-group exclusions remain documented below.
- `go vet ./...`, `go mod verify`, `git diff --check` and `bash -n install.sh` passed. `govulncheck@v1.9.0` found no reachable vulnerabilities or affected imported packages, with one advisory in an unused required module.
- Independent review found an embedded-buffer `ReadFrom` path that bypassed the execution output cap. A named buffer and real subprocess-pipe regression fixed it. The reviewer reran the regression under `-race` and found no remaining concrete bugs in the follow-up changes.

Release gates remain: Ubuntu Caddy package/systemd setup, actual public ACME HTTPS, real Incus lifecycle and guest execution through REST/MCP, and the full unfiltered Linux race suite. A generated config or service-start request does not establish public HTTPS readiness.

## v0.4.0 release preparation

The source and onboarding checks below establish the tested behavior for v0.4.0. Release archives are built with an embedded version on Linux amd64, verified against an explicit file allowlist, and accompanied by SHA-256 checksums. The standalone installer is pinned after archive creation so its checksum does not form a circular dependency with an archive containing itself. Final artifact/publication checks are recorded in the GitHub release notes and checksum asset.

SCP/SFTP is included in this version and requires a guest SFTP server. HTTPS sharing is included as an experimental, optional capability. Public hosted OpenTunnel API/ACME and long-lived renewal remain unverified; the loopback/native checks below do not imply hosted-service or production activation.

## Onboarding and website pre-release checkpoint

October 29, 2026. A second approved disposable Ubuntu 24.04.5 amd64 host used 2 CPU, 4GB RAM and 40GB disk.

- The bootstrap downloaded the published v0.3.0 Linux archive over HTTPS and verified its pinned SHA-256 before execution. A successful run started with no Incus binary, no gateway configuration and no Incus state; dependency packages installed during an earlier failed attempt remained after the disposable-host reset.
- The staged installer was piped from a local `file://` URL because its public GitHub raw URL is not published yet. That transport difference is not a public-URL end-to-end check. The actual release binary download used GitHub HTTPS.
- Native setup completed storage, bridge, cached Ubuntu image, restricted project/profile, service account, config, host key and service start. Poisoned `INCUS_SOCKET`, `INCUS_DIR` and `INCUS_PROJECT` environment values did not redirect operations.
- The presented SSH host key matched the fingerprint returned by the pinned Go key generator. An initial check using OpenSSH against the Go PKCS#8 private-key encoding failed; the final implementation no longer passes the private key to OpenSSH.
- Authenticated stock OpenSSH login returned the configured `dev` identity and empty owned inventory. A second installer run preserved the same service PID and configuration checksum.
- The terminal GIF records actual native container creation, entry into its root shell, Linux commands and file creation. A separate stop/start check verified the recorded file persisted. No terminal output was fabricated. The GIF is 40,926 bytes at 842x510, with a static reduced-motion poster and text transcript.
- All six Node site tests passed, covering links/assets, feature anchors, local fonts, the GIF/poster, exact copy behavior and responsive guide navigation. Twelve dedicated-CDP browser checks passed for the image-enabled landing page and feature guide at 1440, 390 and 320 pixels in system light/dark modes, without whole-page horizontal overflow. Feature anchors scrolled into view, mobile closing-section gutters remained intact, copy returned the exact command, and reduced motion disabled animation and selected the static PNG. No app-origin browser exceptions were recorded.
- Installer code reviews and native verification passed. Website review fixes corrected an incomplete automation example and mobile footer gutters.
- Demo assets and logs were retained locally, no private test key was retrieved, and the disposable VM was deleted. Its absence from provider inventory was verified. No production gateway or public hosted tunnel changed.

Public publication/deployment and the public installer URL remain separate approval gates. The local preview is not a production activation.

## Phase 3 local pre-release checkpoint

October 29, 2026, macOS arm64, Go 1.27.3. These results are local fixtures, not live Incus or hosted-OpenTunnel verification.

- `go test -race ./integration ./internal/filetransfer ./internal/command ./internal/sharing ./internal/opentunnel` passed. The SSH transport is real; guest filesystems are in-memory fixtures and the relay is a loopback HTTP/WebSocket server.
- Stock OpenSSH `scp`, with pinned generated host/user keys, passed upload, download and recursive copies through the local gateway. Binary bytes and filenames with spaces and shell metacharacters survived. Host-path reads, foreign-container access and cross-container rename were denied.
- Native Incus argument fixtures for service identity, lease validation, recreation and container-only SFTP process startup passed under the race detector. These do not substitute for running against the Linux daemon.
- Local TLS visitor handshakes and binary round trips through the Go bridge passed. Unenabled routes, deeper names and mismatched inner TLS SNI were refused before target dialing. Reconnect, heartbeat, private/resumable identity storage, API creation retry safety, expired-identity attach recovery and cancellation tests passed.
- Manager fixtures passed private-by-default behavior, separate consent/URLs for two ports on one machine, independent disable, foreign-user isolation and shutdown/recreation behavior.
- `go vet ./...` and `go mod verify` passed. `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...` found zero reachable vulnerabilities and zero affected imported packages, with one advisory in an unused required module. The older installed scanner could not parse the current Go version and was not used for this result.
- The full local race suite did **not** pass: `TestPTYStreamsOutputAndPreservesExitCode` hangs on this Mac. The same targeted test hung in a separate clean export of untouched `HEAD`, confirming that it predates Phase 3. Linux root/non-root regression checks remain required.

Runtime review passed after fixes for consent/lifecycle races, post-dial boot verification, API retry/cancellation behavior and SFTP protocol/metadata handling. Repeated scoped race runs and the `NO_COLOR=1` transport suite passed. The broad suite passed only with the documented existing PTY/process tests excluded; this is not a full-suite pass. SFTP wire tests cover malformed attributes, exact OPEN permissions, native handle metadata, inner-path preservation and a shared file/directory handle budget.

The next checkpoint uses a separately approved disposable Linux VM for real Incus and guest-only package tests. No hosted tunnel was created, no production binary/configuration was changed and no production gateway service was restarted for the local checkpoint. See [ROADMAP.md](ROADMAP.md) and [docs/phase3.md](docs/phase3.md).

## Phase 3 native Linux pre-release checkpoint

October 29, 2026. A separately approved disposable Ubuntu 24.04.5 amd64 host used 2 CPU, 4GB RAM and 40GB disk, with Go 1.27.3 and Incus 6.0.0. No production server changes or hosted tunnel were authorized.

- Full `go test -race ./...` passed as root without exclusions, then as an unprivileged user with `NO_COLOR=1`. The Mac PTY baseline hang did not reproduce on Linux.
- `go vet ./...` and `go mod verify` passed.
- An initial Linux run found valid TLS bursts exhausting the old eight-frame receive queue. A 256KiB byte-bounded buffer replaced it, with fragmented-frame and EOF regressions. OpenTunnel race tests then passed 30 consecutive runs on both macOS and Linux.
- Opt-in `TestNativeIncusSCPAndPrivateRelay` passed against a real native Ubuntu 24.04 container in a disposable restricted project. The guest used 1 CPU, 512MiB RAM and a 256-process limit. Only the disposable guest received `openssh-sftp-server` and `busybox-static`.
- Stock SCP uploaded and downloaded binary files with spaces/quotes in their names, preserved `0600` and `0700` permissions with `-p`, and copied directories recursively. Native SFTP kept symlink-plus-`..` resolution inside the selected guest and denied host-path and foreign-owner access.
- Real TLS visitor traffic crossed a loopback-only synthetic OpenTunnel relay and reached the native guest's HTTP service. Repeated visitors preserved the same bridge. Explicit disable stopped access. An out-of-band native guest restart changed its trusted boot identity, blocked the old approval and revoked the stale route. Copied data survived restart.
- The final QA project inventory was empty after owned guest cleanup.
- Tested Linux binary SHA-256: `e348f6bd43c2a04b087c81c9e586cf9e0f4ecb6e54797184b6fc5b61d783e47e`. This is an unreleased candidate, not an activated production binary.

Not verified: the public hosted OpenTunnel API/ACME service, long-lived real certificate renewal, an actual production gateway restart, or production file transfers. These remain separate approval gates. QA results and the checksum-verified candidate binary are retained privately. The disposable VM was deleted after retrieval, and its absence from the provider inventory was verified.

## v0.3.0 verification

Recorded on October 29, 2026. Results distinguish real Incus/VM checks from unit and fake-backend fixtures.

### Environment

- Clean Ubuntu 24.04.5 VM: 2 CPU, 4GB RAM, 15GB disk; initially no Incus, daemon, CA trust store or dnsmasq.
- Go 1.27.3; Incus 6.0.0.
- The minimal test VM lacked `/dev/stdin`, `/dev/stdout` and `/dev/stderr` symlinks. They were restored as a test fixture for nft behavior; this is not installer behavior or a product requirement.
- The disposable VM was destroyed after the checks, and its absence was verified.

### Installer (REAL)

- Fresh `setup --install-incus --apply` performed apt update, a bounded simulation with `--no-remove`, then installed the requested set `incus`, `incus-client`, `ca-certificates` and `dnsmasq-base` plus distribution dependencies. No removals or upgrades were observed on the clean host.
- `policy-rc.d` 101 left the daemon not started, and the installer reported not verified rather than ready.
- Re-running with a stopped daemon failed without APT. After the operator started the daemon separately, the no-op path detected trusted binaries and ready `/1.0` metadata and skipped APT.
- Separate `setup` created the restricted project and profile; a repeat reported both already matching.

### Runtime images (REAL)

- The operator created a directory pool and managed bridge with no added packages, then copied Ubuntu 24.04 and Debian 12 over HTTPS using the installed CA trust.
- Real SSH probes on both images passed alias, `local:ALIAS` and fingerprint selection. Omitted-default creation was checked on Ubuntu only. Each passed new creation, `ls --json` fingerprint, six-column `ls -l`, guest OS identity, 512MiB and 128-process cgroup limits, file persistence across stop/start/restart, owned-only cleanup and empty final inventory.
- A 1-CPU request was not separately verified against guest CPU visibility, so it is not claimed.

### Security and API (REAL + UNIT)

- Real SSH with a fake backend covered authentication, ownership, cache-mutation refusal and invalid image references; unit tests assert strict CLI argument vectors. The real QA listener rejected raw `incus`, `image pull` and remote image references.
- Ambiguous native images, VM filtering, malicious metadata and alias-reassignment races were unit fixtures only, not real cache-mutation E2E.

### Automated checks

- `go test -race` passed for the full suite as root and non-root with `NO_COLOR`.
- `go vet` and `go mod verify` passed.
- `govulncheck` 1.9.0 found zero reachable vulnerabilities and zero affected imported packages; one advisory was in an unused required module.
- Independent reviews after fixes found no blocker.

### Builds and website

- Linux amd64 and macOS arm64 archives passed SHA-256 and explicit content-allowlist checks. Extracted binaries ran `version` and operator help on their native platforms.
- Helium at 1440, 390 and 320 pixels on both pages passed anchors and focusable-table checks, with no overflow, zero external assets and zero runtime exceptions. Screenshots were manually reviewed.

### Not claimed

- Fresh installer run on Debian, APT proxy deployment, host reboot recovery and hostile-tenant isolation.
- Real-cache E2E for image ambiguity, VM filtering, malicious metadata or alias-reassignment races; those remain unit fixtures.
- Docker or OCI daemons, nesting, real virtual machines, privileged fallback or KVM-less VM support.

## v0.2.0 verification

Recorded on October 28, 2026. These results are a release check, not continuous health monitoring or a security guarantee.

### Environment

- Linux amd64, Ubuntu 24.04, Incus 6.0.
- Go 1.27.3. The module requires Go 1.26 or newer; this release was not separately tested with every supported compiler version.
- A dedicated restricted Incus test project, fixed Ubuntu image and managed bridge. Existing user containers were excluded from lifecycle tests.
- The test project used maxima of 2 CPUs, 4 GiB RAM and 512 processes, with one container at a time.

### Automated checks

```sh
go mod verify
go test -race -count=1 -timeout 180s ./...
go vet ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
```

The complete test suite, race detector, module checks and vet passed. The vulnerability scan found zero reachable vulnerabilities and zero affected imported packages; it identified one advisory in an unused OpenPGP package from a required module.

Unit tests use a fake Incus CLI. SSH integration tests use real loopback SSH connections with temporary keys and a fake backend. Neither is a substitute for running against Incus.

### Real Incus checks

- First `setup --apply` created and verified a restricted project and profile using separate atomic create operations. The pair is not transactional; partial failures are reported and can be retried. A repeat run reported both already matching without changing them.
- Generated fruit name and explicit-name creation, listing and cleanup.
- Defaults of 1 CPU, 2 GiB and 256 processes.
- Explicit 2 CPU, 4 GiB and 512-process requests, verified against guest cgroup limits and CPU visibility.
- Requests above configured CPU/process maxima and the instance cap were rejected.
- Binary stdin/stdout round-trip, including NUL and non-UTF-8 bytes, with guest exit status 37.
- Stop/start, stop/resume and restart, with filesystem markers retained.
- Unsupported `pause` rejected. Test cleanup removed only the disposable containers and checked the final inventory.

### Terminal controls

Real SSH checks covered colored prompts/help, Up/Down command history, restoring an in-progress draft, `clear` and Ctrl-L. Separate regression tests verify that JSON, non-PTY output and guest byte streams are not decorated; command history is bounded and session-local. Server-side `NO_COLOR` disables colors without disabling Ctrl-L.

Independent reviews covered setup validation and partial failure, SSH transport, ownership, capacity admission, lifecycle semantics and release archive contents. Review findings were fixed and regression-tested before the release.

### Website

The landing page and documentation were rendered in Helium at 1440, 390 and 320-pixel widths. Checks covered local navigation, documentation deep-link selection, keyboard-focusable table regions, page overflow and runtime exceptions. No external assets were loaded. This is not a complete accessibility audit.

### Remaining limits

- Containers share the host kernel; this is not VM isolation or hostile-tenant containment.
- RAM admission is conservative and project-scoped. It is not a global resource scheduler or a swap policy.
- Disk quotas depend on the actual storage backend and require separate operator verification.
- A cancelled lifecycle request can leave the Incus operation running until its own graceful deadline; cancellation is not reported as confirmed completion.
- Host reboot recovery and crash/backup restoration were not tested.
- Docker nesting, OpenTunnel, SFTP/SCP, direct guest hostnames and public previews are not included in this release.
