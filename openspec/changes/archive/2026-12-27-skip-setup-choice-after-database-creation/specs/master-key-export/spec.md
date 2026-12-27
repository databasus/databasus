# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Steps are completed only in order and only by root admin`
- TO: `### Requirement: Only root admin can complete steps by request, and only in order`

## MODIFIED Requirements

### Requirement: Onboarding blocks until root admin confirms saving the current key

On any authenticated visit, root admin SHALL see the onboarding instead of the application while at least one onboarding step is pending. The key step is pending while the current key has no acknowledgment. This SHALL apply regardless of workspace or database setup and to existing installations. The onboarding SHALL take the whole screen, like the sign-in page, and the rest of the interface SHALL NOT be shown until every pending step is completed. It SHALL offer no close, skip, defer or "remind later" action. On a phone-sized screen its header SHALL show only the Databasus logo and name, without the documentation, community, GitHub, language and theme controls. No other master-key reminder, such as a floating notice, SHALL be shown.

The onboarding SHALL show only the pending steps, one at a time, in the fixed order of the onboarding steps: the language step, the setup choice, the key step, the step about losing the Databasus server and the step about losing a cloud. When more than one step is pending, each step SHALL show its position among the steps pending when onboarding opened as "Step N of M"; a single pending step SHALL show no position. The onboarding SHALL offer no way back to an earlier step. Language and setup actions SHALL be enabled at once. The action of the key step SHALL stay disabled until 15 seconds have passed since that step appeared, and the action of each explanation step until 30 seconds have passed since that step appeared; while the time runs, the action SHALL show the seconds left.

The key step SHALL explain that Databasus encrypts backups with the key and that the key is needed to decrypt the backups, including the backup of Databasus itself, if the server is lost.

The key step SHALL obtain the key through the export: at once when the instance does not require two-factor sign-in, and after root admin supplies the confirmation when it does. When the instance answers that the app code is expected, the step SHALL ask for a current app code or a recovery code and SHALL offer no send action; otherwise it SHALL ask for the emailed code as before. It SHALL then offer two ways to save the key: copying it to the clipboard, next to a preview that shows only part of the key, and downloading it as a text file. The copy SHALL work when the page is served over plain HTTP. The "I've saved it in a safe place" action SHALL stay disabled until root admin copies or downloads the key in this step and 15 seconds have passed since the step appeared; while the time runs, the action SHALL show the seconds left. That action SHALL record the acknowledgment for the current key, which completes the key step, and then show the next pending step or, when none is left, open the application. Obtaining, copying or downloading the key alone SHALL NOT record an acknowledgment.

The action of an explanation step SHALL complete that step. It SHALL read "Open Databasus" and open the application when the step is the last pending one, and "Next" and show the next pending step otherwise. When completing a step fails, the step SHALL show the refusal and stay in place. A reload SHALL show the onboarding again from the first step that is still pending.

The acknowledgment SHALL be recorded only for root admin, SHALL persist across browsers and sessions and SHALL belong to the current key, so a key replaced by recovery requires confirmation unless the restored data already acknowledges it.

When the instance requires two-factor sign-in, root admin has no connected app and the emailed confirmation code cannot be sent, the key step SHALL show the sending error. It SHALL also explain that the key can be copied from the server by hand from the file `databasus-data/secret.key` in the folder where Databasus is installed. It SHALL NOT show an absolute path or a copy command, because the host path of that folder depends on the installation. The step SHALL stay in place.

The instance settings SHALL offer a Download master key action in the Databasus backups section that opens a master-key dialog. The dialog SHALL explain why the key must be kept outside this server and give instructions for copying the key from the server that name the file `databasus-data/secret.key` in the folder where Databasus is installed, without an absolute path or a copy command. It SHALL NOT show whether the current key is saved, because onboarding already blocks the application while it is not. These instructions SHALL be reachable inside the dialog through at most one keyboard-operable disclosure. Pressing Download master key is the request for the key: the dialog SHALL obtain the key on opening, under the same confirmation rules as the onboarding key step, and offer the same partial preview, copy and download in the same layout. Nothing else in the section SHALL obtain the key. Closing the dialog SHALL discard the obtained key from the page.

#### Scenario: First visit of a new installation

- **WHEN** root admin signs in to a new installation and all five steps are pending when onboarding opens
- **THEN** the onboarding takes the whole screen instead of the interface, opens on the language step marked "Step 1 of 5", then shows the setup choice marked "Step 2 of 5" and, on continuing setup, the key marked "Step 3 of 5", and offers no way to skip or defer any step
- **AND** no floating master-key notice appears

#### Scenario: Root admin copies the key

- **WHEN** the key step shows the partial preview and root admin copies the key
- **THEN** the clipboard holds exactly the existing key and the "I've saved it in a safe place" action becomes enabled once 15 seconds have passed since the step appeared

