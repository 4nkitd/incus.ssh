# Changelog

Notable changes to incus.ssh.

## v0.6.1 - 2026-12-21

- OpenTunnel certificate renewal now joins leaf and chain PEM blocks with newlines, validates chain PEM blocks and issuer order, and normalises saved PEM files. Relay responses with trimmed certificates no longer fail parsing.
- Certificate checks require a real wildcard SAN, not a literal probe hostname. Renewals dated in the future are not activated early, and certificates outside their validity window (with a small clock-skew allowance) are not served.
- Certificate issuance polling reuses the existing bounded backoff instead of a fixed two-second pause.

## v0.6.0 - 2026-11-18

- Stock SSH clients can target a running container with `ssh -p 2222 USER+NAME@GATEWAY [COMMAND]`. Shell and exec requests go straight to that guest. The gateway still checks the user's registered key, project and container ownership. No guest SSH daemon is required.

## v0.5.1 - 2026-11-14

- Interactive browser Terminal tab in `/ui`, backed by a real guest PTY over same-origin WebSockets (`/api/v1/vms/NAME/terminal`) with resize, Ctrl-C, Unicode and exit-status handling.
- First-frame WebSocket bearer authentication within a five-second window; tokens are never sent in URLs, cookies or WebSocket subprotocols. Token rotation, disable or client sign-out cancels active terminal sessions.
- Bounded input/output queues with explicit acknowledgement flow control, shared API concurrency enforcement and a one-hour session limit. Terminal keystrokes and output are never written to activity logs.
- Direct Start/Stop, Restart, Terminal and Delete action buttons in the `/ui` services table, with state-aware controls and typed deletion confirmation.
- Bundled local `@xterm/xterm` 5.5.0 and `@xterm/addon-fit` 0.10.0 assets with MIT license notices packaged in release archives. No external CDN requests, OSC 52 clipboard writes or terminal hyperlink navigation.
- Added `/ui` screenshots to the README.

## v0.5.0 - 2026-11-11

- Token-protected REST and Streamable HTTP MCP for owned container lifecycle and guest commands. Access is opt-in through authenticated SSH; enable/rotate generate a token once, store only its hash, and revoke old requests immediately.
- Embedded `/ui` hosting panel with compact service workspaces, light/dark themes, guided deployment, SVG action icons and success/error/warning toasts. Includes runtime counters, redacted environment management, bounded logs, noninteractive guest commands and private persisted API activity.
- Native OCI application deployment from Docker Hub and operator-configured public HTTPS registries. Free-form image references and HTTPS registry URLs are accepted; private registry credentials, arbitrary archive URLs and Docker Compose are not supported.
- Kali rolling, Alpine Linux, Go, PHP CLI and Python development-box presets. A fixed guest keepalive replaces the image startup command when requested. OCI shells preserve their image PATH; native system containers keep login-shell behavior.
- Explicit, separate-origin HTTP publishing behind an operator-managed application domain. Publishing checks ownership, boot identity and private bridge leases; a new boot requires fresh consent. No arbitrary host targets, host mounts, privileged fallback or Docker socket exposure.
- Opt-in dynamic running-only admission using `limits.running_memory` with `max_instances: 0`. Only active or uncertain states reserve memory; stopped containers retain storage without consuming running capacity. Starts and creates are serialized, restarts are not double-charged, and a 1-GiB host reserve remains. Tiny allocations reserve at least 256 MiB for admission safety. Legacy inventory limits remain supported.
- Integrated, plan-first Caddy setup for fresh standard installations. Existing Caddy installations are never overwritten automatically.
- Release builds require Go 1.27.4 or newer to avoid `GO-2026-6859`. Archives include API/UI guides and complete runtime dependency, Pico and font licenses.

OCI hosting needs an OCI-capable Incus release; development boxes additionally need `instance_oci_entrypoint`. Native tests used Incus 7.0.2 LTS. Existing hosts are not upgraded by publishing or installing this gateway release. See [the UI guide](docs/ui.md), [API guide](docs/api.md) and [verification record](TESTING.md).

## v0.4.0 - 2026-10-29

- A one-line fresh Ubuntu 24.04 amd64 bootstrap, checksum-pinned to the v0.4.0 archive. It prepares native Incus, namespaced storage/network/project resources, public-key configuration and a new private gateway service. Existing gateways are never upgraded or restarted by it.
- Short quick-start README with a real native Incus terminal GIF, a system-light/dark branding site, high-contrast dark colors, restrained reduced-motion-aware animation and a feature-oriented documentation guide.

