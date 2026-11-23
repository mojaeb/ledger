# ADR 0002: GORM version transition

- Status: Accepted
- Date: 2026-11-21

## Context

The repository currently depends on GORM v1 (`github.com/jinzhu/gorm`) and GORM v2 (`gorm.io/gorm`). The migration service uses v2 while core models such as `Transaction` still define callbacks against v1. This means the migration is partial and behavior may differ depending on which GORM API operates on a model.

## Decision

Do not remove either GORM dependency or convert models as part of unrelated feature work. Complete the v2 transition as a dedicated change: inventory callbacks, tags, associations, scopes, and raw queries; add representative database coverage; migrate one bounded domain at a time; and remove v1 only after no model or service relies on it.

Migration code must stop and return the first schema error. `InitMigrations` now does so and rolls back its transaction rather than allowing a later successful `AutoMigrate` call to hide an earlier failure.

## Consequences

- Both dependencies remain until the transition is complete.
- New code should use GORM v2 APIs, but should not assume legacy models have v2 callbacks or association semantics.
- The final v1 removal requires a separate compatibility review and migration plan.