#### Scenario: Root admin downloads the key

- **WHEN** root admin downloads the key from the onboarding key step
- **THEN** the file `databasus-master-key.txt` holds exactly the existing key and the "I've saved it in a safe place" action becomes enabled once 15 seconds have passed since the step appeared

#### Scenario: The key was neither copied nor downloaded

- **WHEN** the key step shows the key options and root admin has neither copied nor downloaded the key
- **THEN** the "I've saved it in a safe place" action is disabled and the key stays unacknowledged

#### Scenario: Root admin copies the key right away

- **WHEN** root admin copies the key 5 seconds after the key step appeared
- **THEN** the "I've saved it in a safe place" action stays disabled and shows the seconds left until 15 seconds have passed

#### Scenario: Root admin confirms saving

- **GIVEN** all five steps were pending when onboarding opened
- **WHEN** root admin presses "I've saved it in a safe place" after copying or downloading the key on a new installation
- **THEN** the acknowledgment is recorded for the current key
- **AND** the step about losing the Databasus server appears, marked "Step 4 of 5"

#### Scenario: Each later step waits before its action unlocks

- **WHEN** the step about losing the Databasus server or the step about losing a cloud has been shown for 10 seconds
- **THEN** its action is disabled and shows 20 seconds left
- **AND** the action becomes enabled once 30 seconds have passed since that step appeared

#### Scenario: Root admin finishes onboarding

- **WHEN** root admin presses "Open Databasus" on the step about losing a cloud marked "Step 5 of 5"
- **THEN** that step is recorded as completed and the application opens
- **AND** later visits in any browser do not show the onboarding

#### Scenario: Root admin reloads in the middle of the onboarding

- **WHEN** root admin completed the language step, the setup choice and the key step and reloads the page while the step about losing the Databasus server is shown
- **THEN** the onboarding opens on the step about losing the Databasus server, marked "Step 1 of 2"
- **AND** the key step is not shown again

#### Scenario: Completing a step fails

- **WHEN** root admin presses the action of a step and the instance refuses to complete it
- **THEN** the step shows the refusal, stays in place and stays pending

#### Scenario: Another administrator records an acknowledgment

- **WHEN** another administrator directly requests to complete the key step
- **THEN** the request is refused with 403 and the key stays unacknowledged

#### Scenario: The key is replaced by recovery

- **WHEN** a recovery installs another key on an instance whose onboarding steps were all completed
- **THEN** root admin is shown the onboarding with the key step only, without a step position
- **AND** its "I've saved it in a safe place" action opens the application

#### Scenario: The code cannot be sent

- **WHEN** the instance requires two-factor sign-in, root admin has no connected app, and sending the confirmation code fails
- **THEN** the key step shows the sending error and the instructions for copying the key from the server with the file `databasus-data/secret.key` in the folder where Databasus is installed
- **AND** the step stays in place

#### Scenario: Root admin opens the master-key panel

- **WHEN** root admin opens the master-key dialog from the Databasus backups section
- **THEN** the dialog offers the instructions for copying the key from the server with the file `databasus-data/secret.key` in the folder where Databasus is installed
- **AND** it shows no saved-state line, absolute path or `docker cp` command
- **AND** no key export is requested before root admin presses Download master key
- **AND** after that the key is obtained with a code exactly when the instance requires two-factor sign-in, an app code when root admin has a connected app and an emailed code otherwise, and then can be copied or downloaded

#### Scenario: Root admin closes the master-key dialog after obtaining the key

- **WHEN** root admin obtains the key in the dialog and closes it
- **THEN** the key leaves the page, and reopening the dialog obtains it again

#### Scenario: Onboarding with a connected app

- **WHEN** root admin with a connected app reaches the onboarding key step on an instance that requires two-factor sign-in
- **THEN** the step asks for an app code or a recovery code, offers no send action, sends no mail, and obtains the key after a correct code

### Requirement: Onboarding steps have a fixed order and are recorded separately

The instance SHALL define the onboarding steps in one fixed order (`LANGUAGE`, `SETUP_CHOICE`, `MASTER_KEY`, `SERVER_LOSS`, `CLOUD_LOSS`) and SHALL record the completion of each step separately. The backup status SHALL list the pending steps in that order, and the list SHALL be empty once every step is completed. The key step SHALL be completed exactly while the current key is acknowledged. Every other step SHALL stay completed once recorded, for the whole installation.

#### Scenario: A new installation lists every step

- **WHEN** root admin reads the backup status at the start of onboarding on a new installation with all five steps pending
- **THEN** the pending steps are the language step, the setup choice, the key step, the step about losing the Databasus server and the step about losing a cloud, in this order

#### Scenario: The status follows completed steps

