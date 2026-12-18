# Spec Delta

## ADDED Requirements

### Requirement: Saved S3 endpoints have a safe correction flow

A flagged storage SHALL show role-specific correction guidance and prevent unsafe renames. Valid upgraded settings SHALL still connect using their original credentials.

#### Scenario: A saved endpoint needs correction

- **WHEN** a member views a flagged storage or its disconnected test result
- **THEN** localized guidance directs editors to Storage settings and viewers to a workspace editor
- **AND** saved Test connection and rename entry are disabled while flagged, and a disconnected result shows the guidance once without a generic failure

#### Scenario: The saved endpoint remains valid

- **WHEN** an editor tests a valid S3 storage after upgrading
- **THEN** the saved test authenticates with the original keys

#### Scenario: A rename cannot proceed

- **WHEN** a flag arrives during editing or a rename receives an endpoint field error
- **THEN** the interface keeps the name draft, disables rename Save and explains how to cancel and edit Storage settings
- **AND** cancellation clears the rename guidance without clearing the storage flag, even if any rejected request finishes later
- **AND** an acknowledged rename updates the displayed name after cancellation without reopening the editor

#### Scenario: An ordinary name error is still actionable

- **WHEN** an active rename fails validation on the name
- **THEN** the editor sees the translated name error, no endpoint guidance and an enabled Save after correction
