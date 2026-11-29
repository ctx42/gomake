## v0.32.1 (Sun, 29 Nov 2026 14:50:30 UTC)
- test(clitest): turn off Go telemetry in the test environment.
- chore: add CLAUDE.md pointing to AGENTS.md.
- fix(parser): skip targets with no import path in goImports.
- fix(cli): compile makefiles as package main beside another package.

## v0.32.0 (Tue, 24 Nov 2026 14:38:22 UTC)
- docs(agents): document inlined runtime and test gotchas.
- docs(agents): record lint config and pkg/gomake API policy.
- refactor(cli): remove unused copied slice from prepare.
- test: run gomake tests in a fixed environment.
- feat(cli): add --user-config and GOMAKE_USER_CONFIG.
- fix(cli): name the source file in settings errors.
- chore(deps): update dependencies.

## v0.31.6 (Fri, 23 Oct 2026 20:08:23 UTC)
- fix(cli): keep machine paths out of the --src and --wd help.

## v0.31.5 (Sun, 18 Oct 2026 08:24:21 UTC)
- ci: set C42_CC_RUN_ID in the workflow environment.
- chore(deps): update dependencies.

## v0.31.4 (Sat, 17 Oct 2026 18:57:41 UTC)
- test(mkf): wait for abandoned target to restore the cwd.

## v0.31.3 (Sat, 17 Oct 2026 16:18:23 UTC)
- refactor(cli): add ImportEntry.PkgPath.
- fix(cli): drop import version suffix before generating targets.

## v0.31.2 (Sat, 17 Oct 2026 10:19:49 UTC)
- refactor(cli): export AbsolutizeGoModReplaces.
- fix(install): keep the clone version for installs with targets.

## v0.31.1 (Thu, 15 Oct 2026 14:58:29 UTC)
- build(deps): bump golang.org/x/mod to v0.42.0.

## v0.31.0 (Sun, 11 Oct 2026 12:49:47 UTC)

## v0.30.3 (Sat, 10 Oct 2026 19:45:23 UTC)
- refactor(cli): drop hardcoded xflag fallback version.
- fix(parser): read project dir from ring metadata.

## v0.30.2 (Sat, 10 Oct 2026 19:26:29 UTC)
- build(deps): update 4 ctx42 dependencies.

## v0.30.1 (Fri, 09 Oct 2026 18:32:05 UTC)
- build(deps): bump github.com/ctx42/xdef to v0.9.1.
- build(deps): bump github.com/ctx42/testkit to v0.16.0.

## v0.30.0 (Fri, 09 Oct 2026 15:05:17 UTC)
- feat(install): accept --targets more than once.
- docs(agents): require docs site updates and protect release files.
- docs: describe repeatable --targets.

## v0.29.0 (Thu, 08 Oct 2026 12:55:22 UTC)
- build(deps): bump golang.org/x/mod to v0.41.0.

## v0.28.0 (Mon, 05 Oct 2026 16:58:14 UTC)
- fix(gomake): harden config, env, file, and reader helpers.
- fix: wrap errors with %w.
- refactor(version): rename Version to Line.
- fix(parser): fix target discovery and go list caching.
- fix(mkf): harden target lookup, help, timeout, and ring checks.
- fix(cli): fix binary cache keys, module edits, and interrupts.
- fix(install): validate input and keep the caller's tree intact.
- fix(osarch): guard the dist list and go.mod parsing.
- fix(builtin): validate generator input and write files safely.
- fix(clitest,builtintest): fix test helper edge cases.
- test: assert the cause and output of each error path.
- docs: complete and correct godoc.
- test: restructure tests around Given, When, and Then.
- refactor: return command errors and accept nil targets.
- test: cover missed error returns.
- style: tidy names, line length, and constant groups.
- deps: update ring to v0.8.0 and xflag to v0.11.0.
- fix: stop package loads when the context ends.
- style: tidy tests and drop redundant code.
- refactor: drop context from source analysis and go edits.
- fix: let gomake die on a signal and simplify internals.
- fix: put the generated-code header above the package clause.
- refactor: parse go.mod and go.work with x/mod/modfile.
- fix(gomake)!: fix ReadChar, config paths, env, and exit codes.
- fix(mkf)!: fix exit codes, signal handling, and option order.
- fix(install): fix workspace, environment, and error handling.
- fix(cli): fix cache keying, config errors, and generated main.
- fix(parser)!: fix import resolution, namespaces, and Default.
- fix(builtin): fix generated import paths and file writes.
- fix(clitest,builtintest): fix test helper failures.
- fix(osarch): run the version generator on any toolchain.
- docs(version): state what the version must encode for the cache.
- style: tidy code, godoc, and tests.
- docs: describe signal exits, cache key inputs, and skipped targets.
- ci(docs): deploy GitHub Pages only on version tags.

