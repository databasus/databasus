# Spec Delta

## ADDED Requirements

### Requirement: Cloud retries preserve failure evidence

Only requests owned by the independent test client SHALL have a three-attempt limit including its client retries, with increasing backoff inside the deadline. Only transient failures on safe reads or conclusively uncommitted repeatable operations qualify. The harness SHALL preserve production retry and replay rules and SHALL NOT retry a provider call or a failed cycle.

#### Scenario: A response is lost

- **WHEN** an independent inspection read times out or the service throttles a test listing
- **THEN** retry within budget and fail on exhaustion
- **AND** never replay an uncertain write, multipart completion or ambiguous delete

#### Scenario: The provider violates the contract

- **WHEN** authentication, authorization, content, inventory or protection evidence fails
- **THEN** report the target and operation immediately without retrying the assertion
