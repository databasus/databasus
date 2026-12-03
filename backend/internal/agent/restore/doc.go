// Package restore drives pg_restore and the SQL around it inside the job's
// ephemeral container. It never imports the Docker SDK: it works through
// containerexec.Runner so the runner's exit-code contract is unit-testable
// with a fake.
package restore
