# Spec Delta

## MODIFIED Requirements

### Requirement: Setting up and recovering an instance are documented

The product documentation SHALL describe how an instance gets its administrator - the first account created on it - and SHALL describe how to create an account from the host console, how to reset an administrator password and how to recover a forgotten administrator address, in the same place and in every language the documentation ships. The description of account creation SHALL say that the first account created from the console on an empty instance becomes its administrator. It SHALL identify the console command for changing passwords. The public documentation SHALL also answer the question of what to do when the administrator address or password is lost, and link to those steps.

Documented command examples SHALL NOT present `admin` as the address an owner is expected to use, and the documentation SHALL NOT describe the instance as holding a user named `admin`. Where the placeholder address is mentioned at all, it SHALL be as the account an instance created before this change still carries until its owner replaces it.

#### Scenario: An owner searches the documentation

- **WHEN** an owner who cannot sign in reads the published password documentation
- **THEN** it explains both resetting the password and listing the administrator addresses
- **AND** the same guidance is reachable from the questions answered on the home page

#### Scenario: An operator automates the first administrator

- **WHEN** an operator who deploys instances from scripts reads the published password documentation in any published language
- **THEN** it shows the command that creates an account from the console with its parameters
- **AND** it points to `--new-password` for password changes

#### Scenario: Reading about roles

- **WHEN** a reader consults the access-management documentation in any published language
- **THEN** it describes the first account created on the instance as its administrator, without claiming that account's address is `admin`

### Requirement: Creating the same account from the host again changes nothing

Outside recovery, running the command for an address that already belongs to an active account holding the requested role and a password SHALL succeed. It SHALL report that the account already exists, that nothing changed and that its password was not changed, and SHALL leave that account's password, name and sessions untouched. Deployment scripts may repeat this command on ordinary rollouts outside recovery. On mounted-file recovery targets they SHALL defer provisioning until recovery succeeds.

Running the command for an address that belongs to any other account SHALL fail and change nothing. This covers an account holding the other role, a deactivated account and an account without a password, such as one created through Google or GitHub.

#### Scenario: Re-running provisioning on every deployment

- **WHEN** an operator runs the same create command twice, with a different password the second time and both runs outside recovery
- **THEN** the second run succeeds and reports that nothing changed and that the password was not changed
- **AND** the account still signs in with the first password

#### Scenario: The address belongs to an account with another role

- **WHEN** an operator creates an administrator account for an address that a member account already holds
- **THEN** the command fails, and that account is still a member with its old password

#### Scenario: The address belongs to a deactivated account

- **WHEN** an operator creates an account for an address whose account is deactivated
- **THEN** the command fails, and the account stays deactivated

#### Scenario: The address belongs to an invited account

- **WHEN** a live workspace invitation link exists and an operator creates an account for an address that has no account
- **THEN** the account is created, and the invitation stays live

#### Scenario: The address belongs to an account without a password

- **WHEN** an operator creates an administrator account for an address whose active administrator account signs in through Google or GitHub and has no password
- **THEN** the command fails, and the account still has no password
