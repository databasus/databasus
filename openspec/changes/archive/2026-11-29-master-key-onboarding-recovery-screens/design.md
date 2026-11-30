# Design

## Context

See proposal.md for the motivation and specs/master-key-export/spec.md for the behavior.

- The server stores one onboarding fact: the digest of the acknowledged key and its time, in the `instancebackups` settings row (`backend/internal/modules/instancebackups/internal/configs/config.go:50-51`). `configs/service.go:240-258` checks root admin, writes both columns and records an audit event. `keyexport/service.go:154-164` refuses `isSaved: false` and passes the current key's digest. The status service compares the digests and returns `IsMasterKeyAcknowledged` (`health/status_service.go:51`), which the handler copies into the response (`httpapi/status_handler.go:68`).
- `PUT /master-key-acknowledgments` (`backend/api/openapi.yaml:3966-3995`) is the only operation that records the acknowledgment. The `api-design` skill names it as such in its master-key exception.
- On the frontend, `ApplicationScreen.tsx:213` and the floating notice selector `widgets/instance-backup-status/model/selectFloatingNotice.ts:10` read `isMasterKeyAcknowledged`.
- `ApplicationScreen.tsx:214` renders `MasterKeyOnboardingPage` instead of the application while the backup status says that the key is not acknowledged. After the acknowledgment, `onAcknowledged` refreshes that status, and the application replaces the page.
- `MasterKeyOnboardingPage.tsx:14` holds the 15-second wait. `MasterKeyOnboardingPage.tsx:39-47` counts it down with a one-second interval that subtracts 1 from state. `MasterKeyOnboardingPage.tsx:94-110` renders the locked action in the primary color and records the acknowledgment on click.
- `MasterKeyExport.tsx:25` keeps the obtained key file in component state. Unmounting the component discards the key.
- The website animation already tells a two-cloud story. `website/app/components/animationClock.ts:26` is a dependency-free clock with `wait`, `tween` and `stop` on top of `setTimeout` and `requestAnimationFrame`. `website/app/components/recoveryStage.ts` draws the SVG imperatively. It uses fixed dark colors (`recoveryStage.ts:14`) and a single kind of backup, and it measures arcs with `getTotalLength` and `getPointAtLength` (`recoveryStage.ts:676-689`).
- `assets/how-cloud-independence-works.html` tells the story with both kinds of backups and with the owner's key. It runs on GSAP and shows three clouds.
- The frontend and the website are separate modules, so the frontend cannot import website code. Inside the frontend, slices on one layer do not import one another (`docs/architecture.md`, Frontend).
- `frontend/src/pages/databases/wal-monitoring/ui/usePrefersReducedMotion.ts` already tracks the reduced-motion preference, but it lives inside another page slice.
- Theme tokens are CSS variables on the document root, named `--app-<role>` (`frontend/src/shared/theme/themeTokens.ts:91-97`), and switching the theme rewrites them in place.
- Two test layers walk the onboarding. The browser UI scenario `frontend/browser/scenarios/instanceBackups.spec.ts:128-232` installs a Playwright clock and runs 15 seconds forward. The browser end-to-end helper `download_master_key` in `e2e/browser/scenarios/application_screens.py:75-100` waits for real time, up to 20 seconds.

The approach answers to the root `AGENTS.md` (naming, logical units, comments, language in code), to `backend/AGENTS.md` (module roles, `errors.go`, migrations created with goose, enum values as `TEXT` without `CHECK`, contract first) and to `frontend/AGENTS.md`: effects declare their dependencies, `useEffectEvent` serves functions only effects call, displayed copy goes through the dictionaries, and code placement follows the FSD skill.

## Goals / Non-Goals

**Goals:**

- The server owns which steps exist, their order and which of them are pending. A later release adds a step by adding one value in one place.
- One page slice owns the whole onboarding, including the scenes.
- The scenes recolor with the theme without restarting the story.
- Screen tests can check the wait, the start delay, the stage sequence and reduced motion without a real browser and without real time.

**Non-Goals:**

- Sharing animation code between the website and the frontend.
- A general animation framework in `shared`. The engine stays with its only consumer.
- Pixel-exact visual references for the animation.

## Decisions

