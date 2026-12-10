# Base Image EOL Refresh

Finds application Dockerfiles whose `FROM` base image is on an end-of-life runtime line and opens a minimal HITL pull request that updates only the `FROM` line(s) to the next supported line pinned by digest, validated by the repository's own build and test suite via `app-container-byo`.

## Supported Runtime Table

Checked on **2026-12-10** against upstream release schedules (Node.js Release WG, Python devguide, Go release policy, and endoflife.date). This table is refreshed with each pack release.

| Runtime | EOL lines targeted | Next supported target | Notes |
| --- | --- | --- | --- |
| Node.js | `node:16`, `node:18`, `node:20` (EOL Apr 2026) | `node:22-alpine` (pinned by `@sha256`) | Major upgrades across Node 14 or older require manual migration |
| Python | `python:3.8`, `python:3.9` | `python:3.12-slim` (pinned by `@sha256`) | Python 2.x to 3.x is never automated (proposal only) |
| Go | `golang:1.21`, `golang:1.22`, `golang:1.23` | `golang:1.24-alpine` (pinned by `@sha256`) | Multi-stage build and runtime stages move together |

## Safety contract

- Default trust: `HITL`, ceiling `HITL`.
- Blast radius strictly limits edits to `Dockerfile` and `Dockerfile.*` files (max 3 files, max 20 lines).
- Never edits application source code, never crosses breaking major jumps (such as Python 2 to 3), and never guesses when a registry digest cannot be resolved.
