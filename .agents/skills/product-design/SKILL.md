---
name: product-design
description: Judge a Databasus screen, dialog or visible copy the way a product and interface designer would. Covers removing what the user does not need, one primary action, plain copy, quiet states, asking less, risky actions, errors, empty states, consistency and the browser check. Use when designing, building or reviewing a screen, a dialog or visible copy, and when writing the screen sketches of an OpenSpec change.
---

# Product design

A screen is finished when nothing is left to remove, not when nothing is left to add. People who open Databasus want their backups to work and their attention only where something needs them. Many of them are not database administrators.

These rules judge what the user sees. [Frontend design](../../../docs/frontend-design.md) owns the conventions for density, disclosure, dirty state, feedback and containers, and [frontend localization](../../../docs/frontend-localization.md) owns how copy is stored and translated. Apply them too, without repeating them here. The [frontend-localization skill](../frontend-localization/SKILL.md) covers changing copy in every dictionary.

## Remove first

For every button, field, hint, badge and mode, ask what the user loses without it. If the answer is nothing, remove it.

- One action has one entry point. Two buttons that lead to two ways of doing the same thing become one button whose dialog offers both.
- A secondary or rare action moves into the dialog of the primary action, or behind a disclosure.
- A header holds as few actions as the screen allows. Its labels fit on one line in every interface language.

## Hierarchy

A screen or a dialog has one primary action. Its styling and that of destructive actions follow the **Actions** convention of [frontend design](../../../docs/frontend-design.md#density-fields-and-actions).

## Copy

- Labels use the words of the user's task, not of the mechanism: "Existing user" and "Invite", not "By email" and "By link".
- A junior developer or someone outside IT understands every sentence on the first read. Prefer the short everyday word.
- A technical term that cannot be avoided, such as WAL or point-in-time recovery, gets a short explanation next to it or a link to the website.
- A label must not invite the browser to do something unwanted. A field for finding a user is labelled "User", not "Email", because "Email" starts autofill.
- A placeholder shows an example of the value, never the label itself.
- Write copy for the longest interface language. A label that only fits in English is too long.

## States and messages

- One state has one message. A title, a description and a hint stacked about the same thing become one sentence, with a link inside it when the user needs to go somewhere.
- A case where the user did nothing wrong is a quiet hint with the next step, not an error. "No user with this address" next to a link that switches to inviting is a hint.
- Red and yellow appear only where the user must act, such as a failing backup or a full storage. Everything else stays calm, so that the important signal stands out.
- A static hint appears once, not on every row or in every section.
- Prevent rather than report: an action that cannot succeed is disabled, and the reason or the next step is shown next to it.
- Dates and durations are easy to read and do not break a line badly. An absolute date and a relative one, such as "in 3 days", sit on separate lines when both are needed.

## Asking

- A creation form asks only for what is required. Everything else has a sensible default and is changed later in the settings.
- Nothing is asked that the application can derive, such as a default port from the database engine.

## Risky actions

- The confirmation matches the risk. An irreversible action asks for confirmation, and a harmless one does not.
- The confirmation names the object, such as "Delete database prod-db?", and its button is a verb with the object, such as "Delete database", never "OK" or "Yes".

## Errors and empty states

- An error says what happened and what the user can do now. It shows no codes or internal details and does not blame the user.
- An empty screen says what to do first and offers that action.

## Consistency

- The same thing has the same name and the same interaction on every screen. Use the terms of the [glossary](../../../docs/glossary.md) in their everyday form.
- Before inventing a pattern, find a similar existing screen and reuse its solution.

## Never hide what the user needs

Removing is not hiding. Status, irreversible consequences and the facts the user needs to decide stay visible. A disclosure holds optional detail, never a warning or the state of a backup.

## Screen sketches

A [screen sketch](../../../docs/glossary.md) shows a screen before code exists. Apply the rules above to the sketch before any code exists, because removing a button from a sketch costs nothing.

```
+--------------------------------------------+
| Add member                             [x] |
| ( Existing user | Invite )                 |
| User   [ name or address            ]      |
| Role   [ Member                   v ]      |
|                                [ Add ]     |
+--------------------------------------------+
```

## Check in the browser

Code and tests do not show how a screen wraps. Before finishing, open the changed screen through the [run-app skill](../run-app/SKILL.md) and look at it in the language whose text runs longest on that screen, usually French or Russian, at a narrow width of 320 CSS pixels. Fix what wraps badly, overlaps or looks crowded.