### 1. The `instancebackups` module owns the onboarding steps

A new internal package, `instancebackups/internal/onboarding`, holds the step enum with its fixed order, a repository for completed steps and a service. The module already owns the key acknowledgment, the backup status that gates onboarding and the Databasus backups the explanation steps describe, so no other module learns about onboarding.

Alternatives rejected:

- **A new `onboarding` module.** The key step's state lives in `instancebackups`, and the status that lists the pending steps is served there. A separate module would have to sit above `instancebackups` and serve a second status read for one list.
- **The `users` module, next to the root admin designation.** `users` is the lowest module and cannot read the key acknowledgment of `instancebackups`.

### 2. The order lives in code, completions live in a table

The service keeps the steps in one ordered slice: `MASTER_KEY`, `SERVER_LOSS`, `CLOUD_LOSS`. A later release inserts a value where it belongs. The pending list is that slice filtered by completion, so it keeps the order.

- `MASTER_KEY` is completed exactly while the stored acknowledgment digest equals the current key's digest, as today. Its completion stays in the settings row, so a replaced key brings this step back and no other.
- Every other step is completed when a row with its value exists in the new table `instancebackups_onboarding_steps`: `step TEXT PRIMARY KEY` and `completed_at TIMESTAMPTZ NOT NULL`. The step value is application-validated `TEXT`, as `backend/AGENTS.md` asks for enums. The table is part of the internal database, so the Databasus backup carries it and a recovery brings its rows.

Alternatives rejected:

- **One row per step for the key step too.** The key step must become pending again when recovery installs another key. A row would need the key digest as well and would duplicate the acknowledgment the settings row already holds.
- **A stored order or a version number per step.** The order is product behavior of the release that runs. Storing it would let old data dictate the order of a newer release.
- **A single "onboarding version" integer.** A release could not add a step in the middle without showing the steps after it again.

### 3. One operation completes any step, in order

`PUT /onboarding-steps/{onboardingStep}`, tag `instancebackups`, `x-access: admin`, takes `OnboardingStepCompletion { isCompleted: true }` and answers 200 with the same body. `isCompleted: false` answers 400 `invalid_request`, as `isSaved: false` does today. The service:

1. requires root admin through `users.RequireRootAdmin`, so another administrator gets 403;
2. computes the pending list and answers 409 `onboarding_step_out_of_order` when a step before the requested one is pending, changing nothing;
3. for `MASTER_KEY`, calls the existing acknowledgment, which keeps its audit event;
4. for any other step, inserts its row with `ON CONFLICT DO NOTHING`, so a repeated completion succeeds without a change.

Completing an explanation step writes no audit event. It records that root admin read a screen, and the audit log holds security and configuration events.

The backup status replaces `isMasterKeyAcknowledged` with the required array `pendingOnboardingSteps` of `OnboardingStep`, documented as being in completion order. `PUT /master-key-acknowledgments`, its schema `MasterKeyAcknowledgment` and the handler are deleted, and the `api-design` skill names the new operation as the one that records the key as saved.

Alternatives rejected:

- **Keep `PUT /master-key-acknowledgments` for the key step and add an operation for the others.** The frontend would choose an operation per step, and two operations would record onboarding progress.
- **`POST /onboarding-steps/{onboardingStep}/complete`.** The request sets the step's state to completed and is idempotent, which is what `PUT` means in this contract, as the acknowledgment operation already did.
- **Accept steps in any order.** A script or a stale tab could complete a later step first, and the onboarding would no longer guarantee that the key comes first.

### 4. The page shows the pending steps it received

`MasterKeyOnboardingPage` receives the pending list from the status and keeps it in state for the rest of its life. It shows the first step, completes it through the operation and then moves to the next one locally, without reading the status again. After the last one, `onCompleted` refreshes the status, and `ApplicationScreen` shows the application because the list is now empty. `ApplicationScreen` switches on a non-empty list instead of the removed flag, and the floating notice stays hidden while the list is not empty.

- The indicator shows "Step N of M" against the length of the received list, and nothing when the list has one step.
- The key step's action keeps its label. An explanation step's action reads "Open Databasus" when it is the last in the list and "Next" otherwise.
- Moving past the key step unmounts `MasterKeyExport`, which discards the key, as the security requirement asks.
- A reload reads the status again and starts from the first pending step.

