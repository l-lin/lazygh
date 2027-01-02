# Architecture

`lazygh` is a Go CLI with a lazygit-style TUI for GitHub pull request work. The repo has five main parts: startup wiring, provider-neutral domain models, a `gh` adapter, a persistent cache, and the TUI shell.

## System map

```text
cmd/lazygh
  -> internal/config      load config and startup mode
  -> internal/theme       resolve and apply palette
  -> internal/githubcli   build gh-backed adapters
  -> internal/tui         run the TUI

internal/tui
  -> internal/github      provider-neutral GitHub models
  -> internal/cache       persistent SQLite cache
  -> internal/story       story-review generation
  -> internal/theme       runtime colors
  -> internal/clipboard   clipboard access
```

## Package roles

- `cmd/lazygh`: composition root. It parses startup input, loads config, builds adapters, and starts the app.
- `internal/app`: tiny wrapper around the configured runner.
- `internal/config`: config loading, defaults, keymaps, cache paths, links, story-review settings, and pull-request searches.
- `internal/theme`: palette presets and exported runtime color variables.
- `internal/github`: provider-neutral GitHub models, enums, errors, URL parsing, and shared normalization helpers.
- `internal/githubcli`: the only transport-aware GitHub adapter layer for `gh` command wiring, payload parsing, and adapter-to-domain mapping.
- `internal/cache`: SQLite persistence for pull requests, notifications, detail, diff, pull-request freshness, and search membership data.
- `internal/story`: prompt building, agent execution, and story-review parsing.
- `internal/clipboard`: clipboard interface and system implementation.
- `internal/tui`: state, rendering, async orchestration, and interaction handling.

## TUI shape

### Durable state

`internal/tui/model.go` holds the durable browser state: focus, tabs, list rows, search state, pane layout, and popup state.

Two child models now own the hot detail and review transitions:

- `detailStateModel` owns active tab, wrap width, the split diff view toggle, cursor placement, prefix and visual cleanup, viewport sync, search sync, the single optional browser commit-diff tab state, and the raw file tab list. The commit-diff tab state records the current PR identity, the selected commit OID, and the short label shown in the tab chrome. The raw file tab list (`rawFileTabsState`) records one pull-request key plus one entry per open raw file, with a per-tab load status, content, or error message. The list is the session cache and the in-flight tracker; there is no separate raw-file cache.
- `reviewSessionState` owns lifecycle summary plus file-tree selection and collapsed file or thread state.

Smaller state bags follow the same value-transition rule:

- `assigneePickerState` owns popup assignee selection plus search request/result bookkeeping.
- `actionsPopupWidgetState` owns popup-local error, confirmation, and picker-open chrome around the popup child surfaces.
- `manualRefreshStateModel` owns pending refresh targets, aggregate status-operation ownership, and completion-feedback counting.
- `scheduledPullRequestRefreshBatch` state is owned by the shell runtime and tracks tagged list/detail/diff work, cancellation tombstones, first-error aggregation, and delayed scheduler acknowledgement.
- `pullRequestListStore` owns pull-request list load generations, identity-based refresh selection support, and in-memory freshness state used to derive unread row markers.
- `statusStore` owns status-line feedback, active operation loading, retained operation success/failure, plus story-review and GH-command loading transitions.
- `overlayStateModel` owns help visibility, transient error popup lifecycle, recorded errors, and modal editor lifecycle through explicit overlay-state transitions.
- `navigationStateModel` owns review-session replacement and opened pull-request summary pinning through explicit navigation-state transitions.
- `startupStateModel` owns app-start and loading-spinner frame advancement through explicit startup-state transitions.
- `runtimeConfigState` owns keymap overrides, one nested pull-request config, and story-review config; runtime entrypoints apply it through explicit runtime-config messages or whole-state replacement helpers instead of mutating the bag inline.
- `pastedPullRequestTabState` owns clipboard-opened pull-request summaries for the dedicated pasted tab so tab rebuilds can preserve them without hijacking the normal search tabs.

### Shell

`internal/tui/program.go` defines `Program`, the shell object. It is grouped into four bundles instead of one flat bag:

- `programDeps`: injected ports and services
- `programStores`: caches, stores, and in-flight trackers
- `programViewRuntime`: promoted UI runtime state
- `programShellRuntime`: GUI, timers, async runner, refresh memoization, queued persistent-cache sync, and the pull-request refresh scheduler

`Program.Run` owns the refresh scheduler lifecycle only. The scheduler owns one global fixed-cadence schedule, schedule generations, optional timer rearming, and pending-dispatch backpressure; it owns no TUI state. A captured shell dispatcher only enqueues typed due messages through the GUI/UI-updater boundary. The timer goroutine never reads or mutates `Program` state.