## v0.27.1 (Thu, 24 Sep 2026 11:46:05 UTC)
- build(deps): bump testkit to v0.15.0.

## v0.27.0 (Mon, 21 Sep 2026 14:30:33 UTC)
- refactor(version)!: adopt xdef v0.9.0 names, drop CCID.
- refactor(version)!: report the toolchain's version.

## v0.26.1 (Sun, 19 Jul 2026 19:57:33 UTC)
- fix(cli): expand leading ~ in --targets path.

## v0.26.0 (Thu, 16 Jul 2026 11:54:31 UTC)
- fix(cli): pass target name to HelpUsage.
- fix(cli): widen makefile binary cache key.
- fix: deliver GOMAKE_VERSION and PROJECT_DIR via env.
- fix(gomake): treat any ExitError as HasRun.
- fix(mkf): ignore deadline after target result.
- fix(mkf): surface cwd restore errors and cover SIGTERM.
- fix(cli): run PreRuns for builtins and MkdirAll tmp.
- fix(cli): read GOMAKE_INSTALL_PATH from ring env.
- fix(parser): harden import resolve, signatures, and cache.
- fix(gomake): tighten GetCfgDefault, env split, and ReadLine.
- fix(install): surface download stdout and restore errors.
- fix(builtin): clone Targets and PreRuns slices.
- fix(cli): cancel HTTP targets.yaml fetch via context.
- fix(version): sanitize ldflag values with both quote types.
- fix(clitest): top-level makefiles and fatal goCache.
- fix(parser): treat empty file list as empty AST.
- fix(cli): hash workspace and replace trees in cache key.
- fix(cli): surface ErrNoGoMod when a target is named.
- fix(cli): use exit 129 for --bin compile failures.
- fix(cli): absolutize all relative go.work use paths.
- fix(cli): locate go.work via walk and GOWORK.
- fix(parser): alias imports when package names collide.
- fix(gomake): deep-copy GetCfg any map and slice values.
- fix(mkf): reject negative --timeout values.
- fix(mkf): prefer finished target over cancel race.
- fix(gomake): decode config numbers with json.Number.
- fix(cli): strip gomake build tags from CRLF sources.
- fix(install): trim whitespace-only --targets values.
- fix(parser): use meta build tag in importDir.
- fix(builtintest): clone PreRuns slice on return.
- test(install): clear process PATH for go LookPath case.
- fix(osarch): parse prerelease minors in majorMinor.
- docs(gomake): fix target signature in package README.
- fix(cli): map only missing makefile.go to errNoMakefile.
- fix(mkf): correct ExitCodeCompile godoc and done channel.
- docs(gomake): mention target config in package godoc.
- test(version): assert PopulateVersion build date from clock.
- fix(cli): pin GOWORK so editGoWork cannot touch the user file.
- fix(parser): unique import aliases and method receiver vars.
- fix(cli): pin GOWORK for compile and align binary cache.
- fix(mkf): keep 128+n exit when signal races cooperative cancel.
- fix(gomake): reject JSON null for typed GetCfg.
- fix(parser): MarkDefault sets only the first matching DefRef.
- fix(parser): write go list cache with rename.
- fix(install): isolate GOWORK and restore created snapshot paths.
- fix(cli): harden workspace discovery and go.work cache trees.
- fix(parser): resolve Default import aliases and reserve names.
- fix(gomake): map signal-killed processes to 128+n exit codes.
- fix(install): treat HTTP targets schemes case-insensitively.
- fix(version): quote ldflags that contain newlines.
- fix(clitest): CRLF tag strip and fatal findMakefiles errors.
- fix(cli): wire ring Stdin into makefile subprocess.
- fix(parser): reserve targets and tgt import aliases.
- fix(gomake): keep UseNumber when GetCfg decodes composites.
- fix(cli): use unique temps when storing binary cache.
- fix(parser): include GOFLAGS in list cache and unique temps.
- fix(cli): accept HTTP targets URLs case-insensitively.
- fix(parser): soft-skip empty gomake:import packages.
- fix(parser): apply GOFLAGS -tags in importDir.
- fix(cli): surface makefile Stat errors and compile cancel codes.
- fix(cli): check user-level targets tree in --check-config.
- fix(parser): accept spaced // gomake:ns_root comments.
- fix(builtin): clone PreRuns at construction time.
- fix(clitest): stop after Fatal on makefile read/write and goCache.
- fix(gomake): surface non-NotExist Stat errors in Root.
- fix(gomake): accept json.RawMessage in TargetConfig.
- docs(gomake): clarify PathExists/FileExists/DirExists Stat errors.
- fix(parser): strip * from pointer method receivers.
- fix(parser): reject list-cache hits with wrong ImpSpec.
- fix(parser): hash active go.work content in list cache.
- fix(install): resolve devel source from module Root.
- fix(cli): include toolchain env in binary cache key.
- fix(cli): reject negative timeout from flags and yaml.
- fix(cli): skip project yaml load for --version.
- fix(cli): drop dead flag.ErrHelp check after Execute.
- fix(mkf): wrap restore-cwd error with %w.
- fix(cli): absolutize local go.mod/go.work replaces.
- fix(cli): strip compound //go:build lines that mention gomake.
- fix(cli): list/help only analyze valid makefile names.
- docs(cli): align goEditErr comment with %w wrap.
- fix(cli): drop all go.work uses before re-adding.
- docs: align cache, config, and agent notes with runtime.

