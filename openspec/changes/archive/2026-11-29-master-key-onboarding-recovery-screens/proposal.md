# Proposal

## Why

Master-key onboarding asks root admin to save the key, but the reason the key matters is only a sentence of text. Root admin does not see that Databasus backs itself up, that this backup is how an installation comes back after its server is lost, and that the key is the one thing the backup does not contain. Two short animated screens after the key screen show both recovery cases: losing the Databasus server, and losing a whole cloud when backups live in two clouds.

Onboarding will keep growing. Today the server stores one fact, whether the current key is acknowledged, so a new screen would either be skipped by existing installations or force them through every old screen again. Each onboarding step therefore becomes a separate record in a fixed order, so an upgraded installation shows only the steps root admin has not completed yet.

## What Changes

- Onboarding becomes an ordered list of steps that the server owns. This change defines four, in this order:
  1. **Choose the interface language.** Tiles name each language in itself, for example "English" and "Русский". The languages the browser prefers come first, the others follow after a gap, and the current language is highlighted. A tile switches the interface at once and remembers the choice in the browser. The action is enabled at once.
  2. **Save the master key.** The current screen. Its "I've saved it in a safe place" action still records the key as saved, then moves to the next pending step.
  3. **Databasus survives the loss of its server.** An animation shows database backups and Databasus backups, in two distinct colors, going to a storage such as S3 or FTP. Then only the Databasus server (VM) goes down. A new server appears, Databasus is restored from its own backup with the key root admin saved, and the database backups continue. The database never fails in this story.
  4. **You can back up to 2 or more storages at once, so you don't depend on one cloud or region.** An animation shows both kinds of backups going to two clouds, each labeled with its number, region and an example provider (AWS in America, Hetzner in Europe), as on the website. One cloud goes down entirely, a new server appears in the other cloud, Databasus is restored with the key, and then Databasus restores the database from the storage. On the next pass the clouds swap roles, as on the website.
- The backup status lists the pending onboarding steps in their fixed order. Root admin sees onboarding while that list is not empty, and sees only the steps in it. A new step added by a later release is shown alone after the upgrade.
- Each step's action records that step as completed. A reload continues with the next pending step.
- The key step stays tied to the current key: a key replaced by recovery brings back the key step only. The other steps are completed once per installation and come with a Databasus recovery like the rest of the internal database.
- The server refuses to complete a step while an earlier step is still pending.
- The onboarding shows "Step N of M" when more than one step is pending. The last pending step's action is "Open Databasus", and the other explanation steps use "Next".
- The key screen keeps its action disabled for 15 seconds and screens 3 and 4 for 30 seconds from the moment the screen appears, and each shows the seconds left. The key screen also still requires copying or downloading the key.
- The animation on screens 3 and 4 starts 7.5 seconds after the screen appears and repeats while the screen is shown. The first pass ends about 28 seconds after the screen appears, before the 30-second wait ends.
- With reduced motion requested by the system, screens 3 and 4 show a still scene instead of the animation. The wait still applies.
- The copy on screens 3 and 4 does not claim that backups already exist. It says that Databasus backs itself up, which holds on a fresh installation as soon as a storage is added, and on an installation in manual mode as well. Screens 3 and 4 have only a title and no description.
- The new copy, including the labels inside the animations, appears in all seven interface languages.
- The browser end-to-end flow that signs up root admin walks every pending step.

**BREAKING** in the user API:

- `PUT /master-key-acknowledgments` (`acknowledgeMasterKey`) is deleted. Completing the key step through the new onboarding-step operation records the key as saved instead.
- The `isMasterKeyAcknowledged` field of the backup status is deleted. The list of pending onboarding steps replaces it.

The frontend changes in the same release, as the API compatibility policy allows. Nothing is kept for the old operation or field.

### Out of scope

- The key screen's export, code confirmation, copy, download and host instructions stay as they are.
- No storage setup, Databasus backup settings or any other configuration inside onboarding.
- No Back action between the steps and no way to skip a step.
- No onboarding for users other than root admin.
- No change to the website's disaster recovery section, its animation code or `assets/how-cloud-independence-works.html`.
- No change to the master-key dialog in the Databasus backups section.
- No new animation library.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `master-key-export`: the onboarding requirement changes from one screen to an ordered list of separately recorded steps, adds a wait to every step, 15 seconds on the key step and 30 seconds on the explanation steps, and adds requirements for step records, their order, upgrades, key replacement and the two explanation steps with their animations.

## Impact

- **Backend.** The `instancebackups` module owns the onboarding steps: their fixed order, a new table for the steps not tied to the key, the pending list in the backup status and the operation that completes a step. The key step reads and writes the existing per-key acknowledgment. One migration adds the table.
- **API contract.** A new operation completes an onboarding step, with a new problem code for a step completed out of order. The old acknowledgment operation and status field are deleted.
- **Frontend.** The onboarding page shows the pending steps from the status, with a step indicator and the animated recovery scenes. The scenes use colors from the application theme, so they follow the light and dark themes. The backup copies keep the same blue and yellow in both themes. The application switch to onboarding and the floating backup notice read the pending list. The seven interface dictionaries gain the new copy and the new problem code.
- **Browser tests.** The browser UI scenario and the shared root-admin sign-up helper of the end-to-end suite walk every pending step and fast-forward the browser clock, so each sign-up does not wait 45 seconds.
- **Documentation.** The `api-design` skill names the operation that records the key as saved, so it changes with the operation.
- **Website.** Unchanged.
- **Module rules.** The change answers to the root `AGENTS.md`, `backend/AGENTS.md` and `frontend/AGENTS.md`. The browser end-to-end helper follows the Python rules of the root `AGENTS.md` and `docs/testing.md`.