The batch/status-line coordinator keeps UI-thread ownership, per-batch cancellation, aggregate manual-refresh ownership, and newest-operation protection in the shell. This keeps the composition root in one place, but it is still broader than a strict Elm shell.
Live `*gocui.Gui` capture is centralized on `captureGUI(...)`; startup, render, and post-update entrypoints reuse that seam instead of writing `program.gui` directly.

### Loop

The TUI now has explicit `Msg`, `Update`, and `Cmd` types.

1. A keybinding, popup, editor-intent callback, or async result emits a `Msg`.
2. `Update` mutates state and returns typed `Cmd` values.
   Pull-request list hydrate/load messages also normalize opened-summary insertion and durable pinning there instead of hiding it in loader helpers. Shortcut entrypoints now stop at typed request messages, so page-navigation selection, modal-open descriptors, refresh routing, transient error popup state, async popup or modal-submit completion handling, detail/build-popup motion or yank request routing, detail-fold collapse plus sync-plan derivation, link-open feedback preflight, clipboard-preflight teardown, and pending-review cache recording stay in `Update`. The top-level `update.go` router is grouped by message category, and helper files no longer re-enter `Update(program, msg)` for local follow-up work.
3. `dispatch()` executes those commands.
4. `afterStateChange()` runs workflow planning, persistent-cache shell sync, shell sync, and redraw only. Spinner ticks and command history events skip this step. The gocui layout manager draws their changes after it processes queued events.

During `Program.Run`, one background worker writes queued cache actions in order. The UI waits for writes before cache replacement, clearing, or shutdown. Scheduled list workers check disk freshness against a snapshot of the in-memory caches. They return cached content for refresh targets. The UI checks the cache revision before it uses that content. Other cache reads still run on the UI thread.

The pull-request refresh scheduler follows the same path: its timer emits `MsgScheduledPullRequestRefreshDue`, `Update` rejects stale schedule generations and turns current due messages into tagged scheduled work, and existing async commands perform GitHub I/O and return typed loaded-result messages. The scheduler acknowledgement is returned only after the tagged scheduled batch settles. Scheduled list results use successfully fetched cache versions, not seen versions, to select missing or stale content. Pasted PRs and the active review use a lightweight remote-summary probe before selecting detail/diff work. Probe retry state belongs to the shell; detail and diff retry state belongs to their cache results. Failed loads preserve successful versions and stale content, with a 30-second exponential retry delay capped at five minutes. Selected-content planning and scheduled work both honor that delay; manual refresh bypasses it. Follow-up work reserves its batch slot before the parent completes, so acknowledgement waits for all remote probes and loads. Background fetching never marks a pull request read.

Production PR reads use a mutex-protected priority queue around the async runner. Description/diff loads, scheduled list loads, and remote-summary probes share a four-worker ceiling, with at most two jobs started as background work so visible content has reserved capacity. The UI thread supplies the active PR identity; navigation promotes already-queued loads without duplicating in-flight work. Scheduled fanout submits the active description and diff before other content. Running requests are not preempted. Timers, mutations, and unrelated async work stay outside this read queue.

The optional `ProgressiveDetailQueries` capability lets the production adapter publish a base description after `gh pr view`, and diff content plus file metadata before review threads. The TUI command shell also publishes the diff before optional CODEOWNERS lookup. Worker callbacks emit typed progress messages through the same UI-thread dispatcher as final results. Progress updates only replace in-memory visible content and invalidate render documents; they preserve cursor/fold state, cached enrichment, successful versions, retry state, and in-flight/manual/scheduled ownership. Only final results settle loads and persist complete content. Enrichment failures retain the published content as stale and use the existing retry backoff. Providers without the capability keep the single-result path.

The optional `PullRequestRefreshQueries` capability reserves shared enrichment before description/diff jobs enter the read queue and releases it when each worker settles. The production adapter keeps one thread result per PR while any reserved read remains queued or running, then discards it, including failures. The first consumer loads all thread and reply pages. A detail-first load retains the combined GraphQL request; a diff-first load makes the detail query exclude threads and reuse the diff's result. Consumers receive independent normalized slices.

Inside assemblers, unified diff and file metadata load concurrently. After publishing the base description, branch comparison and build-link lookup run alongside comment/GraphQL enrichment. Each assembler joins its child reads even on failure, so requests cannot outlive refresh reservations. The four-worker ceiling still limits top-level PR jobs, not individual subprocesses inside a job.

CODEOWNERS blobs, including confirmed absence, are cached in the production detail service by repository and immutable base commit OID. Each ownership lookup probes the PR's base revision remotely, then fetches the blob at that OID only on a cache miss. Concurrent misses coalesce; failures are not cached. Completed entries are evicted when the session cache reaches 128 entries.

