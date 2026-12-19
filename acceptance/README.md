# Local acceptance

Use the common workspace root, Go 1.27.5, Node 22.14.0, Playwright 1.66.1 with its bundled Chromium build 1260, and Python 3.9+. Set NODE_PATH and PLAYWRIGHT_BROWSERS_PATH to the approved cached tools. No project-installed browser or personal profile is needed. Use a fresh numeric QA ID each time.

```sh
make -C blackdagger management
npm --prefix blackdagger-web-kit run build
node blackdagger/acceptance/run.cjs QA-0200
```

The runner extracts the actual archive. It launches an isolated loopback management process and temporary profile per workflow. Only the local denied-response stub and test-owned metadata are injected. The results bind the native executable, archive and browser hashes. Review images, inspect assertion logs, and run the supplied plan checker before using the results. PROBE=1 is a non-promotable diagnostic mode without images. A macOS run cannot satisfy Linux or container-only gates.

For a network-disabled Linux run, pre-provision a reviewed local Linux runner image by digest with Node 26.15.1, Python 3.9+, Playwright 1.66.1, Chromium 1260 and all runtime libraries. Its environment must resolve the Playwright module and browser, and its test identity must have write access to the disposable output folder. Do not mount home directories or an engine socket. The host generates a new project ID and uses a private scratch tmpfs. The loopback service, fixture and browser run together in that sandbox. The binary and extension mounts are read-only. The runner must already exist locally. No image or browser is downloaded by these commands.

```sh
GOARCH=arm64 make -C blackdagger linux-management
docker compose -f blackdagger/compose.acceptance.yaml config --quiet
python3 -B blackdagger/acceptance/docker.py
```

Set QA_IMAGE to the reviewed local name with its sha256 digest before running the last command. The container uses the invoking non-root UID and GID to write to the private output directory. Root identities are remapped to 65532. Container teardown targets only the generated project. The run is invalid if any case is absent, blocked or failed.

## Additional checks

With the same browser environment run `node blackdagger/acceptance/effects.cjs` from the common root to exercise the real editor and CLI validation paths with a Go coverage build. A fresh workspace is seeded before measuring. The runner requires execution of the validator, checks zero coverage at the process, dial, start and persistence entry points and verifies that the scheduler, SMTP and command execution packages are absent.

Run `make -C blackdagger test-management` for the portable packages, browser client and local HTTP/CLI contract checks. The host smoke tests use disposable workspaces. Run `make -C blackdagger test-navigation` with the cached Playwright installation for keyboard, history, form, locale and layout checks. The two HTTP suites use loopback and require the sibling plan fixtures.

From a fresh output directory build the host, Windows and Linux targets, copy the Linux executable to the Blackcart context and copy the packaged companion to `artifacts/companion.zip`. Run the distribution check first and store its JSON in `artifacts/docker-distribution.json`. Run `python3 -B blackdagger/acceptance/release.py stage` then `python3 -B blackdagger/acceptance/release.py` to bind the inputs and test digest rejection. Linux and Windows distribution builds use a neutral module name in their temporary stages. The first-party module declaration and import prefixes are the only transformations. Candidate source hashes are recorded before this transformation. The Windows CycloneDX file lists linked Go modules, with the toolchain recorded separately.

For distribution verification run `make -C blackdagger test-distribution` on an isolated local Docker engine matching the Linux binary architecture. Only synthetic build contexts are used. The checker inspects saved layers, creates restricted containers without networking and compares the workspace after recreation. It removes its uniquely named containers, images and volumes. An unavailable engine returns a blocker. A successful distribution check does not replace the browser acceptance run.

## Local extensions

Use the engine architecture when setting GOARCH. The runner recipe in Runner.Dockerfile expects a minimal build context with the reviewed Playwright 1.66.1 and playwright-core directories under node_modules and both base images available locally. Build offline with --network=none and --pull=false. Select the result by digest. After a successful run, move the fresh evidence directory under artifacts/evidence and retain lane.json alongside the build manifest. Follow the plan review procedure before running the final checks. The supplement follows one synthetic workspace through retry, template creation, a local run, Web Kit pairing and revocation, actual stdio and CLI reads, evidence import, draft review and a process restart. It compares identifiers and state between those interfaces. It loads the sibling Blackcart inventory as a read-only input. Source metadata and evidence use offline examples. Keep the popup closed while a code is visible in management and capture only after consumption. The separate real-client check uses its own temporary workspace.

