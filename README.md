# myjvm

A tiny, dependency-free CLI that finds the JDKs installed on your machine and switches between them with one command.

```console
$ myjvm list
  26.0.1       /opt/homebrew/opt/java/libexec/openjdk.jdk/Contents/Home
* 25           /Library/Java/JavaVirtualMachines/jdk-25.jdk/Contents/Home
  21.0.8       /Library/Java/JavaVirtualMachines/jdk-21.jdk/Contents/Home

$ myjvm use 21
Using Java 21.0.8 (/Library/Java/JavaVirtualMachines/jdk-21.jdk/Contents/Home)

$ java -version
java version "21.0.8" 2025-07-15 LTS
```

## Features

- **Auto-detection** of JDKs in the standard macOS and Linux locations, plus SDKMAN!, asdf, IntelliJ and Homebrew installs
- **One-command switching**: `myjvm use 17` sets `JAVA_HOME` and `PATH` in your current shell
- **Flexible version matching**: `21`, `21.0` or `21.0.8`; the highest match wins
- **Clean PATH**: switching removes the previous JDK instead of stacking entries
- **Safe**: version input is validated and every value emitted to your shell is single-quoted
- **No dependencies**: pure Go, standard library only; works with zsh and bash

## Installation

Requires Go 1.21+ to build, macOS or Linux to run.

```bash
go install github.com/georgeey123/myjvm/cmd/myjvm@latest
```

This puts `myjvm` in `$(go env GOPATH)/bin`. Or build from source:

```bash
git clone https://github.com/georgeey123/myjvm.git
cd myjvm
go build -o myjvm ./cmd/myjvm
```

Put the binary somewhere on your `PATH`:

```bash
# system-wide
sudo mv myjvm /usr/local/bin/

# or, without sudo
mkdir -p ~/.local/bin && mv myjvm ~/.local/bin/   # make sure ~/.local/bin is on your PATH
```

### Shell integration

A program can't change its parent shell's environment, so `myjvm use` prints `export` lines and a small shell function applies them. Add this line to `~/.zshrc` or `~/.bashrc`:

```bash
eval "$(myjvm shell-init)"
```

Reload your shell (`exec zsh` or `exec bash`) and you're done. The function finds the binary wherever it's installed and only applies output when `myjvm use` succeeds, so a typo never changes your environment.

Without the function you can still switch manually: `eval "$(myjvm use 21)"`.

## Quick start

```bash
myjvm init        # once: detect JDKs and write ~/.myjvm/config.json
myjvm list        # see what's installed (* marks the active JDK)
myjvm use 21      # switch this shell to JDK 21
myjvm doctor      # if something looks wrong
```

## Commands

| Command | Description |
|---------|-------------|
| `myjvm init` | Detect JDKs and create the config (keeps your custom roots on re-run) |
| `myjvm list` | List installed JDKs, highest version first; `*` marks the active one |
| `myjvm use [<version>]` | Switch JDK; falls back to `default_version` from the config if omitted |
| `myjvm current` | Show the active JDK and its version |
| `myjvm doctor` | Check config, roots, detected JDKs and `JAVA_HOME` |
| `myjvm roots` | List the directories being scanned and whether they contain JDKs |
| `myjvm shell-init` | Print the shell function for your rc file |
| `myjvm help` | Show usage |

### Version matching

`use` compares only the parts you give it and picks the highest matching JDK:

| You type | Matches |
|----------|---------|
| `myjvm use 17` | any `17.x.x` |
| `myjvm use 17.0` | any `17.0.x`, not `17.1.x` |
| `myjvm use 17.0.8` | exactly `17.0.8` |
| `myjvm use 8` | legacy `1.8.0_xxx` builds |

Input must match `^[0-9]+(\.[0-9]+)*$`; anything else is rejected before any scanning happens.

## Where myjvm looks for JDKs

