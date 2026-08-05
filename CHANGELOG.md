# Changelog — Orpheus Raspberry

## [Unreleased]

### Added

#### Scaffold inicial
- `go.mod` — módulo Go `github.com/DanteBelNan/orpheus-raspberry`
- Estructura de carpetas: `rfid/`, `display/`, `audio/`, `api/`, `gpio/`, `input/`, `volume/`, `sounds/`, `tests/integration/`
- `config.json` — archivo de configuración del dispositivo (`device_id`, `api_base_url`, `shutdown_gpio_pin`)

#### Configuración (`config.go` + `config_test.go`)
- `Config` struct con JSON tags para mapear `config.json`
- `NewConfig(io.Reader)` — constructor testeable sin acceso a disco
- `NewConfigFromFile(path)` — constructor para uso en producción
- `(*Config) Validate()` — valida que `device_id` y `api_base_url` no estén vacíos
- Tests: config válida, `device_id` faltante, `api_base_url` faltante

#### Entrypoint (`main.go`)
- `var deviceAPIKey string` — inyectado en compilación vía `-ldflags "-X main.deviceAPIKey=..."`
- Boot básico: carga config, valida, loguea inicio
- TODOs marcados para las próximas etapas: red, heartbeat, GPIO, loop RFID

#### Cliente API (`api/client.go` + `api/client_test.go`)
- Tipos: `PlayStatus` (int), constantes `StatusPlaying/Registered/Pending`, `Vinyl`, `PlayResult`
- Structs de request/response: `HeartbeatRequest`, `PlayRequest`, `PlayResponse`
- Interfaz `APIClient` con `Heartbeat() error` y `Play(tagID) (PlayResult, error)`
- `Client` struct con constructor `NewClient(baseURL, deviceID, deviceKey)`
- `Heartbeat()` — POST `/devices/heartbeat` con header `X-Device-Key`
- `Play()` — POST `/play/` con interpretación de status codes 200/201/202/404/502
- 10 tests con `httptest.NewServer`: happy paths, error cases y validación de headers y body

### Decisiones de arquitectura
- **Patrón Strategy + build tags**: cada componente de hardware tiene una interfaz Go con implementaciones separadas por plataforma (`//go:build linux` para Pi, `//go:build !linux` para dev). `main.go` no tiene lógica de plataforma.
- **Simulación RFID en dev**: implementación `!linux` del `RFIDReader` expone un HTTP server internamente — el tag se envía vía POST a `localhost:9090/simulate`. El servidor vive encapsulado dentro del componente RFID.
- **Audio en dev**: implementación stub que loguea al display en lugar de reproducir audio. PulseAudio queda como opción futura si se necesita audio real en el container.
- **Spotify Connect**: `spotifyd` corre como proceso separado (igual que `Raspotify` en la Pi). El binario no interactúa con él directamente — solo llama a nuestra API que despacha a Spotify.
- **`Vinyl` nullable**: `PlayResult.Vinyl` es `*Vinyl` (puntero). La API no devuelve datos del vinilo en `/play/` todavía — cuando lo haga, se populará sin cambios en la lógica.

