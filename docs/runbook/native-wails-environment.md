# Native Wails development environment

## One-time bootstrap

PenguinSpace uses Go `1.26.1`, Bun `1.3.13`, and a project-local Wails CLI `v3.0.0-beta.6`. The CLI is deliberately installed under ignored `.tools/bin` so it cannot overwrite the global Wails installation used by another repository.

From the repository root, run once after cloning:

```powershell
$env:GOBIN = Join-Path (Get-Location) '.tools\bin'
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.6
Remove-Item Env:GOBIN
```

The `Taskfile.yml` then verifies the exact Go, Bun, and embedded Wails module version before it runs any task:

```powershell
.\.tools\bin\wails3.exe task toolchain:check
```

## Daily workflow

```powershell
.\.tools\bin\wails3.exe task dev
.\.tools\bin\wails3.exe task verify
.\.tools\bin\wails3.exe task windows:portable
```

Development runs Vite only on `127.0.0.1:9246`, regenerates bindings, builds `build/dev/penguinspace-dev.exe`, and launches it through Wails/WebView2. `verify` performs frozen Bun installation, binding generation, Vue type-check/build, gofmt, vet, all Go tests including Windows-tagged tests, and a production candidate build.

`windows:portable` reads the semantic version from `build/config.yml`, writes `out/penguinspace-v<version>.exe`, and rejects an existing destination. Keep `frontend/package.json` aligned to the same version. Do not create or overwrite an unversioned `out/penguinspace.exe`.

## Removed workflow

Dockerfiles, Compose configuration, and script wrappers were removed as part of Side phase H. PenguinSpace's product-level Docker awareness and cleanup boundaries remain part of the application; only Docker as the contributor build/development environment was removed. No Docker/Rancher user data was deleted by this change.
