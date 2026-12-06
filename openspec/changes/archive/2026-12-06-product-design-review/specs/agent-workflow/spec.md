## ADDED Requirements

### Requirement: The quick interface check reviews frontend edits
When a finished turn changes a frontend source file that renders the interface, a frontend style sheet or an interface dictionary, the quick interface check SHALL review the screens and copy the turn changed against the repository's product design skill, whether or not the turn belongs to an OpenSpec change. It SHALL reject the turn for each broken rule of the skill, name the screen or the text and the rule, and suggest the simpler form.

#### Scenario: A turn adds a second button for one action
- **WHEN** a turn adds a header button that opens a second way to add a member next to the existing one
- **THEN** the quick interface check rejects the turn, names the screen and the rule, and suggests one entry point

#### Scenario: A turn changes only copy
- **WHEN** a turn changes only an interface dictionary and the new label names the mechanism instead of the user's task
- **THEN** the quick interface check rejects the turn and suggests a label in the words of the task

#### Scenario: A turn without interface files
- **WHEN** a turn changes only backend code, frontend test files or documentation
- **THEN** the quick interface check does not start

#### Scenario: An interface file changed before the request
- **WHEN** the only changed interface file in the working tree was changed before the request, and the turn leaves it alone
- **THEN** the quick interface check does not start

#### Scenario: A turn next to an earlier interface edit
- **WHEN** one component file was changed before the request and the turn changes another component file
- **THEN** the quick interface check starts and reviews only the file the turn changed

#### Scenario: A preference without a rule
- **WHEN** the only remark about a turn is a wording preference that no rule of the skill backs
- **THEN** the quick interface check accepts the turn

#### Scenario: Code shape stays with its own check
- **WHEN** a turn adds a component file that holds two unrelated components whose screens follow every rule of the product design skill
- **THEN** the quick interface check does not report the split, and the quick code-shape check judges it

### Requirement: A proposal that changes the interface sketches its screens
When an OpenSpec change adds or changes a screen, a dialog or visible copy, its design document SHALL hold a screen sketch of every new or changed screen and dialog: a plain ASCII drawing showing its elements in order, the primary action and the visible English texts. The change SHALL write the design document for this reason alone, even when nothing else calls for one.

#### Scenario: A proposal with a new dialog
- **WHEN** the agent writes a change that adds a dialog
- **THEN** its design document holds a screen sketch of the dialog with its fields, its primary action and its texts

#### Scenario: A small interface change without other design decisions
- **WHEN** the agent writes a change that only renames a button and adds a hint, and nothing else calls for a design document
- **THEN** the change still holds a design document with a screen sketch

#### Scenario: A backend-only proposal
- **WHEN** the agent writes a change that touches no screen, dialog or visible copy
- **THEN** the design document is not required for a screen sketch
