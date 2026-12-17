# Spec Delta

## MODIFIED Requirements

### Requirement: The pack command archives and commits a finished change
A pack request in any language authorizes sync and one commit without further confirmation. Before writing, the agent SHALL verify that every task is checked, all declared prerequisites are archived and the normalized archive destination is free. If a check fails, the agent SHALL name unchecked tasks or other obstacles and leave the working tree and history unchanged.

Once these checks pass, the agent SHALL sync the delta specs into the main specs, archive the change and commit the implementation, main specs and archive together using the repository’s commit format. The agent MUST NOT include edits it did not make within the user’s requests or push the commit.

In a linked worktree, the agent SHALL also merge the pack commit into the local `develop` branch. The request SHALL count as consent to that merge. The agent SHALL resolve conflicts itself and rerun the tests of the packages they touched. It SHALL ask the user only about a critical conflict that the code and specs do not settle, or when another agent's uncommitted changes block the merge, and SHALL abort the merge before asking.

#### Scenario: Pack a finished change
- **WHEN** all tasks are checked, all prerequisites are archived, the archive destination is free and the user writes "pack"
- **THEN** the main specs contain the change's requirements, the change sits in the archive, and one new commit holds the code, the specs and the archive, with nothing pushed

#### Scenario: Pack an unfinished change
- **WHEN** a change has two unchecked tasks and the user writes "pack"
- **THEN** the main specs, the change directory and the Git history stay as they were, and the agent names the two unchecked tasks

#### Scenario: Another agent's edit in the working tree
- **WHEN** the user requests packing, task, dependency and destination checks pass, and the working tree holds an unrelated edit
- **THEN** the commit leaves that edit out, and it stays uncommitted in the working tree

#### Scenario: Pack in a linked worktree
- **WHEN** all tasks are checked, all prerequisites are archived, the archive destination is free and the user writes "pack" in a linked worktree
- **THEN** the local `develop` branch contains the pack commit, with nothing pushed

#### Scenario: A merge conflict the code resolves
- **WHEN** merging the pack commit into `develop` conflicts and the code and the specs show the right result
- **THEN** the agent resolves the conflict without asking the user and reruns the tests of the packages the conflict touched

#### Scenario: A critical conflict with no clear answer
- **WHEN** merging the pack commit into `develop` hits a critical conflict that neither the code nor the specs settle
- **THEN** the agent aborts the merge, `develop` stays as it was, and the agent asks the user

## ADDED Requirements

### Requirement: Archive a numbered series

Agent-driven archive and pack SHALL check dependency order and refuse collisions before sync or any write. Strip the leading number only for declared series members at the destination. Preserve dates, ordinary names and each operation’s existing prerequisites and sync rules. Only pack authorizes a commit and applicable local merge.

#### Scenario: A prerequisite is still active
- **WHEN** a later member is ready but an earlier change it depends on remains active
- **THEN** archive and pack identify the prerequisite and leave both changes and the main specs untouched

#### Scenario: Stable archive name
- **WHEN** the user archives or packs 02-orders-api after its prerequisites are archived and the destination check passes
- **THEN** its dated archive ends in orders-api and active siblings keep their names

#### Scenario: Standalone archive
- **WHEN** the user requests archive alone and all archive checks pass
- **THEN** the normalized archive is created without a commit or merge

#### Scenario: Archive collision
- **WHEN** that day's destination already exists
- **THEN** the agent reports the collision and leaves the archive, active change, main specs and history untouched
