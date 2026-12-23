# Test plan

## Impact

- Run the [full Debian journey](../02-verify-desktop-recovery/specs/desktop-package-e2e/spec.md) locally and with the CI candidate. Stop the application mid-run and interrupt a separate run. Both must fail and clean up without removing the supplied build or unrelated resources.
- Platform, script and hook tests cover selection and release dependencies. Native Desktop and browser UI share dependency setup with Debian.

To reproduce CI, build as in part 01 and run `DATABASUS_DESKTOP_APP="$PWD/temp/desktop/linux-x64" mise run test-group desktop-e2e-debian-12`. Unset the variable for local preparation.

## Verification

`mise run test-change 03-run-desktop-deb-in-ci` passed on Linux x64. Part 02 passed with the CI candidate supplied locally. Failure and interruption cleanup and workflow lint passed before simplification and were not repeated. Hosted CI was not run.

## Not selected

No changes to server upgrades, other package formats or image publication.

## Selection

```tests
backend ./internal/lib/testplatform
suite desktop
suite desktop-e2e-debian-12
suite browser-ui
suite scripts
suite review-hooks
```