Keep the known prior Linux reader at artifacts/archive/linux-2.1/blackdagger-linux and its previous release manifest under artifacts/archive/QA-0200. For a different trusted source set QA_PREVIOUS_LINUX and QA_PREVIOUS_SHA256. Never use a digest derived from untrusted input as the trust anchor.

Use `make test-library` in the core checkout to compare the embedded examples to the three sibling flow repositories. Run `make test-mcp-clients` with isolated-capable Codex and Claude Code installations. Run `node blackdagger/acceptance/classic.cjs` from the common workspace after building the v1 assets and CLI. Synthetic captures require a separate visual review.

The classic UI imports the shared sources in `internal/management/web`. Keep that sibling tree when building in isolation. After a shared change run `npm --prefix blackdagger-web-kit run sync-workspace` and rebuild the companion. The release checker verifies the exact shared JavaScript, CSS, original logo, font files and license in the ZIP. Keep `blackdagger.png` identical to `assets/images/blackdaggerReadme.png`. Both Latin subsets and weights (400 and 600) are from the pinned `@fontsource/inter` package. Include its license when updating the fonts.

Run `node blackdagger/acceptance/workspace.cjs` after rebuilding both binaries, or use `make -C blackdagger test-workspace` with fresh frontend assets. It starts two loopback applications with independent temporary stores, compares the same templates at three widths and saves eight original images and result.json in artifacts/comparison. Review those eight images and record the SHA-256 of result.json under `resultSha256` in comparison/review.json with `reviewed` set to true only after a privacy check. Compare the stage captures separately.

Run `make -C blackdagger test-operations` from the common workspace for a local interactive workflow check. For the gallery, run the browser script in the same isolated Linux runner as the plan suite. Use a fresh output directory with the pre-provisioned QA_IMAGE set by digest.

```sh
mkdir artifacts/operations
export QA_RUN=QA-2600 QA_UID=$(id -u) QA_GID=$(id -g) QA_OUT="$PWD/artifacts/operations"
docker compose -p bdinspect26 -f blackdagger/compose.acceptance.yaml run --rm --no-deps --pull never acceptance node blackdagger/acceptance/operations.cjs artifacts
```

Compare the 11 product captures and results image with `operations/result.json`. Review them for private information and verify the host digest against the Linux candidate. After approval, record the digest of that JSON in `operations/review.json` using the same structure as the comparison review. The gallery checks all 12 hashes. Never reuse approval across runs. `make -C blackdagger test-mcp-clients` covers both stdio and HTTP with temporary client profiles.

After reviewing all stage images and the extra classic and supplement captures, record those extra image hashes relative to artifacts in supplement-review.json under the images key. Mark reviewed only after inspecting the pixels. Run `python3 -B blackdagger/acceptance/gallery.py QA-NUMBER` from the common workspace with the new numeric ID to verify the approved inputs and create the private gallery. The index links back to each original action, outcome and stage result.

Run `python3 -B blackdagger/acceptance/checks.py QA-NUMBER` after the reviewed browser run, Classic, navigation, release and client checks. The included continuity suite checks all 21 cases, the ordered 33-step trace, cross-client identifiers and the reviewed captures. Its negative cases drop each step in turn and alter the run ID on each interface. After assembling the local project map, run `node blackdagger/acceptance/map.cjs` to check the walkthrough, diagram, filters, evidence links and mobile layout. Run it independently with `python3 -B blackdagger/acceptance/continuity.py QA-NUMBER`.

## Embedded GoTTY output

Build the current Classic UI and binary, then run `make -C blackdagger test-system-terminal` from the common workspace. Use a fresh `artifacts/gotty` directory. For a later capture without replacing a previous run use `node blackdagger/acceptance/system_terminal.cjs artifacts/gotty-next`. The browser checks the real local stream, a demo state transition, pause, clear, resume, denied access, reconnect, keyboard focus, mobile layout and preservation of the original workspace. It rejects requests outside the application. Capture hashes and results belong to the binary digests in each result file.

For Docker, set QA_IMAGE to the pinned, locally cached runner. Build the matching Linux management binary and supply it to both build contexts. Use `make -C blackdagger test-system-terminal-docker` to check the Compose overrides. The test creates temporary projects with no published ports or external network. It uses synthetic credentials and removes its temporary containers, volumes and image tags. The normal distribution check covers both default profiles separately.
