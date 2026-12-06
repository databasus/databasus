# Spec Delta

## MODIFIED Requirements

### Requirement: Sign-in and workspace behavior stay covered

The suite SHALL verify through the real application that a user signs in, sees their own email in the profile and signs out, that the browser holds the session only in the `HttpOnly` cookie `databasus_session`, that signing out ends that session on the server and clears the account's stored selections while keeping the language, the theme and the version reload marker, that an instance without a mail server offers no password reset, and that saved storages persist across a reload and are isolated between workspaces.

#### Scenario: Signing in

- **WHEN** a user signs in on an instance without a mail server
- **THEN** the sign-in form has offered no password reset, and the profile shows the user's own email
- **AND** the browser holds `databasus_session` as an `HttpOnly` cookie, and neither `localStorage`, `sessionStorage` nor `document.cookie` exposes its value

#### Scenario: Signing out

- **WHEN** a signed-in user signs out
- **THEN** the sign-in form is shown, the selected workspace, stored selections of databases and backup filters are gone, and the language, the theme and the version reload marker remain
- **AND** the browser no longer holds the `databasus_session` cookie, `localStorage` no longer holds the user ID, and a request that sends the cookie from before the sign-out gets `401`

#### Scenario: Another workspace

- **WHEN** a user saves a storage, reloads the page and switches to a workspace without storages
- **THEN** the storage is still selected after the reload, neither the screen nor the API lists it in the other workspace, and returning shows it again

### Requirement: Secrets stay out of a run's output

Each run SHALL generate its own account and database passwords, and SHALL pass them to what it starts through the environment of those processes and not through a file in the repository. A run SHALL record no browser trace, video or screenshot and SHALL retain no file of its own after it ends other than the ignored dependency directory. Docker's layer cache, pulled images and the package manager's cache are shared caches and stay. Everything a run prints, including its test output, the application's and containers' logs, and recovery command diagnostics, SHALL have the run's generated passwords, any bearer token, any `databasus_session` cookie value and any physical restore token masked. A failed run SHALL print the end of the log of each of its containers, the application's and recovery environments' included. Failure output SHALL NOT include the values of local variables or reveal a restore token through a URL or an echoed command.

#### Scenario: A failed run

- **WHEN** a run fails after signing in
- **THEN** its printed output, including test output, the application's log and container logs, contains neither the run's passwords nor any bearer token, session cookie value or physical restore token, and no file of the run remains on disk other than the ignored dependency directory

#### Scenario: A recovery command fails

- **WHEN** a recovery command fails and its diagnostic includes the restore URL
- **THEN** the output identifies the failing recovery stage and exit status while masking the restore token

#### Scenario: Recovery log collection stops responding

- **WHEN** a failed run's private recovery engine stops responding during log collection
- **THEN** the run prints the available outer container logs and partial recovery output with secrets masked
- **AND** it identifies the log collection timeout and removes its resources
