---
index: 3
title: "Import maps"
---

LeapKit's `importmap` tool (`go.leapkit.dev/tools/importmap`) lets you manage JavaScript dependencies using native browser import maps — no Node.js runtime or JS bundler required. It downloads modules from npm/CDNs into your project and maintains `importmap.json`, which `assets.Manager.ImportMap()` fingerprints automatically.

## Installation

Add `importmap` to your project's `go.mod` tools:

```sh
go get -tool go.leapkit.dev/tools/importmap@latest
```

## Commands

### Pinning Modules

Download one or more external modules and add them to `importmap.json`:

```sh
go tool importmap pin <module_name>[@<version>] [module_name[@<version>] ...]
```

By default, `importmap.json` is written to `./internal/system/assets/importmap.json` and vendored JavaScript files are downloaded into `./internal/system/assets/vendor/`:

```text
internal/system/assets/
├── application.js
├── importmap.json
└── vendor/
    ├── module_1@1.0.0.js
    └── module_2@1.0.0.js
```

```json
{
  "imports": {
    "application": "application.js",
    "module_1": "vendor/module_1@1.0.0.js",
    "module_2": "vendor/module_2@1.0.0.js"
  }
}
```

### Unpinning Modules

Remove modules from `importmap.json` and delete their vendored files:

```sh
go tool importmap unpin <module_name> [module_name ...]
```

### Updating Modules

Update all pinned modules to their latest versions (or re-run `pin` with an explicit version):

```sh
go tool importmap update
go tool importmap pin <module_name>@<version>
```

### Re-downloading Modules (`pristine`)

Re-download all packages listed in `importmap.json` from scratch:

```sh
go tool importmap pristine
```

### Listing Pinned Modules

View pinned packages in human-readable or JSON format:

```sh
go tool importmap packages
go tool importmap json
```

### Checking for Outdated Modules

```sh
go tool importmap outdated
```

### Auditing for Vulnerabilities

```sh
go tool importmap audit
```
