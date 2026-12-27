# master-key-export Specification

## Purpose
Helps the instance owner retain the existing master key separately and controls its deliberate export without exposing it through ordinary account or settings responses.

## Requirements

### Requirement: Exported key material is never an ordinary response field

The key SHALL leave the server only through the explicitly authorized file download. It SHALL NOT appear in ordinary settings, account or status responses, URLs, logs, telemetry, browser persistent storage or cacheable responses. Download authorization SHALL be short-lived, single-use and purpose-bound. The audit log SHALL record the actor and export event without key material or download credentials.

#### Scenario: A download credential is reused

- **WHEN** a caller reuses an already consumed key-download credential
- **THEN** the download is refused and the key is not returned again

### Requirement: Only root admin exports the master key, with an emailed code when the instance requires two-factor sign-in

Export SHALL require root admin's active browser session or valid personal API token. Ordinary instance administrators and workspace members SHALL receive no key or export capability.

When the instance does not require two-factor sign-in, either root-admin credential SHALL be sufficient, and the export SHALL ask for no further identity confirmation, whether or not root admin has a connected authenticator app. Anyone holding either credential can then download the key; requiring two-factor sign-in is the protection against that. A confirmation request SHALL then be refused with 409 `identity_proof_unavailable`.

When the instance requires two-factor sign-in, by either method, export SHALL additionally require a single-use confirmation by root admin's second factor:

- When root admin has a connected authenticator app, the confirmation SHALL be a current app code or an unused recovery code, checked under the rules of the `authenticator-app` spec. Requesting a confirmation SHALL send no mail, SHALL need no mail server, and SHALL answer that the app code is expected, with no expiry time.
- Otherwise the confirmation SHALL be a code sent to root admin's address through the configured system mail server and bound to the exact session or personal token that requested it and to the export purpose. When the instance has no mail server or root admin's address is not usable, a confirmation request SHALL be refused with 409 `identity_proof_unavailable`. This holds under the authenticator app method too, for a root admin whose app was reset or who signs in only through an external identity provider.

The account password SHALL NOT be accepted as this confirmation. A missing, wrong, expired, reused or wrong-purpose code SHALL yield no key.

The downloaded file SHALL contain exactly the existing key; export SHALL NOT regenerate the key or change its bytes.

#### Scenario: Root admin downloads without two-factor sign-in

- **WHEN** the instance does not require two-factor sign-in and root admin obtains the key through the export
- **THEN** the file contains exactly the existing key and the installed key is unchanged
- **AND** no password or code was requested

#### Scenario: Root admin with an app on an instance without the requirement

- **WHEN** the instance does not require two-factor sign-in, root admin has a connected app, and root admin requests a confirmation
- **THEN** the request is refused with 409 `identity_proof_unavailable` and the export succeeds without a code

#### Scenario: Root admin downloads with two-factor sign-in

- **WHEN** the instance requires two-factor sign-in, root admin has no connected app, and root admin requests a code, receives it and supplies it with the download
- **THEN** the file contains exactly the existing key

#### Scenario: Root admin confirms with the app

- **WHEN** the instance requires two-factor sign-in, root admin has a connected app, and root admin requests a confirmation and then supplies a current app code with the download
- **THEN** the confirmation answer names the app method and carries no expiry time, no mail is sent, and the file contains exactly the existing key

#### Scenario: Root admin confirms with a recovery code on an instance without a mail server

- **WHEN** the instance requires the authenticator app method and has no mail server, and root admin with a connected app supplies a recovery code with the download
- **THEN** the file contains exactly the existing key and that recovery code stops working

#### Scenario: Root admin without an app under the app method and without mail

- **WHEN** the instance requires the authenticator app method and has no mail server, root admin's app was reset or disconnected, and root admin requests a confirmation
- **THEN** the answer is 409 `identity_proof_unavailable` and no key is transferred

#### Scenario: Two-factor sign-in is required and no valid code is supplied

- **WHEN** the instance requires two-factor sign-in and root admin requests an export without a code, with a wrong, expired or already used emailed code, with a code issued for a recovery, with a wrong app code, with an app code already used in the same 30-second period, or with only the account password
- **THEN** the request is refused and no key is transferred

#### Scenario: Another administrator requests a download

- **WHEN** another administrator directly requests key export
- **THEN** the request is refused with 403 and no key is transferred

#### Scenario: Root admin uses a personal token for both steps

- **WHEN** an agent requests email confirmation with root admin's token and supplies the owner's valid code with that same token
- **THEN** the export issues the usual single-use download credential

#### Scenario: An emailed code crosses credentials

- **WHEN** the caller submits an emailed export code using a different root-admin token or session
- **THEN** the export fails with `400 identity_proof_invalid` and issues no download credential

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

### Requirement: A key that is not acknowledged brings back only the key step

When the current key differs from the acknowledged one, the key step SHALL become pending again, and no other step. The completions of the other steps SHALL belong to the installation's data, so a Databasus recovery SHALL bring the acknowledgment and the completions its archive holds.

#### Scenario: The current key is no longer the acknowledged one

- **WHEN** every onboarding step was completed and the installation now runs with a key that differs from the acknowledged one
- **THEN** the pending steps are only the key step

#### Scenario: A recovery brings the completed steps

- **WHEN** a recovery installs an archive of an installation that had completed the step about losing the Databasus server
- **THEN** the recovered installation does not list that step as pending

### Requirement: The first onboarding step chooses the interface language

The language step SHALL show tiles with native names, browser preferences first, a gap and all remaining languages. Highlight the current language. Selection immediately updates the interface and persists in this browser. The next action completes language selection.

#### Scenario: Root admin chooses a language

