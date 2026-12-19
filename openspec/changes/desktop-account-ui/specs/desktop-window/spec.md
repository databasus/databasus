# Spec Delta

## MODIFIED Requirements

### Requirement: Local workflows

Desktop SHALL keep the backend port private, deny clipboard reads and preserve server workflows on server installations. The following Desktop visibility rules override the corresponding server screen defaults regardless of account count. They SHALL leave saved settings and background operations unchanged.

#### Scenario: Configure a local installation
- **WHEN** a user configures PostgreSQL or opens settings in Desktop
- **THEN** skip the physical backup choice in both directions and omit agent setup, invitation links and the health address
- **AND** accept manually pasted connection strings and storage credentials

#### Scenario: Manage a workspace
- **WHEN** an owner opens workspace settings in Desktop
- **THEN** omit members, role changes, ownership transfer and invitations
- **AND** keep workspace naming, deletion and audit history

#### Scenario: Manage the installation
- **WHEN** an administrator opens Databasus settings in Desktop
- **THEN** omit external registration, member invitations, workspace creation policy and required second factor controls
- **AND** keep the mail server, audit logs and authorized Databasus backup controls
- **AND** keep Profile, personal authenticator settings and the administrator's Users page available

#### Scenario: Open a logical database
- **WHEN** a user views a logical database in Desktop
- **THEN** keep configuration, health checks, logical backups and restores subject to existing permissions
- **AND** omit restore verification settings, tabs, actions and badges
- **AND** replace a hidden tab address with Backups

#### Scenario: Open a recovered physical database
- **WHEN** a user selects a physical database or follows a link to its backups, monitoring or verifications in Desktop
- **THEN** show Config directly at its matching address without a tab bar
- **AND** omit physical backup configuration, backup lists and actions, WAL monitoring and restore verification
- **AND** show healthcheck history with its period selector while database health checks are enabled
- **AND** keep the database listed and retain its other settings

## ADDED Requirements

### Requirement: Desktop preserves ordinary account access

Desktop SHALL use the regular registration, sign-in and sign-out flows. Hiding controls SHALL leave authorization and second-factor requirements unchanged.

#### Scenario: Start with an empty installation
- **WHEN** the first user opens Desktop
- **THEN** offer administrator registration and the usual master key download before workspace setup

#### Scenario: Sign in after recovery
- **WHEN** recovery completes with existing accounts
- **THEN** show the regular sign-in screen in the same window
- **WHEN** an administrator signs out and a restored member signs in
- **THEN** show only that member's permitted workspaces and actions without retaining administrator access
