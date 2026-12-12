# Spec Delta

## ADDED Requirements

### Requirement: Logical verification excludes PostgreSQL row-level security

When a successful listing of a PostgreSQL logical backup includes a row-level security (RLS) policy or a separate instruction to enable row security, manual and automatic verification SHALL omit both kinds of entries and all object comments from the disposable restore. Verification SHALL check the remaining schema and data under the existing failure rules, regardless of the backup's age.

#### Scenario: An existing backup names a missing role in a policy

- **WHEN** a member verifies an otherwise restorable backup whose commented policy names a role absent from the verification database
- **THEN** verification completes without creating that role for the policy
- **AND** the disposable database contains all backed-up rows, including rows the policy would hide from that role

#### Scenario: Statistics are available for a small table

- **WHEN** verification restores a single two-row table with an RLS policy and collects its table statistics successfully
- **THEN** the report shows an estimated row count of two for that table

#### Scenario: The policy applies to everyone

- **WHEN** automatic verification restores an otherwise valid backup containing a policy for all users and a second table with row security enabled but no policy
- **THEN** both tables and their data restore without their policies or row security activation
- **AND** the verification completes

#### Scenario: An unrelated object has a name containing POLICY

- **WHEN** a backup contains an RLS policy and a table named "audit POLICY history" with data and a table comment
- **THEN** the verification restore retains that table and its rows but skips its comment and all other object comments

#### Scenario: Only row security activation is present

- **WHEN** a logical backup contains a commented table with row security enabled and no policies anywhere in the archive
- **THEN** verification restores the table and its data without enabling row security or restoring the comment

#### Scenario: An archive has no RLS entries

- **WHEN** a logical backup contains a commented table named "audit POLICY history" and no RLS policies or row security activation
- **THEN** verification restores the table, its rows and its comment

#### Scenario: A missing role also prevents data from loading

- **WHEN** a backup contains an RLS policy and a stored role reference that cannot load because its role is absent
- **THEN** verification fails with the restore tool's exit code and the available sanitized diagnostic

### Requirement: Archive preparation preserves the normal restore verdict

If the archive listing returns an error exit code, the agent SHALL discard any partial listing and use the normal unfiltered restore verdict. If the agent cannot run the listing or write the selection, it SHALL report a setup failure without a restore exit code.

#### Scenario: The initial listing exits unsuccessfully

- **WHEN** the archive listing exits with an error after returning partial output
- **THEN** the agent runs the ordinary unfiltered restore and judges the backup by that restore's result
- **AND** a failure to create a policy for a missing role still fails that restore

#### Scenario: The agent cannot prepare the selection

- **WHEN** the listing succeeds but the agent cannot write the selected entries
- **THEN** the agent reports a setup failure without starting the restore or supplying a restore exit code

### Requirement: RLS and comment exclusions stay inside the disposable verification database

Logical verification SHALL leave the stored backup intact. The exclusions SHALL NOT apply to a restore into a user's database or change the source database's row security or comments.

#### Scenario: A member restores the same backup after verification

- **WHEN** a member restores the verified backup into a compatible database where the required roles exist
- **THEN** the backup still restores the original policies, row security activation and comments on policies and tables
- **AND** the source retains its original policies, comments and row security settings
