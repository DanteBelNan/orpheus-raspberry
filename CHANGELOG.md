# Changelog — Orpheus Raspberry

## [Unreleased]

### Added

#### `api/client.go` — `GetAuth()`
- Nuevo tipo `AuthResponse` con `AccessToken`, `DeviceName`, `ExpiresAt`
- `GetAuth()` en interfaz `APIClient` y en `Client`: `GET /devices/auth?device_id=...` con `X-Device-Key`
- 4 tests: éxito con validación de campos, 404, 502, error de red

#### `boot.go` + `boot_test.go`
- Interfaz `spotifydController` — permite mockear `SpotifydManager` en tests
- `getAuthWithRetry(ctx, client, retryAfter)` — retry configurable, retorna en cancelación de context
- `watchSpotifyd(ctx, client, mgr)` — monitorea crashes de spotifyd, reinicia con token fresco
- 7 tests cubriendo éxito, reintentos, cancelación de context, restart y fallo de auth en restart

#### `spotifyd.go` + `spotifyd_test.go`
- `SpotifydManager` — gestiona el proceso `spotifyd` como subprocess
- `Start(token, deviceName)` — lanza `spotifyd --no-daemon --token ... --device-name ...`
- `Stop()` — mata el proceso
- `IsAlive()` — verifica si el proceso sigue corriendo vía `Signal(0)`
- `Wait()` — bloquea hasta que el proceso termina (usado por el monitor de crashes)
- 6 tests cubriendo estados nil, proceso vivo, stop y wait

### Changed

#### Build tags migrados de `!linux` a `dev`
- `rfid/httpsim.go` y `rfid/httpsim_test.go` — `!linux` → `dev`
- `gpio/noop.go` y `gpio/gpio_test.go` — tag `dev` agregado
- Permite compilar para Ubuntu container y Pi ambos con `GOOS=linux`
- Compilar con `-tags dev` para dev, sin tag para Pi

#### `api/client.go` — dead code eliminado
- Removidos los checks de error de `json.Marshal` en `Heartbeat()` y `Play()` — structs con solo strings nunca fallan al serializar

#### `main.go` — boot sequence integrado
- `getAuthWithRetry()` al arranque con retry de 5s
- Inicio de `SpotifydManager` con token y device name
- `Heartbeat()` tras espera de registro de spotifyd
- Goroutine de monitoring de crashes via `watchSpotifyd()`

#### `handler_test.go`
- `mockAPIClient` actualizado con `GetAuth()` para satisfacer la interfaz extendida

### Cobertura
- Global: **78.6%** — api: 93.6%, audio: 100%, gpio: 100%, rfid: 91.1%

### Added

#### Scaffold
- `go.mod` — módulo `github.com/DanteBelNan/orpheus-raspberry`
- Estructura de paquetes: `rfid/`, `display/`, `audio/`, `api/`, `gpio/`, `input/`, `volume/`, `sounds/`
- `config.json`, `.gitignore`, `DEVELOPMENT.md`

#### `config.go` + `config_test.go`
- `NewConfig(io.Reader)`, `NewConfigFromFile(path)`, `(*Config).Validate()`
- 5 tests: config válida, JSON inválido, `device_id` faltante, `api_base_url` faltante, archivo no encontrado

#### `main.go`
- `var deviceAPIKey string` — inyectado en compilación vía `-ldflags`
- Boot: config → context → componentes → `rfid.Run` → GPIO → signal handler

#### `handler.go` + `handler_test.go`
- `TagHandler` con `APIClient` y `AudioPlayer` inyectados
- `Handle(tagID)`: 200 → sin sonido, 201 → chime, 202 → pending, error → error sound
- 4 tests con mocks de `APIClient` y `AudioPlayer`

#### `api/client.go` + `api/client_test.go`
- Interfaz `APIClient`: `Heartbeat()` y `Play(tagID)`
- Tipos: `PlayStatus`, `Vinyl` (nullable), `PlayResult`
- `Heartbeat()` — POST `/devices/heartbeat` con `X-Device-Key`
- `Play()` — POST `/play/`, interpreta 200/201/202/404/502
- Dead code de `json.Marshal` eliminado (structs solo tienen strings, nunca falla)
- 10 tests con `httptest`

#### `rfid/` + tests
- Interfaz `RFIDReader`: `WaitForTag(ctx)`, `WaitForRemoval(ctx)`
- `Run(ctx, reader, onTag)` — loop con salida limpia por context
- `HTTPSimReader` (`//go:build dev`) — HTTP server en puerto aleatorio
  - `POST /simulate {"tag_id":"..."}` → simula apoyo de vinilo
  - `POST /remove` → simula retiro; auto-remove configurable (default 3s)
- 11 tests: Run loop, cancelación por context, handlers HTTP, casos de error

#### `audio/audio.go` + `audio/aplay.go` + `audio/audio_test.go`
- Interfaz `AudioPlayer`: `Play(sound Sound) error`
- `SoundChime`, `SoundPending`, `SoundError`
- `AplayPlayer` sin build tags — falla silenciosamente sin hardware de audio
- 4 tests

#### `gpio/gpio.go` + `gpio/noop.go` + `gpio/gpio_test.go`
- Interfaz `GPIOController`: `WatchShutdown(pin int, onTrigger func()) error`
- `NoopController` (`//go:build dev`) — loguea el registro, no ejecuta nada
- 2 tests

### Changed
- Build tags migrados de `!linux` a `dev` — permite compilar para Ubuntu container y Pi ambos con `GOOS=linux`

### Cobertura
- Global: **80%** — api: 93.9%, audio: 100%, gpio: 100%, rfid: 91.1%