- Experimental pure-Go OpenTunnel protocol client with local key/CSR generation, private resumable identity storage, certificate refresh, multiplexed TLS, byte-bounded queues and reconnects. Protocol reference pinned to upstream commit `20aacfabbf0049c6ba026109adcaae716d1b3a5d`. Native-guest traffic was tested through a loopback relay; public hosted API/ACME and long-lived renewal are not yet verified.
- Explicit `share enable NAME PORT`, `share disable NAME PORT` and `share list [NAME]`, including JSON. Each owned machine-port pair requires its own opt-in. New machines and unselected ports remain private. Approvals are runtime-only and are revoked by gateway lifecycle commands and gateway shutdown. New Incus UUIDs do not inherit consent.
- Optional operator `sharing` configuration allows the capability but does not publish any service. Direct host ports, SSH forwarding and Incus proxy devices remain closed.
- Modern stock SCP/SFTP via `NAME/path`, routed through an owned running container's SFTP server. Includes streaming file transfers and recursive copies without host staging. Guest `openssh-sftp-server` is required; no guest SSH listener is needed. Legacy `scp -O`, append and creating links remain unsupported.
- Local SSH/SCP, TLS/relay, ownership, per-port opt-in, recreation, cancellation and persistence regression tests. Full Linux root/non-root race suites and real native Incus file transfer, permissions and boot-bound relay checks passed. Production activation and hosted-relay verification remain separate gates.

See [docs/phase3.md](docs/phase3.md). Publishing a release does not deploy or restart an existing gateway. HTTPS sharing is opt-in and experimental; SCP requires a guest SFTP server.

## v0.3.0 - 2026-10-29

#### Added

- `image list [--json]`, a read-only catalog of predefined native Incus Linux container images cached by the operator. Text output shows the preferred alias or short fingerprint, fingerprint prefix and OS release; JSON includes full fingerprints, sorted aliases and optional metadata. VM images are excluded.
- `new --image=REF`, selecting one operator-cached image per container. `REF` is an alias from `image list` or a 64-character fingerprint, optionally prefixed with `local:`. Omitting it keeps the configured default image.
- Per-create image resolution that pins the immutable cached fingerprint before `incus launch`; a later alias change does not affect existing containers.
- A separate `setup --install-incus [--apply]` dependency-only mode for a fresh host. The plan reads OS release and file metadata without running commands or changing files. Package installation supports Ubuntu 24.04 and Debian 12/13 when configured repositories provide the packages; existing complete installations can use read-only verification on other distributions. Combining install mode with preparation flags is rejected; run default `setup` separately.
- Apply updates APT lists first, then runs a bounded simulation with `--no-remove` before installing packages. `--no-remove` is the primary removal guard and blocks package removals. It installs or upgrades the fixed set `incus`, `incus-client`, `ca-certificates` and `dnsmasq-base` plus required dependencies, without a full system upgrade. It does not run `incus admin init`, initialise storage or networking, prepare a project or profile, configure a public listener, pool or SSH, start the gateway, or add third-party repositories, snap or LXC packages.
- Apply skips APT when trusted client and daemon binaries exist and the daemon's `/1.0` metadata is reachable; package presence alone is not the test, and a missing helper such as `dnsmasq-base` is not detected or repaired on such a host. A stopped or unreachable daemon fails without APT. Maintainer scripts can start units, restart dnsmasq, and change subuid/subgid or sysctl files, so plan a maintenance window and do not treat install as daemon readiness. The package environment ignores `http_proxy`, `https_proxy` and `APT_CONFIG`; configure an APT proxy in `apt.conf.d`.
- Local operator mode `incus-for-devs incus`. `incus-for-devs incus --help` exits 0 without root, and `sudo incus-for-devs incus -- ARGS` forwards to native Incus with full local administrator authority. It is never exposed as an SSH management command.
- Documentation for the predefined-image workflow, the operator image approval boundary and the VM-like single-container example.

#### Changed

- `ls --json` container summaries include `image`, the immutable base-image fingerprint recorded by Incus, when available. `ls -l` text output keeps its six columns.
- `new --json` includes the pinned `image` fingerprint when `--image` was requested.
- Cached native images are documented as ordinary unprivileged Incus containers: the same project, profile, SSH path, ownership checks, namespace root mapping and CPU, memory, process and disk limits apply. The lifecycle is persistent in the container sense: the root filesystem survives stop and start, while processes do not. It is not a VM snapshot.