`DetailQueries.GetPullRequestFileContent` returns the full file content at the pull-request head. The production detail service resolves the head repository and head commit SHA through `repos/{base}/pulls/{number}`, then reads `repos/{head}/contents/{path}?ref={sha}` and decodes the base64 payload. It never falls back to the base repository or a branch name, and it does not cache the revision. A missing file or a deleted head repository maps to `ErrPullRequestFileNotAvailable`. Binary detection stays in the TUI: decoded content with a NUL byte renders a placeholder line.

For the optional browser commit-diff tab, `Update` owns open, retarget, focus, and clear decisions. `commit_diff_commands.go` owns the GitHub fetch only.

Raw file tabs follow the same split. `Update` owns target resolution, open, dedupe, focus, and clear decisions in `raw_file_actions.go`; `raw_file_commands.go` owns the `gh api` content fetch only. A raw tab belongs to one pull-request key, so another pull request hides it without deleting it, and opening a file for another pull request replaces that list. Detail close retains the tabs; review exit clears them.

Detail-pane tab identity is the `detailTabID` union: a fixed `DetailTab` value, or a raw tab identified by file path. Fixed tabs keep the historic enum values. `view.TabIndex` is the index of the active tab in the visible tab list, not the enum value.

The detail tab bar has one owner per mode. Browser mode builds `visibleDetailTabs()`; review and story-review modes build `reviewVisibleDetailTabs()`, which always starts with a `Changes` tab and appends the raw tabs of the review pull request. `configureDetailView` reads the program directly for the review tab bar instead of projecting it through `ScreenState`, because review screen state is rebuilt on every document build.

`dispatchRuntimeMessage(...)` is the explicit shell bridge for runtime entrypoints that need `Update` plus `afterStateChange()`. `executeRuntimeMessage(...)` is the low-level shell bridge for command/runtime re-entry that should apply a message without another post-update pass. `dispatchAsyncMessage()` still hops worker results back onto the UI thread.

## Read side and render side

The read side is much cleaner than it used to be.

- `ScreenState` describes logical browser, review, and story-review state.
- `ScreenLayout` turns that state plus terminal size into frames.
- `screenComposition` binds frames to renderers.
- `render_pipeline_adapter.go` builds the snapshot inputs and renderer catalog from `Program`; `render_pipeline.go` stays on snapshot-driven frame planning, composition, and shell-only application.
- `applyScreenComposition()` applies the result to `gocui`.

PR Markdown records Mermaid requests in the session image store. After image placement, the shell starts one local render command at a time. The worker uses a copy of the source and theme colors. The completion message updates the bounded image cache and restores the reading position. Remote image downloads use a separate workflow.

The render layer is mostly read-only now. Expensive document building and cache mutation live outside the render entrypoints. Detail and build-popup cursor or search clamping now runs through the explicit pre-render shell-sync seam `syncViewShellState(...)`, while `prepareViewRenderState(...)` stays read-only.

`detailReadModel` now handles three detail surfaces. The normal `Changes` tab reads the pull-request diff cache. The optional commit-diff tab reads its own commit-diff cache, renders through the same review-diff document pipeline, and stays read-only. An active raw file tab wins over both, and over an active review diff, and renders plain file content or a loading, error, or binary placeholder line through the same document pipeline.

`refreshViews()` uses a short-lived read cache for presenters, popup actions, the keybinding catalog, and review-session read models. Layout stores formatted pane footers and status key hints in their frames. Renderers use that text without formatting it again.

`keybindingRuntimeState` keeps one catalog of resolved actions, labels, and base binding specifications per program. The program rebuilds it when `keybindingContext` changes or the user applies keymap overrides. `registeredKeybindingSpecs()` adds temporary motion and visual-mode bindings separately. Shell sync reuses the last successful registration for the same GUI, catalog, and temporary bindings. Pending character motions still require a fingerprint because the current line supplies Unicode targets.
Actions-popup filtered matches are derived from current popup state during update or read-side projections instead of being repaired in the post-update shell hook.

The main read-only projection seams are:

- `footerPresenter`
- `helpPresenter`
- `actionsPopupPresenter`
- `searchViewPresenter`
- `statusLinePresenter`
- `reviewSessionReadModel`
- `detailReadModel`
- `browserDetailReadModel`
- `detailImageSourceReadModel`
- `detailCursorReadModel`
- `review_session_selectors.go`
- `detail_cursor_selectors.go`

Those snapshots keep footer, help, popup, title, view-0 detail identity or document selection, browser overview or conversation section planning, detail-image source derivation, and hot review/story cursor selection off the full `*Program` bag.

## Command surfaces

Shell work now lives behind explicit command files.