Alternatives rejected:

- **Refresh the status after every step.** `ApplicationScreen` would see the list shrink and the numbering would change under root admin's eyes. The status adds nothing the page does not already know.
- **Keep the current step in the URL or in session storage.** The server already records each step, so a reload resumes without extra client state.

### 5. Each step derives its wait from its appearance time

A small hook takes the moment the step appeared and returns the seconds left. It computes them from `Date.now()` on each one-second tick and stops ticking at zero. Each step mounts its own instance, so a new step starts a new wait.

Subtracting 1 per tick, as `MasterKeyOnboardingPage.tsx:39-47` does now, drifts when the browser throttles timers in a background tab. A Playwright `fastForward` would also fire the interval only once. Deriving the value from the clock gives the right answer after any gap.

Alternatives rejected:

- **Keep the decrementing interval.** It is accurate only while every tick fires on time.
- **One shared countdown for the whole onboarding.** The spec counts each step from its own appearance.

### 6. The engine is copied, and the scenes are drawn anew

The page slice gets its own copy of the website's animation clock, adapted to the frontend's lint and naming rules. Two scene modules draw the server-loss and cloud-loss stories imperatively into an SVG, the way `recoveryStage.ts` does, so React does not render every frame. A React component owns each scene's mount, start and stop. The story reports each stage it begins to the component, which marks that stage in the list.

The scenes are drawn anew because their content differs from both sources, but they keep the visual vocabulary of `assets/how-cloud-independence-works.html` and the website's recovery picture, so a reader who has seen either recognizes them:

- a storage is a box with two labelled rows of slots, one for database backups and one for Databasus backups;
- the Databasus server is a card with the Databasus logo and name, with a short note under it such as "Lost" or "Restored";
- the database is a PostgreSQL cylinder under the server;
- the key flies to the new server's card and stays at its edge.

The pieces read from top to bottom in that order. The server-loss story has no cloud panel: a storage titled "S3 / FTP / other storages", a server card with Databasus inside it and one database. Only the server card goes down, and a new server card takes its place. A database backup flies from the database to Databasus and from there to the storage, because Databasus makes it. For the same reason the cloud-loss restore flies the other way: from the storage to Databasus and from there to the database. In the cloud-loss story each cloud is a panel holding its own storage, server and database, as in the asset. Flights are cubic curves computed from their end points instead of measured with `getTotalLength`, so the scenes also run in happy-dom. As on the website, a mostly vertical flight eases straight out of and into its ends, and only a long sideways flight between clouds arcs over the scene.

Alternatives rejected:

- **Bring GSAP from the HTML asset.** That adds a dependency for two scenes, when the existing clock already covers waits and tweens.
- **Embed the HTML asset in an iframe.** It follows neither the theme nor the interface language.
- **CSS keyframes only.** A story of dependent steps, with squares flying along arcs and a stage caption that follows the animation, cannot be kept in sync with keyframes on separate elements.
- **A package shared by the website and the frontend.** The repository has no shared JavaScript package between these modules, and adding one for a single reuse costs more than one copied file of about 80 lines.
- **Render every frame through React state.** Re-rendering 60 times per second for a decorative scene wastes work and complicates the tests.

### 7. Colors come from theme variables, read live

Every fill and stroke is a `var(--app-<role>)` reference. Database backups use `database-backup` and Databasus backups use `databasus-backup`, two theme roles with the same blue and yellow in both themes, so a copy looks the same in light and dark. The key uses `warning`. A lost server or cloud uses `danger`, a restored part uses `success`, and text and frames use `content`, `muted`, `surface` and `border`. The browser resolves the variables on each paint, so a theme switch recolors the running story without touching it.

Alternative rejected: reading the computed colors once at start. The scene would keep the old theme until it restarts, which the spec forbids.

### 8. The stage list is the text of the story

