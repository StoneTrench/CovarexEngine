# CovarexEngine

This previously was a game, but the game and the engine has been split into two repositories.

## Wiki

There is now a generated [github wiki](https://github.com/StoneTrench/CovarexEngine/wiki) made with [gomarkdoc](https://github.com/princjef/gomarkdoc).

## AI disclaimer

This project is 100% human-slop, any bug or mistake is entirely anthropogenic.

## Planned features

- [ ] Custom rendering pipeline
- [ ] Runtime texture/image generation
- [ ] Networking

## Usage

If you include this repository as a submodule, make sure to run the git command below, to initialize every submodule recursively:

```sh
$ git submodule update --init --recursive
```

How to get started:

```go
package main

import (
	"log/slog"

	"github.com/StoneTrench/CovarexEngine/engine/core/log"
	"github.com/StoneTrench/CovarexEngine/engine/platform"
	"github.com/StoneTrench/CovarexEngine/engine/platform/wfs"
)

func main() {
	// Create a safe wrapper for the filesystem, using the wfs library.
	fsys, err := wfs.NewOSFS(".")
	if err != nil {
		panic(err)
	}

	// Archive the old log file and create a new one. This creates a new slog logger.
	logger, err := log.NewLogger(fsys, "logs", "latest.log")
	if err != nil {
		panic(err)
	}

	// This sets it as the global default.
	slog.SetDefault(logger)

	// Print the name of the application.
	logger.Info(platform.GetApplicationLabel())
}

```

To build a project, run:

```sh
go run github.com/StoneTrench/CovarexEngine/cli/build
```

For a release build, use the flags:

```sh
go run github.com/StoneTrench/CovarexEngine/cli/build --os linux --arch amd64 --release
```

Flags: `--os`, `--arch`, `--name`, `--out`, `--dist`, `--release`.
Output: `_out/`.
Release tarballs: `_dist/`.

### ABI Bindings

For more details you can look at the dedicated [documentation](./cli/gen/README.md).

```sh
go run github.com/StoneTrench/CovarexEngine/cli/gen -l go -s bindings/env.abi -o bindings/
```

Generates `bindings/go/{host,guest}/` from `bindings/env.abi`.