- `workflow_session_commands.go`: connected-user load
- `workflow_pull_request_list_commands.go`: pull-request list load, reload, scheduled refresh, cache hydration, and generation-tagged async results
- `pull_request_refresh_scheduler.go`: shell-only global fixed-cadence scheduling, timer lifecycle, and schedule-generation backpressure
- `pull_request_refresh_probe.go`: scheduled remote-summary probes and typed results for pasted PRs and the active review
- `workflow_pull_request_detail_commands.go`: pull-request detail and diff load, cache hydration, and diff team-owner enrichment
- `commit_diff_commands.go`: single-commit diff load for the optional browser commit-diff tab
- `raw_file_commands.go`: raw file content load for the optional raw file tabs
- `workflow_notification_commands.go`: notifications plus issue and release detail loads
- `workflow_detail_image_commands.go`: markdown HTML, GitHub auth-token lookup for private image fetches, and detail-image loads
- `cmd_actions_popup_async_requests.go`: actions-popup async transport
- `cmd_modal_editor_submit_requests.go`: modal submit transport
- `cmd_popup_feature_request_requests.go`: popup feature transport
- `cmd_interaction_*.go`: split interaction command surfaces by domain — browser/clipboard I/O, navigation/viewport work, detail-search follow-up, link and clipboard preparation, modal-editor execution, build-run loading, and forced refresh execution
- `cache_config_runtime.go`: synchronous cache open/close reconfiguration runtime for startup and config reload entrypoints
- `cmd_transient_error_popup.go`: transient error popup expiry scheduling
- `cmd_detail_fold.go`: detail fold and inline-thread live-view lookup
- `cmd_detail_motion.go`: detail/build-popup motion, repeat-search, and pending-yank live-view sync
- `assignee_picker_search_cmd.go`: assignee search transport

These command files still live in `internal/tui`, but they now build focused runtime bundles at the `Cmd.execute(...)` boundary instead of passing the full shell bag deep into helpers.

Production wraps one shared `githubcli.Runner` and passes it to every `gh` adapter. The executor reports paired, display-safe `github.CommandActivity` events with unique execution IDs, monotonic start/end times, and process exit outcomes. Refresh command shells independently report description, diff, remote-probe, and list job timings, including queue wait and submission-time ownership (interactive, manual, background, or scheduled batch ID).

Queue wait runs from submission to worker entry; job execution excludes it. Workers capture ownership before queueing and never infer it from concurrent mutable state. These job records do not attribute individual subprocesses to refreshes.

`MsgCommandActivity` reduces both streams on the UI thread into the same 100-entry, session-only history; completion updates its existing row, and late starts cannot overwrite completion. The history popup remains a read-only snapshot. Payloads and error text are excluded.

`internal/tui/pull_request_browser.go` remains a status-command formatter, not the history collection point.

## Workflow planning

`plannedWorkflow()` is the main post-update planner.

- `workflow_plan_selectors.go` reads live state and cache state.
- `workflow_plans.go` derives pure workflow plans.
- `workflow_stores.go` tracks in-flight and invalidation state.

The planner no longer flips store flags inline while deciding commands. Load starts and cache hydration now land through typed messages. The large workflow stores now follow the same helper rule: `pullRequestListStore`, `detailStore`, and `reviewStore` mutate through copy-on-write store helpers plus whole-store adapters instead of direct map writes in update files. `reviewStore` now keeps pull-request diff workflow state separate from the optional commit-diff cache and its in-flight load tracking. The remaining coordinators, `imageLoadCoordinator` and `optimisticMutationCoordinator`, now expose focused helper methods instead of direct field writes.

## Boundaries that matter

- GitHub shelling belongs in `internal/githubcli`.
- Provider-neutral models and shared GitHub normalization rules belong in `internal/github`.
- Palette values belong in `internal/theme`.
- Rendering belongs in `internal/tui`.
- Detail view `0` is read-only.
- Direct GitHub port calls in `internal/tui` are confined to explicit command or loading files such as `workflow_pull_request_list_commands.go`, `workflow_pull_request_detail_commands.go`, `commit_diff_commands.go`, `workflow_notification_commands.go`, `notification_loading.go`, and `notification_detail_loader.go`.

## Start here

If you need to rebuild the mental model fast, read these files in order:

- `cmd/lazygh/main.go`
- `internal/tui/program.go`
- `internal/tui/model.go`
- `internal/tui/update.go`
- `internal/tui/render_pipeline.go`
- `internal/tui/screen_state.go`
- `internal/tui/deps.go`
- `internal/tui/workflow_plans.go`
- `internal/tui/cmd_interaction_navigation.go`
- `internal/tui/cmd_interaction_link_clipboard.go`
- `internal/github/doc.go`
- `internal/githubcli/doc.go`
