# Bring Your Own Container App Validator

Language-agnostic application validation that runs your own container image and command in the zero-egress sandbox.

- Variant: `byo`
- Image: `registry.example.com/acme/app-validator:1.0.0`
- Profiles: none, the command carries the check
- Tools: `user-supplied`

## Use it

Bind the validator on a `Repository`. Playbooks that open pull requests declare the variant they need under `spec.requires.validator`, and Faber refuses to open a pull request until the sandbox verdict passes.

```bash
faberctl catalog install validators/app-container-byo --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Faber never installs toolchains. Build an image that already holds your compilers, dependencies and test runner, push it to a registry your cluster can pull from, and Faber runs your command with no secrets and no egress. Every validator runs in an ephemeral gVisor sandbox with no Secrets, no service account token and no egress.

## Example images per language

The validator does not care which language you use. Point `spec.validator.image` at any image that holds your toolchain and set `command` to your usual check.

| Language | Example image | Example command |
| :--- | :--- | :--- |
| Java | `maven:3-eclipse-temurin-21` | `mvn -o -q verify` |
| C/C++ | `gcc:14` with CMake | `cmake -S . -B build && cmake --build build && ctest --test-dir build` |
| Rust | `rust:1` | `cargo test --offline` |
| Go | `golang:1` | `go test ./...` |
| Python | `python:3.13` | `pytest -q` |
| Node | `node:22` | `npm test` |
| .NET | `mcr.microsoft.com/dotnet/sdk:9.0` | `dotnet test --no-restore` |

Bake dependencies into the image (for example `mvn dependency:go-offline`, `cargo fetch`, `npm ci`) because the sandbox has no network access.
