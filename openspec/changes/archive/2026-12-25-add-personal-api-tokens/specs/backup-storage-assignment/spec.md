# Spec Delta

## MODIFIED Requirements

### Requirement: Current cleanup counts obey database and workspace access

Reading current cleanup SHALL require user authentication under `api-http-server` and permission to view the database's current workspace. An instance administrator SHALL retain existing workspace-access privileges. A non-admin outside the workspace SHALL receive 404 with code `not_found`; an unauthenticated request SHALL receive 401 with code `unauthenticated`.

Counts SHALL include only that database's obligations attributed to its current workspace. Later transfer SHALL NOT move earlier cleanup attribution or reveal previous-workspace cleanup to new viewers. Responses SHALL contain aggregate pending and failed-file counts only, without provider errors, file names, credentials, signed addresses or inaccessible storage identities. Duplicate deletion requests SHALL NOT move a file's original attribution to a later workspace. Source-storage deletion SHALL continue to follow that storage's own editing permissions.

#### Scenario: Member of another workspace

- **WHEN** a non-admin with no membership in the database's current workspace requests its cleanup counts
- **THEN** the response is 404 with code `not_found` and no counts are exposed

#### Scenario: Listing by storage does not grant database access

- **WHEN** a non-admin can view a storage but cannot view the current workspace of a listed database
- **THEN** listing configurations by that storage returns 404 with code `not_found` without exposing cleanup counts

#### Scenario: Instance admin without workspace membership

- **WHEN** an instance admin reads a database's configuration without workspace membership
- **THEN** its safe current cleanup counts are available under the existing administrator privileges

#### Scenario: No session

- **WHEN** a caller with neither a valid session nor a valid personal token reads cleanup counts
- **THEN** the response is 401 with code `unauthenticated`

#### Scenario: A database is transferred again

- **WHEN** a database with work attributed to workspace B moves later to workspace C
- **THEN** that earlier work continues without being exposed through C's configuration summary

#### Scenario: A later request repeats an earlier file

- **WHEN** a new workspace's change requests deletion of a file already attributed to an earlier workspace
- **THEN** the same obligation is retained without moving its original attribution or revealing it to the new scope