## v0.25.0 (Thu, 16 Jul 2026 07:48:12 UTC)
- docs: document installing from a local clone.

## v0.24.0 (Wed, 15 Jul 2026 20:01:44 UTC)
- fix(install): resolve external targets against the build tree.

## v0.23.0 (Tue, 14 Jul 2026 10:38:19 UTC)
- feat(install): report empty --targets= instead of proceeding silently.
- refactor(install): detect empty --targets= via xflag WasSet.

## v0.22.0 (Sun, 12 Jul 2026 19:29:08 UTC)
- feat(install): resolve local --targets modules via a Go workspace.
- test(clitest): isolate user config in TestEnv.
- docs: remove dev/ maintainer notes.
- docs: document local target development via workspace.

## v0.21.0 (Sun, 12 Jul 2026 12:44:40 UTC)
- build(deps): bump xdef to v0.5.0 and testkit to v0.8.0.
- refactor(cli): split concatenated WriteString calls.

## v0.20.1 (Fri, 10 Jul 2026 20:26:03 UTC)
- fix(builtin): honor namespace for external target imports.

## v0.20.0 (Fri, 10 Jul 2026 19:29:09 UTC)
- feat(config): accept a []byte config block in TargetConfig.

## v0.19.0 (Fri, 10 Jul 2026 14:30:22 UTC)
- docs(config): document target config internals and fix template.
- feat(config)!: add typed path-based config value access.
- docs(dev): fix table formatting and align columns in markdown files.

## v0.18.0 (Thu, 09 Jul 2026 20:51:42 UTC)
- feat(config)!: nest gomake.yaml targets by import path and name.

## v0.17.0 (Thu, 09 Jul 2026 15:06:45 UTC)
- fix(cli): print error when tmp dir cannot be prepared.
- refactor(version): source placeholders and var names from xdef.

## v0.16.0 (Wed, 08 Jul 2026 14:37:40 UTC)
- feat(docs): add favicons, social preview image, and meta.
- docs: update TASKS.md with stdout/stderr check and GitHub vulnerability toggle steps.
- docs: update TASKS.md with stdout/stderr check and GitHub vulnerability toggle steps.
- feat(cli): prefix command errors with "gomake:".
- docs: add terminal-output inventory and error-sink task.

## v0.15.0 (Tue, 07 Jul 2026 21:23:05 UTC)
- chore: initial empty commit.
- feat: initial public release.
- test: make cli progress output deterministic.
- docs: fix Hugo config for v0.128+ (paginate -> pagination.pageSize).
- ci: bump deprecated docs workflow actions to Node 24 majors.
- ci: bump remaining docs Pages actions to Node 24 majors.
- docs: add CNAME for gomake.ctx42.com custom domain.

