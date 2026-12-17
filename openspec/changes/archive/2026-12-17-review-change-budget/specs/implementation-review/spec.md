# Spec Delta

## ADDED Requirements

### Requirement: Test adequacy and total change size

The prohibition on blocking acceptance for test volume alone in “What the full implementation review checks” SHALL govern reviewer judgments about test adequacy and simplification. The overall change budget SHALL count handwritten tests, drivers and fixtures on the same basis as implementation. Splitting work MUST preserve the evidence for each agreed outcome.

#### Scenario: Necessary tests exceed the change budget
- **WHEN** a feature consists of 501 lines of necessary test coverage
- **THEN** the change needs a split under the total budget, and the reviewer cannot demand deletion based on the number of test lines alone
