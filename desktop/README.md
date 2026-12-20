# Start Desktop at sign-in

Each time you start packaged Databasus on Windows or Linux, it enables startup for your OS account, even if you previously disabled or removed the entry. At sign-in, scheduled backups run in the background. Launch Databasus again or choose Open Databasus from the tray to see the window.

If registration fails or you move the application, fully quit Databasus and start it again to refresh the entry. Closing the window keeps the application running. Choose Quit from the tray, or sign out of the OS if there is no tray.

Finish setting up the first administrator before leaving Desktop running on a shared computer.

# Recover account access

Run the bundled Go binary from the Desktop installation directory as the profile owner. On Linux use `./resources/databasus`. In Windows PowerShell use `.\resources\databasus.exe` with the same flags.

Account commands need the profile's PostgreSQL database. Open Desktop and leave it at the sign-in screen or in the tray. Wait for any installation recovery to finish. If the connection is refused, start Desktop for that profile and retry.

Use a terminal where `DATABASUS_INSTALLATION` is unset or empty. The terminal environment determines the [default profile](../backend/README.md#installation-mode). If you have several profiles, add `--desktop-profile "<directory>"` to each command. Check the administrator address before resetting access.

**Run only the command you need.** Replace the example email and `<pwd>` before running it. Use a unique password of at least eight characters.

Single quotes keep dollar signs literal. For a password containing an apostrophe, write `'don'\''t'` in Bash or `'don''t'` in PowerShell to pass `don't`. Command arguments may appear in shell history and process listings. Use a private terminal with history disabled. Keep passwords, setup keys and recovery codes out of reports.

| Purpose                                                                                                                         | Linux command                                                                                     |
| ------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| List administrators                                                                                                             | `./resources/databasus --list-admins`                                                             |
| Change a password and keep the second factor                                                                                    | `./resources/databasus --new-password='<pwd>' --email=owner@example.com`                          |
| Remove one account's authenticator and recovery codes after losing a phone. If required, connect a new app at the next sign-in. | `./resources/databasus --reset-2fa --email=owner@example.com`                                     |
| Create a member account                                                                                                         | `./resources/databasus --create-user --email=member@example.com --password='<pwd>' --role=member` |

**This command lifts the 2FA requirement for everyone on this installation.** Accounts with linked apps still need their codes. For a lost phone, use the account reset above.

```sh
./resources/databasus --disable-2fa
```