#### Security

- Clients cannot pull, copy, import, alias or delete images, and no registry credentials are used. The image cache remains an operator and root responsibility.
- The gateway never forwards a client-supplied image string to Incus. Only a fingerprint resolved from the cached catalog is passed to launch.
- Image selection does not add a privileged fallback, Docker or OCI daemon, nesting, KVM or a real-VM path. Containers still share the host kernel.
- The local `incus-for-devs incus` operator mode has full administrator authority. It is local-only and never exposed as an SSH management command.
- The v0.3.0 installer is host maintenance. It installs the fixed set `incus`, `incus-client`, `ca-certificates` and `dnsmasq-base`; `ca-certificates` supplies CA trust roots for HTTPS image copies, and `dnsmasq-base` supplies the DHCP/DNS helper needed by a managed bridge. APT is skipped only when trusted client and daemon binaries exist and the daemon's `/1.0` metadata is reachable; package presence alone is not enough, a missing helper is not repaired on a complete host, and a stopped or unreachable daemon fails before APT. Package maintainer scripts can start Incus units, restart dnsmasq, or change subuid/subgid or sysctl files, though a `policy-rc.d` of 101 can block service start. The package environment ignores `http_proxy`, `https_proxy` and `APT_CONFIG`; configure an APT proxy through `apt.conf.d`. Plan a maintenance window; a completed install is not daemon readiness.
- Images without `/bin/sh` can be launched but guest commands fail; recovery requires the operator to cache a suitable image, not to raise gateway privileges.

See [TESTING.md](TESTING.md) for the v0.3.0 verification record, including real Incus, installer, unit, website and remaining-limit notes.

## v0.2.0 - 2026-10-28

#### Added

- `start`, `stop` and `restart` management commands. `resume` becomes an alias of `start`.
- `--processes=` on `new`, with a default of 256 and an operator-configured maximum.
- Fruit-based container names: bare fruit names first, suffixed names such as `kiwi-2` only on collision. `--name=` still takes the name exactly as supplied.
- `setup` subcommand for local Incus preparation: plan only by default, explicit root `--apply`, cached local image alias or fingerprint only, strict typed YAML templates, and bridge-only networks. It creates missing project and profile resources, verifies the result and never downloads images.
- Host memory admission that keeps a 1GiB reserve, accounts for committed project memory and revalidates stored limits on start and restart.
- Interactive terminal color: cyan prompt and help, green running containers, amber stopped, and red plain-text diagnostics. JSON, piped and guest program output stay plain; `TERM=dumb` or empty and nonempty `NO_COLOR` in the server process disable color.
- Session-only prompt history (Up/Down, at most 100 entries, never persisted) and display clearing with `clear` or Ctrl-L; guest keystrokes pass through. `clear` requires a PTY with a known `TERM`, takes no `--json` (the usual JSON error convention remains), and is the eleventh management command.
- CHANGELOG.md.

#### Changed

- Container defaults are now 1 CPU, 2GiB memory and 256 processes. Configured CPU, memory and process values are per-container maxima rather than fixed ceilings applied to every container.
- The example configuration and project template use 2 CPU, 4GiB memory and 512 processes as maxima. The profile keeps 1 CPU, 2GiB and 256 processes as defaults.
- `setup` reuses matching existing project and profile resources, fails closed on a mismatch and never overwrites or deletes them.
- `setup` requires `features.storage.buckets=false` for container-only projects and rejects OVN networks, accepting only a managed bridge.
- `ls -l` now has six tab-separated columns: name, status, CPU, memory, processes and disk. The disk field moved from column 5 to column 6.
- JSON instance summaries include an optional `processes` string.
- An explicitly empty guest command, `ssh NAME ''`, is a no-op instead of opening an interactive shell. An absent command still opens a shell.
- Restarting an active guest validates operator ceilings without charging its resident memory a second time. Starting a stopped guest still requires capacity admission.
- Documentation covers resource admission at create, start and restart, naming and lifecycle commands.

#### Security

- Setup validates templates and flags as typed values with exact matching, and verifies that a cached local image exists before reporting success.
- Memory admission fails closed when host availability cannot be read.
