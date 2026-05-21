# Cadock Project Contract

This file is the working agreement for how Cadock should be shaped.

## Goal

- Keep Cadock a small, opinionated deploy tool for Caddy and Docker.
- Make it reliable for my own projects first.
- Prefer boring, explicit behavior over broad flexibility.
- Hide complexity behind a simple common path.

## Code Rules

- Remove code unless it clearly earns its place.
- Avoid helpers that only move a line or two.
- Keep helpers only when they hide real complexity or encode a real rule.
- Keep related code close together.
- Prefer one obvious place for a rule over repeating it in many files.
- No named returns.
- No fragile error string matching.
- No direct Cadock terminal output outside `ui`.
- Keep Cobra commands thin.
- Keep workflow code focused on state-changing flows only.

## Config Rules

- Normalize config early.
- Defaults should be applied before workflow logic runs.
- Validation should check the normalized shape, not compensate for missing defaults everywhere.
- Fail early on user errors that are clear and fixable.
- The runtime should be able to trust validated config.

## Docker Rules

- Use the simplest container identity scheme that works.
- Prefer deterministic names first.
- Only add labels if they clearly reduce code or complexity.
- Do not add metadata just because it is available.
- Keep Docker helpers domain-specific and small.

## Hashing Rules

- Hashing is acceptable only when it gives stable revision identity.
- The hash should represent the effective runtime config, not random implementation detail.
- Keep hashing hidden behind a small, obvious call site.
- Do not make hashing a framework inside the tool.

## Workflow Rules

- `deploy`, `rollback`, and `harden` are state-changing workflows.
- `status`, `logs`, and `tunnel` are direct commands.
- Workflow code should read like a sequence of intent.
- Do not push workflow complexity into the command layer.
- Do not pull command plumbing into workflow unless it removes real duplication.

## User Experience Rules

- Error early when the user can reasonably fix the problem.
- Keep messages concrete and actionable.
- Do not over-validate things the config layer already guarantees.
- The default path should be the easy path.

## Release and Testing Rules

- No release plumbing unless it clearly helps daily use.
- Do not add test burden just for its own sake.
- Prefer direct verification on the real target environment when needed.

## Current Bias

- Minimal surface area.
- Opinionated workflows.
- Maintainable by one person.
- Simple enough to trust, strict enough to prevent obvious mistakes.
