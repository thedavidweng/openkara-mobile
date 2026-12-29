# ADR 0001 — License the mobile edition under PolyForm Shield

Date: 2026-12-29
Status: accepted

## Context

The desktop app is open source under the AGPL. The mobile edition ships through
app stores, whose terms conflict with the AGPL. Its source should be readable,
but another party must not publish a competing build of it.

## Decision

License this repository under PolyForm Shield 1.0.0, with no later conversion
to an open source license. Contributors sign an agreement that lets the
maintainer relicense their work. Shared code stays in the desktop repository
under its own license, and its copyright holder licenses it for this app.

## Consequences

- This repository is source-available, not open source. Do not call it open source.
- Code moved here from the desktop repository needs the same rights as the app:
  the maintainer's own work, or work under the desktop contributor agreement.
- A fix that helps both editions goes to the desktop repository first.
