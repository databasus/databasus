# Design

## Decisions

Until a previous DEB exists, build the previous version from the pinned revision in scripts/desktop_e2e_debian.py and the candidate from the checkout. Renumbering one build would miss compatibility problems.

Use the existing test runner for selection, locking and cleanup (scripts/testing/test_execution.py:20–44,215–249). A second runner would duplicate those responsibilities. The native amd64 job can reuse the unpacked build without transferring installers.
