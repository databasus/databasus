# Spec Delta

## ADDED Requirements

### Requirement: A Files database has no version

The system SHALL NOT detect, store or return a version for a Files database.

#### Scenario: A Files database has no version

- **WHEN** a member tests the connection to a Files database, creates it and reads it
- **THEN** neither the test response, nor the create response, nor the read response contains a version