Next to each scene, an ordered list names every stage of its story: on its left on a wide screen, aligned with the top of the scene, as in the asset, and under it on a narrow one. The scene sits on the page without a background of its own, and the marked stage stands out on the page color. After the key restores Databasus, it fades out, so the restored server stands alone. The stage the story reports is marked, like the steps list on the website (`BackupRecoveryComponent.tsx:350`). The SVG is `aria-hidden`. The step's title, its description where it has one, and the list carry the meaning for screen readers. The list is not a live region, because announcing a new stage every two seconds would drown out the rest of the page. The labels of the storage rows are the legend: they name the two kinds of backups next to their colored slots, so color is not the only distinction. Each stage carries its number.

The scene component is keyed by the interface language, so a language change remounts the scene with the new labels and starts its pass again from the first stage, without the 7.5-second delay. The spec states this restart.

Alternative rejected: a relabel method in each scene that rewrites its text nodes and keeps the position. It adds an API to both scenes for a switch that is rare during a 30-second step.

### 9. A fixed schedule per scene

Each scene waits 7.5 seconds, so root admin first reads the title and the still scene, then plays its stages with fixed durations whose sum is at most 21 seconds. The first pass therefore ends about 28 seconds after the step appears, before its 30-second wait runs out. Each stage lasts at least a second longer than its animation, so root admin can read the marked stage before the next one starts. The second and third stages get one more second, because a one-second pause after the server or the cloud goes down and after the new server appears proved too short to follow; as on the website (`BackupRecoveryComponent.tsx:82`), a stage never ends before its animation. The scene is drawn once and every pass continues from where the previous one ended, then repeats without the 7.5-second delay. The storages keep their copies, and a full row drops its oldest copy while the others slide over, as on the website. The server restored in one pass becomes the running server of the next, and the lost cloud comes back while the first backups of the next pass start, so nothing jumps between passes. In the cloud-loss story the clouds take turns, as on the website: the cloud lost in one pass comes back with its stored copies but without its server and database, and the cloud restored in that pass goes down in the next. The stage list names the clouds of the current pass, so the scene component reports each new pass to the list. A starting budget:

| Server-loss story | s | Cloud-loss story | s |
|---|---|---|---|
| Backups go to the storages | 4.4 | Backups go to both clouds | 4.2 |
| The Databasus server goes down | 4.2 | A cloud goes down | 4.4 |
| A new server appears | 3.8 | A new server in the other cloud | 3.6 |
| Databasus is restored with the key | 4.2 | Databasus is restored with the key | 4.0 |
| Database backups continue | 3.6 | The database is restored | 4.0 |
| **Total** | **20.2** | **Total** | **20.2** |

The story is one chain of awaited `wait` and `tween` calls, and each tween measures its progress from `performance.now()` and clamps it at the end. While the tab is hidden, frames stop and a tween simply finishes on the first frame after the tab returns, so the chain continues in order. Because the stage list follows the stages the story reports, not a separate timer, the list and the scene cannot drift apart. No visibility handling is needed.

Alternative rejected: syncing the start of the animation with the end of the wait. The spec makes them independent, and a story that only starts when the action unlocks would never be watched.

### 10. Reduced motion shows a composed still scene

When reduced motion is requested, the scene draws one composed frame instead of playing: the backups in the storages, the new server with the key and the database. The cloud-loss frame also shows the lost cloud crossed out. The server-loss frame shows only the restored server, because the lost and the new server cards share one position. The stage list shows every stage, with none marked. The hook moves from `pages/databases/wal-monitoring/ui/` to `shared/hooks/`, because two page slices now need it and one slice cannot import another. WAL monitoring switches to the shared import.

Alternative rejected: a second copy of the hook in the onboarding slice. Two copies of one browser query drift apart.

### 11. Layout widens for the explanation steps

The key step keeps its 460-pixel column. The explanation steps use a column of about 1080 pixels, so the stage list fits beside the scene. The server-loss scene has one layout that scales to any width and stays near its drawn size on a wide screen. The cloud-loss scene has a wide and a compact layout, selected by `useIsMobile` from `shared/hooks` when the scene mounts; the compact one keeps both clouds side by side with smaller type, as the website does on phones. A later resize does not redraw the scene: the chosen layout scales with its `viewBox`, and the next mount, such as a language change, picks the layout again. So the only restart of a pass is the one the spec names.

Alternative rejected: one layout scaled to every width. At 320 pixels the type of the wide layout would shrink below a readable size.