- **WHEN** root admin has completed the language step, the setup choice, the key step and the step about losing the Databasus server
- **THEN** the backup status lists only the step about losing a cloud
- **AND** after that step is completed, the list is empty

#### Scenario: Completion reaches every browser

- **WHEN** root admin completes a step in one browser
- **THEN** the backup status read from another session of root admin no longer lists that step

### Requirement: Only root admin can complete steps by request, and only in order

Requests to complete a step SHALL require root admin. The instance SHALL refuse to complete a step on request while an earlier step is still pending, and the refusal SHALL change nothing. Completing a step that is already completed SHALL succeed without changing anything. Completing the key step SHALL record the acknowledgment for the current key. Automatic completion of the setup choice on database creation or upgrade SHALL NOT grant anyone permission to complete steps.

#### Scenario: Another administrator completes a step

- **WHEN** an instance administrator who is not root admin requests to complete any onboarding step
- **THEN** the request is refused with 403 and the step stays pending

#### Scenario: A step is completed out of order

- **WHEN** root admin requests to complete the step about losing a cloud while the step about losing the Databasus server is pending
- **THEN** the request is refused with 409 and code `onboarding_step_out_of_order`, and both steps stay pending

#### Scenario: A completed step is completed again

- **WHEN** root admin requests to complete a step that is already completed
- **THEN** the request succeeds and the pending steps do not change

#### Scenario: Root admin completes the key step

- **WHEN** root admin completes the key step
- **THEN** the current key counts as acknowledged, and the key step leaves the pending list

### Requirement: An upgrade shows only the steps that were never completed

An upgrade SHALL preserve progress and show new and outstanding steps in order. If any workspace has a database, the upgrade SHALL complete only the setup choice if pending, including on installations that added a database after an earlier upgrade. Storage and empty workspaces do not count.

#### Scenario: An installation with an acknowledged key is upgraded

- **WHEN** an installation with a database has acknowledged only the key
- **THEN** language, server loss and cloud loss appear as steps 1, 2 and 3 of 3

#### Scenario: No databases

- **WHEN** onboarding was complete with just a storage and an empty workspace
- **THEN** only the unnumbered choice appears and continuing opens the app with storage intact

### Requirement: Databasus setup choice

If the choice is pending after language selection, root admin SHALL see “How would you like to start?”, a primary “Continue Databasus setup” button (“Open Databasus” for the last step), “Recover Databasus from backup” and a gray hint below them reading “You can also recover from a backup later in Databasus settings.” Use the selected language. Both actions work immediately with a keyboard and on narrow screens. This step never requests the new key.

#### Scenario: Continue setup

- **WHEN** root admin continues setup
- **THEN** only `SETUP_CHOICE` completes and the next pending step or the application opens
- **AND** accounts, settings and data stay intact

#### Scenario: Completion in progress

- **WHEN** root admin repeats the action or attempts recovery during completion
- **THEN** both buttons stay disabled without a second request or dialog
- **AND** refusal enables both again and shows a localized error on the same step

#### Scenario: Start recovery

- **WHEN** root admin chooses recovery
- **THEN** the settings recovery dialog opens over the choice before key export and training
- **AND** opening, validation, failure and cancellation leave the choice and key pending if pending before

## ADDED Requirements

### Requirement: Creating a database settles the setup choice

Successfully adding a database in any workspace SHALL permanently complete only `SETUP_CHOICE` for the installation, even before language selection. This rule applies regardless of who created the database or which client they used. It SHALL preserve the key, its acknowledgment state, all other progress and recovery in settings.

#### Scenario: An agent sets up a database before first sign-in

- **WHEN** a database is added and the existing key is downloaded for the owner before any onboarding step has been confirmed
- **THEN** the pending steps are `LANGUAGE`, `MASTER_KEY`, `SERVER_LOSS`, `CLOUD_LOSS` in order
- **AND** the owner goes from “Step 1 of 4” directly to “Save the master key” at “Step 2 of 4”, where the same key is available again under the usual export rules
- **AND** the owner must still save and confirm it before the two recovery explanations

#### Scenario: First database after an upgrade with an acknowledged key

- **GIVEN** `LANGUAGE`, `SETUP_CHOICE`, `SERVER_LOSS` and `CLOUD_LOSS` are pending after upgrade
- **WHEN** a user adds the first database
- **THEN** only `LANGUAGE`, `SERVER_LOSS` and `CLOUD_LOSS` remain pending and the current key stays acknowledged

#### Scenario: The last database is deleted

- **WHEN** the only database is deleted before first sign-in
- **THEN** the setup choice stays completed and all other progress stays intact

#### Scenario: No database was created

- **WHEN** a fresh installation has only a workspace and storage or a first attempt to add a database fails
- **THEN** all five onboarding steps remain pending
