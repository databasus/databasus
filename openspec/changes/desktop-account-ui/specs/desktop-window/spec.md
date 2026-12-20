# Spec Delta

## ADDED Requirements

### Requirement: Controls for personal installations

Desktop SHALL hide team management and restore verification controls regardless of account count. These visibility rules SHALL leave server screens, saved policies, permissions and background operations unchanged.

#### Scenario: Manage a workspace
- **WHEN** an owner opens workspace settings in Desktop
- **THEN** omit members, role changes, ownership transfer and invitations
- **AND** keep workspace naming, deletion and audit history

#### Scenario: Manage the installation
- **WHEN** an administrator opens Databasus settings in Desktop
- **THEN** omit controls for external registration, member invitations, workspace creation policy and mandatory two-factor authentication
- **AND** keep the mail server, audit logs and authorized Databasus backup controls
- **AND** keep Profile, personal authenticator settings and the administrator's Users page available

#### Scenario: Open a logical database
- **WHEN** a user views a logical database in Desktop
- **THEN** keep configuration, health checks, logical backups and restores subject to existing permissions
- **AND** hide the Verifications tab and restore verification settings
- **AND** omit verification actions and badges from both backup tables and cards
