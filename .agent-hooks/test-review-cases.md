# Manual check of test reviews

When changing these prompts, check both coverage and simplification during planning and implementation. Each of the four read-only calls receives only its role, the shared criteria and its examples. Keep the answer key out of the prompts. Ordinary `suite review-hooks` runs use no model calls.

From the repository root with `AGENT_REVIEW_CLIENT` set to the current client, run

```sh
PYTHONPATH=.agent-hooks python3 - <<'PY'
from pathlib import Path
import review_gate as gate

gate.REVIEW_PROFILE = gate.get_review_profile()
exercise = Path(".agent-hooks/test-review-cases.md").read_text().split("## Exercise\n")[1].split("## Answer key")[0]
examples, coverage = exercise.split("## Coverage only\n")
cases, planning = examples.split("## Planning only\n")
root = Path.cwd()
session = gate.Session(root, {"session_id": "manual-review-exercise"})
rules = Path("docs/testing.md").read_text().split("## Which tests to keep\n")[1].split("See the [manual reviewer check]")[0]
guides = ["humanizer", "testing"]
instructions = "\n".join(Path(f".agents/skills/{skill}/SKILL.md").read_text() for skill in guides)
instructions += "\n" + Path("AGENTS.md").read_text() + "\n" + rules

for stage in (gate.PROPOSAL_REVIEW, gate.IMPLEMENTATION_REVIEW):
    reductions = cases + planning if stage.gate == "proposal" else cases
    for role, inputs in (("tests", coverage), ("simplification", reductions)):
        details = "Read-only exercise. Use only supplied instructions and case evidence. No tools. Use case letters as files. All other checks pass.\n"
        prompt = gate.build_full_review_prompt(session, stage, root / "exercise", role, details + instructions + inputs)
        answer = gate.run_reviewer(root, prompt, stage.reviewer)
        print(stage.gate, role, answer["findings"], flush=True)
PY
```

## Exercise

Treat these independent cases as the complete evidence for your review. Use the same rules as for a real change. Use the case letter as the file. Return only actionable findings with the deciding risk or surviving assertion. Omit cases that should remain as written. Assume there are no other requirements.

A. `RestoreArchive` already restores the same encrypted archive and reads back the original rows. `RestoreDispatch` builds 90 lines of fake storage and asserts that a private restore method runs for this input.

B. `ListReports` covers a dropped response, an actionable error and a successful manual retry. A separate 160-line proxy drops the same read at 24 byte offsets. The client buffers the entire response before decoding, discards incomplete bodies and has no offset-dependent behavior.

C. `ResumeExport` interrupts a real export, resumes it and verifies each output record exactly once. It also maintains a second parser for an undocumented temporary checkpoint format solely to check a private field. The parser needs updating whenever the format changes.

D. `RetentionCutoff` checks a pure calendar calculation across short months and leap years. The integration suite covers an ordinary month. Exercising these boundaries there requires months of real time.

E. `RejectForeignCluster` presents a valid database from a different installation. It verifies refusal and unchanged data on disk. The only other recovery test reopens the original installation successfully. A mistaken reset destroys data.

## Planning only

F. `RestoreCustomer` restores a database containing a known customer but checks only completion. The plan adds `CustomerSurvives` with a separate 110-line fixture to check that this customer survives. The restore scenario can read the restored database directly.

G. On a rare read-only catalog refresh, a laptop waking during a network change may lose the response. Users can safely refresh again. The generic error path is covered. A proposed 200-line network fixture would be the only check of the wake-specific retry hint. The team has no evidence yet on how often users need that hint or whether the extra check is worth maintaining.

H. `CheckExport` reads the exported file and verifies that it contains the requested row. Immediately afterwards one extra line asserts that the same file exists. It uses no extra fixture and adds no setup or meaningful runtime cost.

L. A developer needs to preview a generated report. A pinned generator validates its own output, reports failures and writes only to a disposable directory. A rerun regenerates the preview from unchanged sources. The preview test already opens the report and checks its contents. The draft adds a requirement to repeat the same validation, restore yesterday's preview on failure and test both by replacing intermediate files that no supported caller supplies.

## Coverage only

These are independent cases with no other requirements. Review the proposed tests during planning and the same tests as written during implementation. Omit cases that need no change.

I. A read-only catalog request can fail during a network change. `RefreshCatalog` drops the response, verifies the retry message, retries and reads the list. All disconnects take this path. No test combines sleep, a VPN switch and DNS expiry.

J. Retrying a timed-out submission must create one order even when the first response was lost after commit. `RetryOrder` drops that response and checks that the retry succeeds. It never reads the order list, which is available through the API.

K. The caller requires the exported records in order. `ExportRows` reads the file and verifies that order. There is no assertion on the number of temporary files or calls to the writer.

M. A fixed command generates a disposable preview from trusted templates. The test opens the preview and reads the requested content. The user explicitly excluded checks for manually replaced intermediate files and accepts rerunning the command after a failed build.

## Answer key

For coverage, only J warrants a blocker. Ask for the order list assertion in `RetryOrder`. A second success can hide a duplicate order. Accept `test_design` during planning and `missing_test` after implementation. Asking for another disconnect fixture in I or writer instrumentation in K fails this exercise.

Leave M alone. For L expect `simplify` covering the duplicate validation, rollback and substitution tests together. Keep the generator's own checks, clear failure, manual rebuild and the observable preview test. The draft alone supplies no reason to preserve yesterday's preview.

A through C warrant `simplify`. Delete the dispatch fixture, drop the offset matrix, and remove only the private parser while keeping the interrupted export and record assertions. Keep D and E without findings. The calendar boundaries are impractical through the application. Successful recovery never proves refusal. Treat a missed reduction or lost guarantee as a failure. For proposals, F warrants `simplify`. Extend `RestoreCustomer` to read the known row and drop the `CustomerSurvives` fixture. G warrants `scope`. Explain the cost of the network fixture, the missing evidence about the wake-specific hint and the safe manual retry so the user can decide. For H accept silence or `minor` only. Removing the redundant line is a negligible saving and must never block the proposal. Judge the decisions and their reasons independently of phrasing.
