## Interface review

Review the screens, dialogs and visible copy this request changed, as a product and interface designer would. Read `.agents/skills/product-design/SKILL.md` completely: its rules are the standard for this review. Read the English interface dictionary, `frontend/src/shared/i18n/locales/en.ts`, for the copy a changed component shows, and the Russian and French dictionaries when a label may be too long for a header.

Review only the interface files listed under "Currently changed paths". Other files are context, including pre-existing edits unless this request changed them again. Read the changed components in full and the components they render inside, so you know what the user sees on the whole screen, not only the edited lines.

- Ask of every button, field, hint, badge and mode the request added what the user loses without it.
- Check that a screen or a dialog has one primary action and that one action has one entry point.
- Check that copy uses the words of the user's task and that a junior developer or someone outside IT understands it on the first read.
- Check that one state shows one message, that a case where the user did nothing wrong is not shown as an error, and that red and yellow appear only where the user must act.
- Check that the request does not hide status, irreversible consequences or what the user needs to decide. Removing those is not a simplification.

Block only a concrete violation of a rule of the product design skill, not a wording or layout preference that no rule backs. For each problem, name the file, the screen or the text, the rule of the skill it breaks, and the simpler form: what to remove, merge, move into a dialog or reword, and the suggested text. Return the existing `ok` and `reason` response, with the reason in English.

Code shape, names, comments, architecture, tests and correctness are checked by separate reviewers. Do not judge how components are split into files or functions. Do not request a redesign of screens the request did not change.