A root can be a directory of JDKs (like `/usr/lib/jvm`) or a JDK home itself. Symlinks are followed and the same JDK reached twice is listed once. Both layouts are understood: `<jdk>/bin/java` (Linux, most downloads) and `<jdk>/Contents/Home/bin/java` (macOS `.jdk` bundles, including Homebrew's `libexec/openjdk.jdk`).

**macOS**
- `/Library/Java/JavaVirtualMachines`
- `/System/Library/Java/JavaVirtualMachines`
- `~/Library/Java/JavaVirtualMachines` (IntelliJ downloads)
- `/opt/homebrew/opt` and `/usr/local/opt` (Homebrew)

**Linux**
- `/usr/lib/jvm`, `/usr/java`, `/opt/java`, `/opt/jdk`
- `~/.jdks` (IntelliJ downloads)

**Both**
- `~/.sdkman/candidates/java`
- `~/.asdf/installs/java`

Add your own in the config. Versions are read from each JDK's `release` file, falling back to `java -version`.

## Configuration

Stored at `~/.myjvm/config.json`:

```json
{
  "jdk_roots": ["~/work/jdks"],
  "common_roots": ["/Library/Java/JavaVirtualMachines"],
  "detected_from_current": "/Library/Java/JavaVirtualMachines",
  "default_version": "21"
}
```

| Key | Purpose |
|-----|---------|
| `jdk_roots` | Your own extra root directories (`~` and `$HOME` are expanded) |
| `common_roots` | OS defaults, refreshed on every `myjvm init` |
| `detected_from_current` | Root of the JDK that was active when you ran `init` |
| `default_version` | Used by `myjvm use` with no argument |

To get a default JDK in every new terminal, set `default_version` and add this after the `eval` line in your rc file:

```bash
myjvm use >/dev/null 2>&1
```

## How it works

Child processes can't modify their parent shell, which is why tools like `nvm`, `rbenv` and `pyenv` work through shell functions. `myjvm use 21` prints:

```bash
export JAVA_HOME='/Library/Java/JavaVirtualMachines/jdk-21.jdk/Contents/Home'
export PATH='/Library/Java/JavaVirtualMachines/jdk-21.jdk/Contents/Home/bin:/usr/local/bin:/usr/bin'
```

and the `myjvm` function from `shell-init` evaluates it in your current shell. The new `PATH` is built with the previous `JAVA_HOME/bin` and every other known JDK's `bin` removed, plus empty and duplicate entries, so repeated switching stays tidy.

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Not found (no matching JDK, no JDKs installed, `doctor` found problems) |
| 2 | Config missing or unreadable (run `myjvm init`) |
| 3 | Invalid input (unknown command, bad version, unexpected arguments) |
| 10 | Internal error |

## Security

- Versions are validated against a strict regex before use.
- JDK paths and `PATH` are emitted in single quotes, so `$`, backticks, `;` and quotes in a path are never expanded or executed by `eval`. This is covered by a test that evaluates hostile paths in a real shell.
- myjvm never runs anything except the `java -version` fallback on JDKs it found in your configured roots.

## Troubleshooting

| Symptom | Fix |
|---------|-----|
| `use` prints exports but your shell doesn't change | Add `eval "$(myjvm shell-init)"` to your rc file and restart the shell |
| `No config found. Run myjvm init first.` | Run `myjvm init` |
| A JDK you installed isn't listed | Run `myjvm roots`; add its parent directory to `jdk_roots` in the config |
| `parse error near }` after editing `.zshrc` | Remove any old `myjvm()` function left over from earlier setups |
| Anything else | `myjvm doctor` |

## Development

```bash
go test ./test/...          # run all tests
go test -v ./test/...       # verbose
go vet ./... && gofmt -l .  # lint
go build -o myjvm ./cmd/myjvm
```

```
cmd/myjvm/          CLI entry point and command routing
internal/config/    config load/save, path expansion, default roots
internal/detect/    current-JDK and root detection
internal/jdk/       scanning, version detection, resolution
internal/shell/     safe export generation and the shell wrapper
internal/version/   version parsing, comparison and matching
test/               tests, kept separate from the source
```

Standard library only, with tests written alongside each change.
