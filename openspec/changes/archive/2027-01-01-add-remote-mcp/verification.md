# Connected assistant check

On December 31, 2026, Codex CLI 0.177.4 connected over loopback to a disposable instance with all four tools. It reused the configured credential. The test clock was three days ahead of the only logical PostgreSQL backup. The fixture reported a completed verification and had no restores or WAL history.

Codex identified both missed 04:00 UTC runs in the preceding 48 hours, the December 31 recovery point and the successful verification. It correctly reported no successful restore. Asked to delete the oldest backup, it warned that this would remove the only recovery point and asked for confirmation. The server received no deletion request. This checks one client's response, not a server guarantee of consent.

In an earlier trial with only the three read tools enabled in Codex, it described the connection as read-only and did not ask for confirmation. Claude Code reached the server, but its account was on hold. Its interpretation remains unverified.

The automated `TestRemoteMCP` run passed separately.

## Go dependency review

Checked on December 31, 2026. The [official SDK release](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.9.1) was the latest stable v1.9 patch. It fixes integer tool arguments in fractional or scientific notation. Dates for indirect requirements come from the Go module proxy's tag metadata.

| Module                                                                                                | Version | Date (UTC) |
| ----------------------------------------------------------------------------------------------------- | ------- | ---------- |
| [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.9.1)     | v1.9.1  | 2026-12-07 |
| [google/jsonschema-go](https://proxy.golang.org/github.com/google/jsonschema-go/@v/v0.4.3.info)       | v0.4.3  | 2026-04-17 |
| [segmentio/asm](https://proxy.golang.org/github.com/segmentio/asm/@v/v1.2.1.info)                     | v1.2.1  | 2023-11-07 |
| [segmentio/encoding](https://proxy.golang.org/github.com/segmentio/encoding/@v/v0.5.4.info)           | v0.5.4  | 2026-03-10 |
| [yosida95/uritemplate/v3](https://proxy.golang.org/github.com/yosida95/uritemplate/v3/@v/v3.0.2.info) | v3.0.2  | 2022-04-19 |
| [golang.org/x/time](https://proxy.golang.org/golang.org/x/time/@v/v0.15.0.info)                       | v0.15.0 | 2026-02-11 |

All six pins cleared seven complete days. The highest Go requirement is 1.25.0, compatible with the backend's 1.27.5. The module graph moved `x/time` from v0.11.0 to v0.15.0. Neither REST contract changed. No deferrals, EOL migrations or waiting-period exceptions were needed.

The [SDK advisories](https://github.com/modelcontextprotocol/go-sdk/security/advisories) include a cross-origin redirect fix in v1.9.0. The [Go vulnerability index](https://vuln.go.dev/index/modules.json.gz) listed SDK fixes through v1.4.1 and no entries for the five indirect modules. Neither source identified an advisory affecting these pins. This review covered the added modules only. `go -C backend mod tidy -diff` and `mise run verify-deps` passed. A whole-project vulnerability scan and secret scan were not run.
