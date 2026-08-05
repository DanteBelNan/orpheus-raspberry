# Changelog — Orpheus Raspberry

## [Unreleased]

### Added

#### Scaffold inicial
- `go.mod` — módulo `github.com/DanteBelNan/orpheus-raspberry`
- Estructura de carpetas: `rfid/`, `display/`, `audio/`, `api/`, `gpio/`, `input/`, `volume/`, `sounds/`, `tests/integration/`
- `config.json` — `device_id`, `api_base_url`, `shutdown_gpio_pin`
- `.gitignore` — excluye binario, `.idea/`, `.test`, WAV files

#### Configuración (`config.go` + `config_test.go`)
- `NewConfig(io.Reader)` — constructor testeable sin disco
- `NewConfigFromFile(path)` — constructor para producción
- `(*Config).Validate()` — valida campos requeridos
- 3 tests: config válida, `device_id` faltante, `api_base_url` faltante

#### Entrypoint (`main.go`)
- `var deviceAPIKey string` — inyectado en compilación vía `-ldflags`
- Boot básico: config → context → componentes → `rfid.Run` → signal handler (SIGINT/SIGTERM)

#### Orquestación (`handler.go` + `handler_test.go`)
- `TagHandler` con `APIClient` y `AudioPlayer` inyectados por constructor
- `Handle(tagID)`: llama a `client.Play()` → mapea status a sonido → delega a `audio.Play()`
  - `200` → sin sonido (música ya reproduciendo vía Spotify)
  - `201` → `SoundChime`
  - `202` → `SoundPending`
  - error → `SoundError`
- 4 tests verificando el sonido correcto en cada caso con mocks

#### Cliente API (`api/client.go` + `api/client_test.go`)
- Interfaz `APIClient`: `Heartbeat() error` y `Play(tagID) (PlayResult, error)`
- Tipos: `PlayStatus` (int), `Vinyl` (nullable, pendiente en API), `PlayResult`
- `Heartbeat()` — POST `/devices/heartbeat`, header `X-Device-Key`
- `Play()` — POST `/play/`, interpreta 200 / 201 / 202 / 404 / 502, parsea `detail` del body
- 10 tests con `httptest`: happy paths, errores de red, validación de headers y body

#### RFID (`rfid/rfid.go` + `rfid/httpsim.go` + `rfid/rfid_test.go`)
- Interfaz `RFIDReader`: `WaitForTag(ctx)` y `WaitForRemoval(ctx)`
- `Run(ctx, reader, onTag)` — loop encapsulado en el paquete, salida limpia por context
- `HTTPSimReader` (`//go:build !linux`) — HTTP server encapsulado en `:9090`
  - `POST /simulate {"tag_id":"..."}` → simula apoyo de vinilo vía channel
  - `POST /remove` → simula retiro; auto-remove tras 3s si no llega señal
- 3 tests: procesamiento de múltiples tags, cancelación por context, tag ID correcto

#### Audio (`audio/audio.go` + `audio/aplay.go`)
- Interfaz `AudioPlayer`: `Play(sound Sound) error`
- Constantes: `SoundChime`, `SoundPending`, `SoundError`
- `AplayPlayer` — sin build tags (misma implementación para Pi y container Ubuntu)
  - Loguea el sonido antes de reproducir
  - Si `aplay` falla (sin hardware de audio), loguea el error y retorna `nil` — no crashea
- WAV files en `sounds/`: `chime.wav`, `pending.wav`, `error.wav`

### Decisiones de arquitectura
- **Sin credenciales en el dispositivo**: el binario nunca almacena tokens de Spotify. Al boot llama a `GET /devices/auth` y recibe el `access_token` vigente para iniciar spotifyd dinámicamente.
- **spotifyd gestionado por el binario**: el binario arranca/reinicia spotifyd con el token de la API. Token refresh cada 55 min.
- **Un device por usuario** (MVP): simplificación deliberada.
- **audio sin build tags**: `aplay` funciona igual en Pi y Ubuntu container. En container sin hardware de audio falla silenciosamente.
- **Strategy pattern via build tags**: `rfid/` usa `!linux` para HTTPSim en dev. Los demás componentes hardware (`gpio/`, `display/`) seguirán el mismo patrón.
- **`Vinyl` nullable en `PlayResult`**: la API aún no devuelve datos del vinilo en `/play/`. Cuando lo haga, se populará sin cambios en el binario.

### Pendiente (ver DEVELOPMENT.md para detalle)
- `GET /devices/auth` — nuevo endpoint en la API
- Extender `/play/` para devolver datos del vinilo en el 200
- `GET /playback/state` — track actual, índice, duración
- `gpio/` — interfaz + shutdown handler
- Boot sequence completo con spotifyd y token refresh
- `display/` — TUI (dev) + OLED (Pi), incluye `ShowBoot(deviceName)`
- Docker Compose + spotifyd
- `orpheus.service` + cross-compile para Pi
