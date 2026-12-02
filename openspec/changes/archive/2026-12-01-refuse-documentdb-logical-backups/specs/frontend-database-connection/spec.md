# Spec Delta

## MODIFIED Requirements

### Requirement: A connection failure keeps the input and explains itself in the form

A failed test or refused submission SHALL keep every entered value and SHALL show its reason inside the form, without a browser dialog. A failure the server classifies for a physical PostgreSQL database SHALL show its steps. A failure the server classifies for a logical PostgreSQL database because it stores DocumentDB collections SHALL explain that the database must be added as MongoDB through the address of its MongoDB-compatible gateway, and the form's own explanation SHALL NOT contain `FerretDB`, `pg_dump`, `pg_restore` or `psql`. A refused save SHALL show the server's reason inside the translated connection failure text, as for any other refused save. An unclassified failed test of any database variant other than physical PostgreSQL SHALL also show the hint about the allowed IP list. Changing any connection setting, including an SSH setting, SHALL remove the feedback of a failed test. While a submission is pending, the form SHALL accept no input and SHALL prevent another submission. The form's own failure text and classified steps SHALL follow the selected language at render time, and the server's reason SHALL stay as the server wrote it.

#### Scenario: A test cannot reach the server

- **WHEN** a connection test answers that the database could not be reached
- **THEN** the form shows the server's reason inline with the allowed IP list hint, every value stays and no browser dialog opens

#### Scenario: A physical test fails and the SSH host changes

- **WHEN** a physical database's test shows a classified failure and the user changes the SSH host
- **THEN** the failure and its steps disappear

#### Scenario: A logical PostgreSQL test finds DocumentDB collections

- **WHEN** a logical PostgreSQL database's test fails with the reason code `DOCUMENTDB_COLLECTIONS`
- **THEN** the form shows a translated explanation that the database must be added as MongoDB through the address of its MongoDB-compatible gateway, without the allowed IP list hint, the explanation contains none of `FerretDB`, `pg_dump`, `pg_restore` and `psql`, and every value stays

#### Scenario: The language changes while a failure is visible

- **WHEN** a failed test is visible and the user changes the language
- **THEN** the form's text around the failure changes language, the server's reason stays literal and every value stays

#### Scenario: A save is refused

- **WHEN** the server refuses a save of the connection section
- **THEN** the section stays open with every value and shows the translated reason

#### Scenario: A repeated click during a pending save

- **WHEN** a user clicks the save control twice while the first save is pending
- **THEN** exactly one update request is sent