- **WHEN** the browser prefers Russian then English and the page opens in Russian
- **THEN** their native names appear first in that order with Russian selected and a gap before other tiles
- **AND** selecting English switches the interface and highlight to English while retaining the Russian native name

#### Scenario: Root admin moves past the language step

- **WHEN** root admin confirms the language
- **THEN** language completes and the localized choice opens if pending, otherwise the next pending step or app opens

### Requirement: Onboarding discards the key when root admin leaves the key step

When root admin moves from the key step to the next onboarding step, the page SHALL discard the obtained key. The later steps SHALL neither show the key nor keep it, and they SHALL request no key export.

#### Scenario: Root admin moves past the key step

- **WHEN** root admin presses "I've saved it in a safe place" after obtaining the key
- **THEN** the step about losing the Databasus server shows no key, no preview and no copy or download action
- **AND** no further key export is requested while the later steps are shown

### Requirement: The fourth onboarding step shows recovery after the Databasus server is lost

The step's title SHALL say, in plain words for readers who are not native speakers, that Databasus makes backups of itself, so root admin can restore it on a new server. The step SHALL show no description under the title. Its scene SHALL show both kinds of backups going to a storage, the loss of only the Databasus server, a new server restored from the Databasus backup with the key root admin brings, and database backups continuing.

#### Scenario: Root admin watches the server-loss story

- **WHEN** the step about losing the Databasus server is shown
- **THEN** its scene and its stage list show, in this order, both kinds of backups going to a storage such as S3, the Databasus server going down, a new server restored from the Databasus backup with the owner's key, and database backups going to the storage again
- **AND** the database server stays available during the whole story, and no stage says that it goes down

### Requirement: The fifth onboarding step shows recovery after a whole cloud is lost

The step's title SHALL offer, in plain words, backing up to two or more storages at once so root admin does not depend on one cloud or region, with no description under it. Its scene SHALL show two numbered clouds, each with its region and an example provider, receiving both kinds of backups, the loss of one cloud with its servers, a new server in the other cloud, Databasus restored with the key root admin brings and the database restored. Each following pass SHALL swap the roles of the clouds.

#### Scenario: Root admin watches the cloud-loss story

- **WHEN** the step about losing a cloud is shown
- **THEN** its scene and its stage list show, in this order, two clouds with both kinds of backups going to each of them, cloud 1 going down, a new server in cloud 2, Databasus restored with the owner's key and the database restored through Databasus

#### Scenario: The story repeats with the other cloud lost

- **WHEN** the cloud-loss story starts its second pass
- **THEN** cloud 1 is back with the copies its storage kept, without a server or a database
- **AND** the stage list and the scene show cloud 2 going down and a new server started in cloud 1

### Requirement: The explanation steps promise no backup that does not exist yet

The copy of the two explanation steps SHALL describe how Databasus backs itself up and recovers. It SHALL NOT state or imply that a backup of Databasus or of a database already exists on this installation.

#### Scenario: A fresh installation without storages

- **WHEN** root admin reaches the explanation steps on an installation that has no storages yet
- **THEN** the copy says that Databasus backs itself up
- **AND** no text claims that this installation is already backed up

### Requirement: The explanation scenes name their stages and both kinds of backups in text

Each explanation step SHALL list the stages of its story as text next to its scene. A legend SHALL name database backups and Databasus backups next to their colors, so the two kinds are told apart by a text label as well as by color.

#### Scenario: Root admin reads an explanation scene

- **WHEN** an explanation step plays its story
- **THEN** the legend shows a text label for database backups and one for Databasus backups next to their colors
- **AND** the stage list marks the stage the scene is showing

### Requirement: The explanation scenes play on a fixed schedule

When reduced motion is not requested, the scene on each explanation step SHALL start moving 7.5 seconds after the step appears, and the stage list SHALL mark the stage it is showing. One pass of its story SHALL end before the step's action unlocks, and the story SHALL then repeat without the delay while the step is shown. A change of the interface language SHALL start the pass again from its first stage, without the delay.

#### Scenario: The step has just appeared

- **WHEN** an explanation step has been shown for 2 seconds
- **THEN** its scene is still, shows the starting state and no stage is marked

#### Scenario: The first pass ends before the action unlocks

- **WHEN** an explanation step has been shown for 30 seconds without a language change
- **THEN** its scene has shown every stage of its story at least once

#### Scenario: The language changes during the story

- **WHEN** root admin changes the interface language while an explanation step plays its third stage
- **THEN** the scene starts again from its first stage at once, in the new language
- **AND** the wait of the step's action keeps counting from the moment the step appeared

### Requirement: The explanation scenes respect reduced motion

When the system asks for reduced motion, each explanation step SHALL show a still scene with the same elements and list every stage of its story as text, with no stage marked, instead of playing the animation. The 30-second wait of the step's action SHALL still apply.

#### Scenario: Reduced motion is on

- **WHEN** root admin reaches an explanation step with reduced motion requested by the system
- **THEN** the step shows a still scene and the text of every stage, with no movement and no marked stage
- **AND** its action still unlocks only once 30 seconds have passed since the step appeared

### Requirement: The explanation steps follow the interface theme and language

The scenes SHALL use the colors of the current light or dark interface theme and SHALL change them when the theme changes, without restarting the story. The backup copies SHALL keep the same blue and yellow in both themes. All copy of the explanation steps, including the labels inside the scenes, SHALL be shown in the interface language and SHALL change with it.

#### Scenario: Root admin switches the theme during the story

- **WHEN** root admin switches between the light and dark theme while an explanation step plays
- **THEN** the scene takes the colors of the new theme, the backup copies keep their colors and the story continues from the stage it was showing

#### Scenario: Root admin uses another interface language

- **WHEN** the interface language is not English
- **THEN** the step text, its action, the stage list, the legend and every label inside the scene are shown in that language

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