### 12. Copy and dictionaries

New keys sit under `masterKey.onboarding` in all seven interface dictionaries: the step indicator with `{{step}}` and `{{total}}`, the title of each explanation step, the stage names, the labels of the storage rows, the other in-scene labels and the actions "Next" and "Open Databasus" with their countdown forms. The key step's existing keys stay. The copy follows the interface terms of `website/AGENTS.md` and describes how Databasus backs itself up, never that this installation is already backed up. Protocol and provider names such as S3 and FTP stay untranslated inside the translated storage title. The new problem code `onboarding_step_out_of_order` gets its translation under `errors` in every dictionary.

### 13. The language step reuses the interface's locale

The language step is an onboarding step like the others: the server records its completion, so an upgraded installation shows it once and a new one shows it first. It needs no new storage for the language, because the interface already keeps the chosen language in the browser through `useLocale().setLocale`, the same call the navbar's language control makes. Each tile reads its name from that language's own dictionary, `language.nativeName`, so a tile never translates. The preferred languages come from `navigator.languages`, reduced to their primary subtags the same way `resolveInitialLocale` does, kept in the browser's order and deduplicated. The current language is the selected tile, because the interface already shows it: marking English while the interface is Russian would contradict the screen.

Alternative rejected: keeping only the navbar's dropdown. Root admin may never notice it, and the onboarding is the one screen every root admin reads.

### 14. Both browser test layers fast-forward the clock

The browser UI scenario already installs a Playwright clock. It now runs 15 seconds on the key step and 30 seconds on each explanation step and checks the step indicator, the actions and one completion request per step along the way.

The browser end-to-end helper installs a clock in `open_application` before the first navigation. Installed time flows at the normal rate, so the other scenarios keep their real timing. `complete_onboarding`, which replaces `download_master_key`, then calls `fast_forward` past the longest wait, 30 seconds, on each step. Because the wait is derived from the clock (decision 5), one jump is enough. The helper checks the status through `pendingOnboardingSteps` instead of the removed flag.

Alternatives rejected:

- **Wait for real time.** Every root-admin sign-up would spend 45 seconds in onboarding instead of 15.
- **A build flag or setting that shortens the wait.** Production code would carry a branch that exists only for tests.

## Risks / Trade-offs

- [The animation engine now exists in the website and in the frontend] → It is a small file that has not changed since it was written. The frontend copy follows frontend rules, and nothing requires the two copies to stay identical.
- [A clock installed for the whole end-to-end page could change timing elsewhere] → Installed time flows normally and is only moved forward inside `complete_onboarding`. The test plan runs the whole browser end-to-end suite to show that the other scenarios still pass.
- [The pending list and the per-step operation break scripts that used `isMasterKeyAcknowledged` or `PUT /master-key-acknowledgments`] → The proposal marks the break. The policy in `docs/architecture.md` allows it when the frontend changes in the same release, and no other consumer of these operations exists in the repository.
- [Two tabs complete steps at the same time] → Each request checks the order against the stored state, and inserts are idempotent. The later tab's request either succeeds as a repeat or is refused as out of order and shows the refusal, and a reload shows the true state.
- [A step value stored by a newer release is unknown to this one] → It cannot happen: a binary refuses to start on a database migrated by a newer release, and a recovery accepts only archives of the running release. The repository still ignores rows whose value is not in the ordered slice.
- [Imperative SVG code is harder to test than React output] → Screen tests check what a reader can observe: the marked stage, the stage list, the labels of the storage rows and the absence of movement under reduced motion. The scenes expose no internals to the tests.
- [Two of the color roles, `databasus-backup` and `warning`, are close in the dark theme] → The key also differs by shape and by its text label, so the scene does not depend on telling those two colors apart.

## Migration Plan

One goose migration creates `instancebackups_onboarding_steps`, empty. Nothing is backfilled:

- a new installation lists all four steps;
- an installation whose key is not acknowledged lists all four steps;
- an installation whose key is acknowledged lists the language step and the two explanation steps, which is the upgrade behavior the spec asks for.

The backend and the frontend ship in one image. A downgrade is refused at startup by the one-way upgrade rule, so no rollback path for the table is needed.
