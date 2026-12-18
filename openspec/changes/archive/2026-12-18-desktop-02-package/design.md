# Design

## Context

The backend resolves installed resources beside its executable. The existing tool builder prepares one bundle per target.

## Goals / Non-Goals

Build the three application directories with one root mise command. The window and service launcher come later.

## Decisions

Run the same build locally and in the amd64 scripts job. Check the Go module files before compilation, install JavaScript dependencies from frozen locks and build the frontend once. Let Electron's downloader fetch the pinned runtime for each target.

Select Electron, Go's `GOOS` and `GOARCH` and the prepared tool bundle together. Put the entry in `resources/app/`, place the icon and backend in `resources/` and copy the frontend into `resources/ui/build/`. Copy the contents of `temp/desktop-tools/<target>/bundle/` beside the backend, preserving paths and executable bits.

## Risks / Trade-offs

The build can require network access. If assembly fails, fix the error and rerun. Successful cross-compilation does not establish runtime support. Use packages only for development and testing until licenses and notices are supplied.
