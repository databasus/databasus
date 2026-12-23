# Test plan

## Impact

| Changed | Tests it can break | Why |
|---|---|---|
| `scripts/desktop_session_gnome.py`, `scripts/desktop/gnome_session_check.py` | `suite desktop-session-gnome`, `suite scripts` | KVM VM boot, base image caching, AppArmor verification, `.desktop` launch, real `gdm3` session restart, GNOME tray `Open Databasus` / `Quit`, and Python dependency/lint checks are exercised directly by these suites. |

## Not selected

- Backend Go packages: no Go code changes.
- `suite frontend`, `suite browser-ui`, `suite e2e-browser`, `suite e2e-unit`, `suite lifecycle`, `suite upgrade`, `suite desktop`, `suite desktop-e2e-*`: no frontend, server, Electron app, or container e2e harness changes.

## Selection

```tests
suite scripts
suite desktop-session-gnome
```
