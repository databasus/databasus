# Design

## Context

See [proposal.md](proposal.md) for the operator journey. `backend/cmd/databasus/options.go:39-136` parses flags and picks one command. `backend/cmd/databasus/main.go:36-55,90-105,200-225` handles help before configuration and prints the result after the application returns. `backend/internal/app/console.go:31-77,129-146` dispatches commands and renders account results. Follow `backend/AGENTS.md`: keep this wiring in the application, account decisions and transactions in `users`, and printing in the binary. Follow `website/AGENTS.md` for the seven copies of the password guide.

## Goals / Non-Goals

**Goals:** Use the existing account and token records, validation, audit and installation selection. Make stdout usable directly by scripts.

**Non-goals:** No second CLI framework, synthetic browser login, new credential type or additional service. The commands remain independent: an issuance failure leaves the created account available for another attempt.

## Decisions

### Extend the existing account path

Keep the existing required role, first-account and repeat checks (`backend/internal/modules/users/internal/accounts/console_service.go:40-112,162-178`). The first account requires `--role=admin`. Later accounts can use `admin` or `member`.

Use the existing flag parser to check the presence of `--password` and `--new-password` for account creation. An omitted `--password` permits generation; `--password=` fails validation. Reject any `--new-password` with `--create-user` before loading configuration. The current value check (`backend/cmd/databasus/options.go:93`) misses `--new-password=` when a shell variable expands to an empty string, which could trigger unintended account creation.

Generate a missing password only on the new-account path with `backend/internal/lib/crypto/password_generator.go:11-38`. Hash it as usual. Carry the generated value only in the successful console result, never in the user record, audit payload or a returned error. Keep the existing audit writes in the account transaction.

Keep the existing confirmation with its email, role and first-owner sentence (`backend/internal/app/console.go:129-146`). Append the saved name, including the default when `--name` is omitted. Append a password line only for a generated password. Keep the existing repeat message unchanged.

### Issue the usual token for a locally selected owner

Share secret generation and digest storage by owner ID (`backend/internal/modules/users/internal/accounts/api_token_service.go:19-58`). HTTP retains its authenticated actor, name validation and existing audit attribution. Only the console selects an account by email. It rejects unknown or inactive accounts and supplies the owner's ID and the fixed name `CLI`.

The operator has no authenticated user identity. Follow the console reset precedent (`backend/internal/modules/users/internal/authenticator/reset_service.go:56-61`): record “API token created from the host console: <email>” with the target account's stored email and no author. Commit the token and its event together before returning the secret. Requests using the token retain the owner's normal audit attribution (`docs/architecture.md:89-93,144`). Keep ordinary Desktop profile selection and run database commands outside recovery (`docs/architecture.md:309,334`).

### Separate the token from console logs

Startup writes records before dispatch, including on configuration failure (`backend/internal/app/environment.go:121-157`). Console logs currently use stdout (`backend/internal/lib/logging/stdout_sink.go:13-17`), and audit ignores log level (`logging.go:66-69,86-96`). Raising the threshold would still mix records into the token.

For `--create-api-token` alone, select stderr before environment loading and use it in the existing console handler for startup, fallback and configured logs. Leave other commands, process streams, masking, file and collector sinks unchanged. Print only the token and a newline to stdout. Document the exception in `docs/architecture.md:354`.

### Use the existing help and package checks

Set the existing Go `flag.FlagSet`'s `Usage` function to print one static help string to the parser's output. No command registry or help generator is needed. Keep the existing flag precedence, append the new command last, and validate its email presence before configuration. Preserve unknown-flag behavior (`backend/cmd/databasus/options_test.go:178-201`). Keep `healthcheck` as a subcommand.

Add one invocation beside `--list-admins` in `scripts/check_image.sh:89-122` and in `desktop/tests/installed.mjs:149-165,222-224`. Both already have an administrator. The shared recovery step runs on Linux and Windows (`scripts/desktop/installation.py:203`, `scripts/desktop_e2e_windows.ps1:30`). Capture stdout separately without a TTY, check success and one `dbs_` value with a nonempty suffix, then discard it. Test only a boolean with a fixed failure message. Avoid dumping token output through a failed assertion, subprocess error or the script's existing file diagnostics. Update the Docker stub in `scripts/release/tests/check_image_test.py:15-38`. Leave registration, password rotation and browser checks intact.

## Screens

The confirmation identifies the new account and marks only the first owner as root. Token output consists solely of the credential. Placeholders below stand for private values.

```text
$ databasus --create-user --email=alex@example.com --role=admin
Created account alex@example.com with the ADMIN role. It is the administrator of this instance.
Name: alex
Password: <generated password>

$ databasus --create-api-token --email=alex@example.com
dbs_<secret>
```

For an unknown or inactive token owner, identify the cause without repeating the address or printing credentials.

```text
Usage of databasus:
  databasus [command] [options]

User management:
  --create-user       Create a user or the first administrator
  --create-api-token  Issue a personal token for an active account
  --list-admins       List administrators
  --new-password      Change a user's password
Security:
  --disable-2fa       Disable the instance-wide requirement for email or authenticator codes.
                      Connected apps still require codes. Lost the app? Use --reset-2fa --email.
  --reset-2fa         Remove one user's authenticator app and recovery codes
Diagnostics:
  healthcheck         Check whether the server responds
  --test-storage      Test local storage
Options:
  --email             Required for --create-user, --create-api-token, --new-password and --reset-2fa
  --name              Defaults to the part of the email before @
  --password          Generated if omitted when creating a user
  --role              Required for --create-user: admin or member. The first user must be admin.
  --desktop-profile   Select a Desktop profile directory
  -h, -help, --help   Show help
Examples:
  databasus --create-user --email=alex@example.com --role=admin --name=Alex
  databasus --create-user --email=user@example.com --role=member --password="$PASSWORD"
  databasus --create-api-token --email=alex@example.com
  databasus --list-admins
  databasus --new-password="$PASSWORD" --email=alex@example.com
  databasus --disable-2fa
  databasus --reset-2fa --email=alex@example.com
  databasus healthcheck
  databasus --test-storage
Docker:
  docker exec databasus databasus --help
  docker exec databasus databasus --list-admins
```

Add both examples together under the existing account creation heading (`website/app/(en)/password/page.tsx:180-230`) in all seven languages. Keep the anchor and reuse the copy controls:

```text
Create an account from the console
  docker exec databasus databasus --create-user --email=alex@example.com --role=admin  [Copy]
  Save the generated password now. The command shows it once.
  The first admin owns the instance. Later admins have the ordinary administrator role.
  [Email, optional name and password; password reset guidance]
  To create a personal API token, enter the email address of an active user. Each run creates a new token.
  docker exec databasus databasus --create-api-token --email=alex@example.com  [Copy]
  Without -t, stdout contains just the token. The command shows it once. You can delete it in the user’s profile.
```

## Risks / Trade-offs

- **Lost terminal output** → A committed credential cannot be displayed again. Document the existing password reset and token deletion paths. A repeat token request issues another credential.
- **Secret capture** → Prefer generated passwords to passing secrets through chat or command arguments. Use `docker exec` without `-t` for token capture because a pseudo-terminal merges output streams.
- **Privilege delegation** → Console issuance requires host access. Ordinary token use retains all required confirmations and current permissions.

## Migration Plan

Ship with the normal binary and documentation update. Existing valid invocations continue to work. Scripts that omit `--password` can now create an account and must protect the output. No database conversion or rollback of stored credentials is required.
