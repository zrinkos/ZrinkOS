<p align="center">
  <img src="https://raw.githubusercontent.com/FRANORDE/ZrinkOS/main/pjassets/zrinkos-banner.svg" alt="ZrinkOS" width="640">
</p>
<p align="center"><sub>(ZirinkOS is the pronounce)</sub></p>

# ZrinkOS

**A self-hosted home server for your NAS.**

> **Status: pre-alpha (0.1).** There is no installable ZrinkOS release yet.
> This repository currently tracks its upstream and does not ship an installer.

This repository is **ZrinkOS**, the core fork of
[ReCasaOS/CasaOS](https://github.com/ReCasaOS/CasaOS), itself a maintained
distribution of [CasaOS](https://github.com/IceWhaleTech/CasaOS). The main
project repository is [FRANORDE/ZrinkOS](https://github.com/FRANORDE/ZrinkOS):
it holds the starter app store, brand assets, roadmap and status notes.

- [ZrinkOS](https://github.com/zrinkos/ZrinkOS) — this repository: core service
- [ZrinkOS-UI](https://github.com/zrinkos/ZrinkOS-UI) — the dashboard (the `UI` submodule)
- [ZrinkOS-Install](https://github.com/zrinkos/ZrinkOS-Install) — installer and release pipeline

Other components (Gateway, MessageBus, UserService, LocalStorage, AppManagement)
currently stay upstream ReCasaOS checkouts as siblings of this repository for
the local development stack, and are forked only when ZrinkOS needs changes in
them.

> **ZrinkOS fork.** ZrinkOS is an independent project, not affiliated with,
> endorsed by, or sponsored by Shanghai IceWhale Technology Limited or the
> ReCasaOS project. Report problems with this fork at
> [zrinkos/ZrinkOS/issues](https://github.com/zrinkos/ZrinkOS/issues). CasaOS and
> the CasaOS logo are marks of Shanghai IceWhale Technology Limited; the name is
> used only to say what this software is a fork of.

## Development

This repository builds `casaos`, the core service. The Go module path remains
`github.com/ReCasaOS/CasaOS` for compatibility with the upstream sibling
components. The only build requirement is the Go version in
[`go.mod`](go.mod); see [DEVELOPING.md](DEVELOPING.md) for a development
environment.

```sh
CGO_ENABLED=0 GOOS=linux go build .
go test ./...
```

`TestPorts` reads the host's own listening sockets, so it fails in a container
that has none.

On Linux, with the other component repositories cloned as siblings of this one
(`../CasaOS-Gateway`, `../CasaOS-MessageBus`, `../CasaOS-UserService`, and
optionally LocalStorage, AppManagement and UI), a user-writable process stack
binds the Gateway at `127.0.0.1:8081` without root and without writing
`/etc/casaos`. Compose talks to a record-keeping Engine under `.dev-runtime/`,
not to `/var/run/docker.sock`. Storage lists fixture disks. The file API is
confined to `.dev-runtime/data`. This is not `install.sh`. Commands, layout,
environment variables and limits are in [dev/README.md](dev/README.md).

```sh
./dev/stack.sh
curl -sS http://127.0.0.1:8081/ping
```

Before the first run, if a sibling repo has no `codegen/` directory, run
`go generate ./...` once in CasaOS, CasaOS-UserService, CasaOS-LocalStorage and
CasaOS-AppManagement (that output is gitignored; `stack.sh` does not generate
it).

From [ZrinkOS-UI](https://github.com/zrinkos/ZrinkOS-UI) beside this repo,
`pnpm dev:stack` starts that script and the Vue dev server. rclone is optional;
without it, Locations has no cloud drives.

Release packages for amd64, arm64 and armv7 are built on a tag by
[`.github/workflows/release.yml`](.github/workflows/release.yml), not on a
workstation.

## Upstream history

CasaOS was created by IceWhale as the pre-installed system of the ZimaBoard.
Upstream development moved to their proprietary ZimaOS and the open-source
project stopped receiving releases in 2025. ReCasaOS has continued it since
September 2026. ZrinkOS builds on that work; the features and code inherited
from CasaOS and ReCasaOS remain the work of their authors.

## Upstream credits

CasaOS is the work of IceWhale and its contributors, and ReCasaOS is the work
of the ReCasaOS contributors. Their copyright notices are kept throughout the
source, as the licence requires. See [NOTICE](NOTICE) for the full attribution
and modification notice.

## Licence

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).

*Modified by ZrinkOS on 2026-12-21: replaced the upstream ReCasaOS README with
this fork README. See [NOTICE](NOTICE).*
