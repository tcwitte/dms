# ADR-0005: Minimize dependencies

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

Third-party packages add code to the software supply chain that must be
reviewed, maintained, and updated. DMS should limit avoidable exposure without
reimplementing necessary protocol or security functionality.

## Considered Options

- Add only dependencies that provide a necessary capability.
- Add convenience dependencies whenever they reduce local implementation work.

## Decision Outcome

Chosen option: keep external dependencies to the minimum needed and prefer the
Go standard library when it provides a suitable solution. Before adding a
dependency, consider whether an existing dependency or standard-library
capability already meets the need. Do not impose a fixed dependency-count
threshold.

**Inferred rationale:** fewer unnecessary packages reduce the amount of
third-party code and transitive supply-chain exposure that must be assessed and
kept current.

## Consequences

- New dependencies should have a clear need and be maintained and updated with
  the rest of the project.
- Necessary integrations may still require external libraries; minimizing
  dependencies is not a reason to hand-roll complex security or wire-protocol
  code.
- The policy is a review principle rather than an arbitrary numerical cap.
