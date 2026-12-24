# Test plan

## Impact

| Changed                                         | Tests it can break                  | Why                                                                                                                                                                                                            |
| ----------------------------------------------- | ----------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Installed Linux launcher and window association | `desktop-session-gnome`             | Launch from the installed menu and reopen from the tray after hidden login. Compare the live X11 class with the installed declaration in both cases. Keep the existing sandbox, hide, quit and backend checks. |
| Fedora RPM launcher                             | One-time Fedora GNOME upgrade check | The launcher must keep its paths, existing pin and window association across upgrade and login.                                                                                                                |
| Electron startup                                | `desktop`                           | Early application settings can affect window creation, hidden startup and focus on a second launch.                                                                                                            |
| GNOME session check in `scripts/desktop/`       | `scripts`, `desktop-session-gnome`  | Check the Python tooling and run the changed assertion against a real installed window.                                                                                                                        |

**Fedora RPM upgrade (tasks 1.2 and 2.2).** In one disposable Fedora GNOME VM, install the released RPM, pin Databasus from the grid and upgrade in place to the higher-versioned candidate. Run the assertions from `scripts/desktop/installation.py:177–181` before and after the upgrade: `/usr/share/applications/databasus.desktop` must contain the exact lines `Exec=/opt/databasus/databasus-desktop` and `Icon=/opt/databasus/resources/icon.png`, and that image must be nonempty.

**Live window checks (tasks 1.2, 2.2 and 2.3).** Launch the sandboxed app as the same ordinary user on native Wayland and XWayland separately, quitting between runs. Record the baseline and fail the candidate on an absent or mismatched `app_id` or `WM_CLASS` respectively. After switching focus away, observe a background status refresh for identity changes, unmap/remap events and unsolicited activation or urgency requests. Record any flashing, the display backend and any dock extension. Compare against stock GNOME if needed.

**Required visual check (task 2.4).** With Desktop fully quit after upgrade, activate the original pin without repinning. Close the workspace and reopen from the grid. Sign out and back in, confirm hidden startup, then reopen from the pin. Use automated guest input to capture the GNOME dash and hovered label at each open. Compare with the pre-upgrade pin and grid: the same pin must show the running indicator, Databasus name and logo, with no second or generic entry. Record each result with the change. Missing evidence leaves task 2.4 open even if the protocol checks pass. Shut down the disposable VM after verification.

## Not selected

- The full Fedora package suite remains in CI. The one-time upgrade checks the affected launcher directly. Backup, recovery and uninstall paths are unchanged.

- Other distribution and architecture runs use the same launcher and Linux startup logic. Fedora covers RPM installation and the GNOME VM covers DEB. Package manager scripts and architecture-specific binaries stay unchanged.
- Windows skips the Linux identity settings. No web, backend, database engine or profile changes are planned.
- No extra unit tests or permanent compositor fixture. The installed GNOME check covers X11 matching. The one-off Fedora experiment covers the display protocols unavailable in the X11 VM.

## Selection

```tests
suite desktop
suite desktop-session-gnome
suite scripts
```
