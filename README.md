# myjvm

A Go CLI tool that detects and switches between locally installed Java JDK versions on macOS and Linux.

## Features

- **Auto-detection**: Finds JDKs installed in standard locations
- **Version switching**: Seamlessly switch between JDK versions with `myjvm use 17`
- **Multiple JDK support**: Handles both macOS (.jdk bundles) and Linux installations
- **No dependencies**: Pure Go, standard library only

## Installation

### 1. Build the binary

```bash
git clone https://github.com/yourusername/myjvm.git
cd myjvm
go build -o myjvm ./cmd/myjvm
```

### 2. Install to your PATH

**Option A: /usr/local/bin (recommended)**
```bash
sudo mv myjvm /usr/local/bin/
```

**Option B: ~/bin**
```bash
mkdir -p ~/bin
mv myjvm ~/bin/
# Add to PATH if not already there (add to ~/.zshrc or ~/.bashrc)
export PATH="$HOME/bin:$PATH"
```

### 3. Add shell wrapper

Add this to your `~/.zshrc` or `~/.bashrc`:

```bash
myjvm() {
  local cmd="$1"
  
  if [[ "$cmd" == "use" ]]; then
    # Deduplicate PATH and strip all JDK paths
    local new_path=""
    local -A seen
    local -a parts
    parts=(${(s/:/)PATH})
    for p in "${parts[@]}"; do
      # Skip empty, already-seen, or JDK paths (macOS and Linux)
      if [[ -z "$p" ]] || (( ${+seen[$p]} )) || \
         [[ "$p" == *"/JavaVirtualMachines/"* ]] || \
         [[ "$p" == *"/jvm/"* ]] || \
         [[ "$p" == *"/jdk"*"/bin" ]]; then
        continue
      fi
      seen[$p]=1
      new_path="${new_path}:${p}"
    done
    export PATH="${new_path#:}"
    
    # Run myjvm and apply its output
    eval "$(/usr/local/bin/myjvm "$@")"
  else
    /usr/local/bin/myjvm "$@"
  fi
}
```

Then reload your shell:
```bash
source ~/.zshrc   # or source ~/.bashrc
```

## Quick Start

```bash
# Initialize (run once)
myjvm init

# List available JDKs
myjvm list

# Switch JDK version - just works!
myjvm use 21
```

That's it! The shell wrapper handles the `eval` automatically.

## Commands

| Command | Description |
|---------|-------------|
| `myjvm init` | Initialize configuration and detect current JDK |
| `myjvm list` | List all installed JDKs with versions |
| `myjvm use <version>` | Switch to specified JDK version |
| `myjvm current` | Show the current JDK path |
| `myjvm doctor` | Check configuration health |
| `myjvm roots` | List configured JDK root directories |

## Version Matching

The `use` command supports flexible version matching:

- **Exact**: `myjvm use 17.0.8` matches `17.0.8`
- **Major.minor**: `myjvm use 17.0` matches `17.0.x`
- **Major**: `myjvm use 17` matches `17.x.x` (selects highest patch)

## Configuration

Config stored at: `~/.myjvm/config.json`

```json
{
  "jdk_roots": ["/custom/jdk/path"],
  "common_roots": ["/Library/Java/JavaVirtualMachines"],
  "detected_from_current": "/Library/.../jdk-17.jdk/Contents/Home",
  "default_version": "17"
}
```

### Default JDK Roots

**macOS:**
- `/Library/Java/JavaVirtualMachines`
- `/System/Library/Java/JavaVirtualMachines`
- `/usr/local/opt/openjdk`

**Linux:**
- `/usr/lib/jvm`
- `/usr/java`
- `/opt/java`
- `/opt/jdk`

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | JDK not found |
| 2 | Config missing |
| 3 | Invalid input |
| 10 | Internal error |

## Security

- Version input is validated against a strict regex (`^[0-9]+(\.[0-9]+)*$`)
- JDK paths are quoted using Go's `%q` format to prevent shell injection
- No arbitrary command execution

## How It Works

The shell wrapper function is required because:

1. When you run a command, its output goes to stdout but doesn't affect the parent shell's environment
2. The exports only exist in that subcommand's process
3. `eval` runs the output as shell code in the current shell

The wrapper handles this automatically:
```bash
myjvm() {
  eval "$(myjvm "$@")"
}
```

This pattern is used by `nvm`, `rbenv`, `pyenv`, and other version managers.

## Development

```bash
# Run tests
go test ./test/...

# Run specific test
go test -run TestResolve ./test/jdk

# Build
go build -o myjvm ./cmd/myjvm

# Lint
go vet ./...
```