# yarilo-patches branch

This file lives **only on the `yarilo-patches` branch** of the
[0kaba0hub/go-smtp](https://github.com/0kaba0hub/go-smtp) fork. The `master`
branch mirrors [emersion/go-smtp](https://github.com/emersion/go-smtp)
verbatim and must never carry downstream changes.

## Why this fork exists

[yarilo](https://github.com/yarilomail/yarilo) needs SMTP/LMTP behaviour that
upstream does not carry: the XCLIENT extension on both sides of a proxy, and
the reply texts a mail server's operators and MTAs expect. These are
**permanent yarilo patches**, not cherry-picks of upstream PRs, so there is no
upstream PR to track. They are rebased onto `master` nightly.

## Branch layout

| Branch | Purpose | Contains |
|:---|:---|:---|
| `master` | Upstream mirror | Exactly `emersion/go-smtp` `master`. No downstream commits. |
| `yarilo-patches` | Library yarilo pins | `master` + the commits listed below. This file. |

`yarilo-patches` is the default branch on GitHub. The module path stays
`github.com/emersion/go-smtp`; yarilo imports that path and points it here with
a `replace` directive.

## Patch commits

Hashes are the branch's after the latest rebase; they change on every rebase,
the subjects do not.

| Commit | Subject | What it changes | Why yarilo needs it |
|:---|:---|:---|:---|
| `4ea639a` | feat(client): add XClient() method for XCLIENT relay support (Postfix) | `xclient.go`: `Client.XClient(XClientData)` sends `XCLIENT` with the attributes the caller sets and reads the 220 reply, after which the client must greet again. | `submission-login` relays an authenticated session to the backend and must hand over the real client address, or every message looks as if it came from the proxy. |
| `fbf49fc` | feat(server): standard LMTP/SMTP responses aligned with Dovecot | `conn.go`: the server's reply texts become the terse standard ones: MAIL `250 2.1.0 OK`, RCPT `250 2.1.5 OK`, DATA `250 2.0.0 <rcpt> Saved`, NOOP `250 2.0.0 OK`, instead of upstream's conversational texts and `2.0.0` codes. | An MTA logs these lines and operators grep them; the enhanced codes say which stage accepted the message (RFC 3463: X.1.0 sender, X.1.5 recipient). |
| `097197c` | feat(server): inbound XCLIENT command (Postfix extension) | `server.go`, `conn.go`, `parse.go`, `xclient.go`: `Server.EnableXCLIENT` advertises and accepts `XCLIENT` (off by default); NAME/ADDR/PORT/PROTO/HELO/LOGIN are parsed and passed to a `Session` implementing `XClientReceiver`, then the state is reset with 220. The server makes no trust decision; the receiver does. Tests in `xclient_server_test.go`. | `lmtp-login` sits behind an MTA and must see the original client's attributes for its own logs and checks; it decides whether the peer may send them. |
| `f5b6336` | ci: mirror upstream sync + test workflows (yarilo-patches automation) | `.github/workflows/sync-upstream.yml` (daily: fast-forward `master`, rebase this branch, open an `upstream-conflict` issue on a conflict) and `.github/workflows/go.yml` (build and test). | Keeps the branch on current upstream without manual work, and tests every push. |
| `b88fb02` | ci: pin stable Go toolchain (upstream go.mod declares go 1.13) | `go.yml` builds with `go-version: stable`. | Upstream's `go.mod` says 1.13 while the code uses newer standard library calls, so the declared version cannot build it. |
| `b4fe94b` | ci: keep the scheduled workflow enabled through quiet upstream periods | `sync-upstream.yml` re-enables itself through the API at the end of each run. | GitHub disables a schedule after 60 days without pushes; a quiet upstream would otherwise stop the sync silently. |
| `2c4003b` | docs: YARILO_PATCHES.md ledger of the yarilo-patches commits | `YARILO_PATCHES.md`: this file. | One place that says what each downstream commit is and why, so a rebase conflict or an upstream merge can be judged without reading yarilo. |
| `bee6895` | ci: sync pushes through the deploy key | `sync-upstream.yml` checks out with `SYNC_DEPLOY_KEY`, so its pushes to `master` and `yarilo-patches` use the deploy key. | The branch rulesets let only the deploy key past, and a personal repository cannot exempt GitHub Actions. |
| `1d6b703` | xclient: XCLIENTAdvertise decides per peer whether EHLO lists XCLIENT | `server.go`, `conn.go`: `Server.XCLIENTAdvertise func(net.Addr) bool`, when set, hides XCLIENT from EHLO for a peer it returns false for; the command still reaches the Session, which judges the peer. Test in `xclient_server_test.go`. | A peer that is not a trusted relay should not be offered XCLIENT at all. |
| `ea93948` | orcpt: AcceptORCPT and ForceORCPT carry ORCPT without DSN | `server.go`, `conn.go`: `Server.AcceptORCPT` takes the RCPT ORCPT parameter (RFC 3461) without DSN enabled; `client.go`: `Client.ForceORCPT` sends it even when the server did not announce DSN. Tests in `orcpt_test.go`, `server_test.go`. | `lmtp-login` passes the relay's ORCPT on to the backend LMTP, and neither announces DSN, since that would make yarilo responsible for delivery notifications it does not send (yarilomail/yarilo#2280). |
| `316e393` | lmtp: any recipient may omit the domain | `parse.go`, `conn.go`: with `Server.LMTP`, RCPT takes `<name>` without a domain and passes `name` on; SMTP keeps the upstream rule (only `<Postmaster>`). Tests in `parse_test.go` and `lmtp_server_test.go`. | An LMTP server delivers to local users, and an MTA may hand it a bare user name; `lmtp-login` and the backend look the name up in userdb as it is and answer 550 5.1.1 for an unknown one. |
| `cbd67e1` | server: a failed reply write ends the session | `conn.go`, `server.go`: the first reply that cannot be written is kept on the `Conn`, the connection is closed, and the read loop stops before the next command, buffered or not. Test in `lmtp_client_gone_test.go`. | A sender that left gets no reply, so every message delivered after that is a duplicate it sends again; upstream ran the buffered batch to the end (yarilo #2615). |
| (this branch HEAD) | private RCPT parameters | `server.go`, `conn.go`, `smtp.go`: `Server.PrivateRcptParams` lists `X`-named RCPT parameters the server advertises in EHLO/LHLO and takes into `RcptOptions.Private`; a server without the list refuses them as unknown. `client.go`: `RcptOptions.Private` is sent as `NAME=value` in name order, and a value with a space, `=` or a control byte is refused before anything is written. Tests in `private_rcpt_test.go`, `orcpt_test.go`. | The backend LMTP of yarilo takes each recipient's session token from lmtp-login on its RCPT, so one connection can carry recipients of different users (yarilomail/yarilo#2724). |

## Tracking upstream

Automated by [`.github/workflows/sync-upstream.yml`](.github/workflows/sync-upstream.yml),
daily and on `workflow_dispatch`. Manual fallback:

```sh
git fetch upstream
git checkout master && git merge --ff-only upstream/master && git push origin master
git checkout yarilo-patches && git rebase master
git push --force-with-lease origin yarilo-patches
```

## yarilo's go.mod replace

```
replace github.com/emersion/go-smtp => github.com/0kaba0hub/go-smtp <yarilo-patches-commit>
```

After this branch is re-pushed, repin in yarilo with
`go mod edit -replace github.com/emersion/go-smtp=github.com/0kaba0hub/go-smtp@<new-hash>`
and `go mod tidy`, then run the whole tree.
