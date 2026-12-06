# Spec Delta

## ADDED Requirements

### Requirement: An address without an account is not added to the workspace

Adding a member SHALL first check the right to add a member with the requested role and only then look up the account. A user without the right SHALL get `403` with the code `permission_denied` for any address. A user with the right SHALL get `404` with the code `user_not_found` for an address without an account, and no user, member or email is created. The member invitations setting SHALL NOT affect adding by email.

#### Scenario: An admin adds an unknown address

- **WHEN** a workspace admin adds a member by an address that has no account
- **THEN** the response is `404` with the code `user_not_found`, there is no user with this address, and the member list has not changed

#### Scenario: Not allowed to add

- **WHEN** a user with the role `WORKSPACE_VIEWER` adds a member by an address that has no account
- **THEN** the response is `403` with the code `permission_denied`, the same as for an address with an account

#### Scenario: Member invitations are forbidden

- **WHEN** the instance settings forbid member invitations, and a workspace admin who is not an instance admin adds an existing user
- **THEN** the user becomes a member with the requested role

### Requirement: The add form suggests an invitation link

On the `user_not_found` response, the add-member form SHALL report that there is no account with this address. The suggestion to invite the person by link SHALL appear only if the user can create an invitation under the rules of `workspace-invitations`.

#### Scenario: Inviting is allowed

- **WHEN** a workspace admin who is allowed to create invitations enters an address without an account in the add form
- **THEN** the form reports that there is no account with this address and suggests inviting the person by link

#### Scenario: Inviting is not allowed

- **WHEN** the instance settings forbid member invitations, and a workspace admin who is not an instance admin enters an address without an account
- **THEN** the form reports that there is no account with this address and does not suggest an invitation

## MODIFIED Requirements

### Requirement: Adding an existing user makes them a member

Adding a member by the email address of an existing user SHALL make that user a member of the workspace with the requested role. Adding a user who is already a member SHALL get `409` with `code` `already_member` and SHALL NOT change their role.

#### Scenario: User with an account

- **WHEN** an admin of a workspace adds the address of an existing user as a member with the role `WORKSPACE_MEMBER`
- **THEN** the user is listed among the workspace's members with that role

#### Scenario: User who is already a member

- **WHEN** an admin of a workspace adds the address of a user who is already a viewer there, asking for `WORKSPACE_MEMBER`
- **THEN** the response is `409` with `code` `already_member`, and the user stays a viewer

### Requirement: The member list shows who the members are

The member list SHALL show for each member the user's email address, name and workspace role. It SHALL list the members in the order they joined, oldest first, and SHALL page with a cursor.

#### Scenario: Invited member in the list

- **WHEN** an admin of a workspace creates an invitation link and then lists the members
- **THEN** the member list holds the same members as before the invitation was created, and no entry carries the invitation's temporary name

#### Scenario: Member list longer than one page

- **WHEN** a workspace has more members than the requested page size and a client follows the cursor to the end
- **THEN** every member is listed exactly once, in the order they joined

## REMOVED Requirements

### Requirement: Adding an unknown address invites the user

**Reason**: The email invitation is replaced by the invitation link from the `workspace-invitations` spec.

**Migration**: To bring in a person without an account, a workspace admin creates an invitation link. Scripts that added an unknown address now get `404` with the code `user_not_found`.
