# RSTS — Claude Code Reference

RSTS/E V7.2 emulator for a PDP-11/70. Written in Go. The system portrayed is RSTS/E V7.2 on a PDP-11/70 — this does not change. Versioned as `V7.2-N` (update level after the dash), following DEC's own numbering scheme.

## Build

```bash
./build.sh          # builds to bin/
```

## Version

Current: see `CHANGELOG.txt` (newest first). The emulator identifies itself via `SYS(CHR$(1))` and the login banner.

## Key files

| File | Purpose |
|------|---------|
| `shell.go` | Main CLI/keyboard dispatcher (~3700 lines); all HELP text |
| `interp.go` | BASIC-PLUS interpreter (RUN, GOSUB, FOR, etc.) |
| `parser.go` | BASIC-PLUS parser / tokeniser |
| `pcode_compile.go` / `pcode_vm.go` | Bytecode compiler + virtual machine |
| `pascal.go` / `pascal_*.go` | Pascal compiler, type-checker, evaluator, PVM (6 files) |
| `cusp.go` | Library CUSP registration and dispatch |
| `cref.go` | COMPILE/CREF cross-reference listing |
| `rts.go` | SWITCH RSX / MCR prompt |
| `accounts.go` | Account management |
| `ccl.go` | CCL (Command Control Language) |
| `chardev.go` / `chario.go` | Character device / I/O |
| `config.go` / `config.toml` | Configuration |
| `filesystem.go` | Disk filesystem (packs, file I/O) |
| `jobs.go` | SYSTAT job listing; `/P` privileged filter |
| `system.go` | System struct; KB/job slot assignment (console → KB0:) |
| `please.go` | PLEASE operator message queue |
| `plus.go` / `using.go` | PRINT USING execution + formatting |
| `renum.go` | RESEQUENCE |
| `edit.go` | EDIT screen editor |
| `magtape.go` | Magtape support |
| `seeds.go` / `samples.go` | Disk seeding, demo/sample data |
| `console_unix.go` | Unix console driver |
| `cmd/` | Command entrypoints |
| `bin/` | Built binaries |
| `cusps/*.BAS` | Library CUSPs (PIP, SYSTAT, SORT, RUNOFF, …) |
| `samples/` | Guest/demo/library seed files |
| `CHANGELOG.txt` | Release history |

## Tests

```bash
go test ./...
```

28 test files. The DECUS corpus suite (`decus_corpus_test.go`, `run_corpus_test.go`) and Pascal PAT suite (`pascal_iso_corpus_test.go`) are slow — use `-timeout 600s`. Key files:

| Test file | Coverage |
|-----------|---------|
| `basic_test.go` | Core BASIC-PLUS language features |
| `v7feat_test.go` | ~40 RSTS/E V7 specific features |
| `v7realism_test.go` | Shell realism: SYSTAT, SWITCH RSX, PLEASE, SORT, RUNOFF, CREF |
| `cusp_match_test.go` | CUSP output matches Go built-in fallback |
| `pascal_test.go` | Pascal compiler/runtime (~54 tests) |
| `plus_test.go` | PRINT USING formatting (~35 tests) |
| `edit_test.go` | EDIT screen editor (~40 tests) |
| `compile_test.go` | COMPILE privilege and .BAC handling |
| `seed_test.go` | Disk seeding and account initialisation |
| `chardev_test.go` | Character device I/O |
