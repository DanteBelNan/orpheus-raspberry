# Orpheus Raspberry

Software que corre en una Raspberry Pi con Linux. Para la POC actual se prioriza Raspberry Pi 4B 1GB por precio/stock y GPIO soldado; Raspberry Pi Zero 2 WH queda como alternativa compacta si aparece disponible. Maneja la lectura RFID, la comunicación con la API, el feedback sonoro y el apagado seguro.

---

## Stack

- **Go** — compilado a binario estático, sin runtime externo
- Librería SPI/GPIO para Go (RC522 + GPIO)
- `exec.Command("aplay", ...)` — reproducción de audio via llamada al sistema
- Raspotify — cliente Spotify Connect (corre como servicio systemd, independiente del binario)

---

## Componentes Hardware POC

La POC se arma alrededor de una Raspberry Pi 4B 1GB, priorizando componentes plug-and-play o de conexion simple. El objetivo es validar el flujo completo antes de cerrar la carcasa impresa. Si un componente conveniente requiere soldadura menor, se acepta como aprendizaje puntual, pero no debe bloquear el primer montaje.

| Prioridad | Componente | Modelo / especificacion buscada | Uso en Orpheus | Soldadura / conexion |
|---|---|---|---|---|
| Imprescindible | Raspberry Pi | Raspberry Pi 4B 1GB | Corre Raspberry Pi OS Lite, Raspotify y el binario de Orpheus | No requiere soldar: trae GPIO de 40 pines soldados |
| Alternativa compacta | Raspberry Pi | Raspberry Pi Zero 2 WH | Misma funcion que Pi 4B con menor tamano/consumo | No requiere soldar si es WH; comprar solo si hay stock/precio razonable |
| Imprescindible | MicroSD | 32GB o 64GB, clase A1/A2 | Sistema operativo, Raspotify, binario, `config.json` y sonidos locales | Sin soldadura |
| Imprescindible | Fuente/cargador | USB-C 5V 3A para Pi 4B | Alimentacion estable durante setup y pruebas | Sin soldadura |
| Imprescindible | Lector RFID | RC522 13.56MHz SPI, con pines soldados | Lee el UID del tag al apoyar un mini-vinilo | Comprar con pines soldados para usar Dupont |
| Imprescindible | Tags RFID/NFC | Stickers, tarjetas o llaveros 13.56MHz | Identifican cada mini-vinilo | Sin soldadura |
| Imprescindible | Audio | Codec Zero, DAC USB o HAT/DAC compatible con Pi 4B | Salida de audio para Raspotify y feedback sonoro | Priorizar modulo con header/borneras; validar compatibilidad fisica |
| Imprescindible | Parlante | Compatible con la salida de audio elegida, buena calidad | Reproduce musica y sonidos locales | Preferir parlante con cables o borneras; si no, puede requerir soldar cables |
| Imprescindible | Cables Dupont | Hembra-hembra y macho-hembra | Conexion de modulos al GPIO o breakout | Sin soldadura |
| Muy recomendable | GPIO breakout | T-Cobbler + ribbon cable 40 pines compatible Pi 4B | Permite cablear varios modulos sin soldar y separarlos fisicamente | Sin soldadura si el ribbon/breakout viene armado |
| Muy recomendable | Bateria / UPS | UPS HAT o power bank compatible con Raspberry Pi 4B | Uso portatil sin estar enchufado | Sin soldadura si se alimenta por USB-C; validar corriente 5V 3A |
| Muy recomendable | Pantalla OLED | OLED I2C 128x32 SSD1306 | Muestra volumen, cancion, tiempo, estado WiFi y errores | Comprar con pines soldados |
| Muy recomendable | Encoder rotativo | KY-040 + perilla | Control fisico de volumen | Normalmente viene como modulo con pines; usar Dupont |
| Muy recomendable | Botones fisicos | Pulsadores momentaneos normalmente abiertos, de panel y cableables | Skip, previous, play/pause y acciones futuras | Preferir precableados o con terminales faston/JST/Dupont |
| Muy recomendable | Boton/switch power | Compatible con GPIO, UPS HAT o power bank elegido | Encendido/apagado seguro segun diseno final | Depende del modulo de energia; preferir cableado sin soldar |
| Conveniente | Separadores/tornillos | Kit M2.5 | Montaje interno seguro | Sin soldadura |
| Conveniente | Protoboard chica o borneras | Mini breadboard / terminal blocks | Validacion temporal de cableado | Sin soldadura |
| Conveniente | Disipador/cooling | Disipador para Raspberry Pi 4B, idealmente con mini ventilador si la carcasa es cerrada | Temperatura estable | Sin soldadura |
| Conveniente | Adaptadores | Micro HDMI a HDMI, teclado/mouse o adaptador USB si hace falta | Setup inicial con monitor/teclado | Sin soldadura |

### Confirmaciones antes de comprar

- Para la POC actual, confirmar que la placa sea Raspberry Pi 4B 1GB original con GPIO soldado. Si aparece Zero 2 WH a precio razonable, sigue siendo la alternativa mas compacta.
- Evitar Raspberry Pi Zero W v1.1 para esta POC si Raspotify es parte del flujo, por el riesgo de soporte ARMv6/librespot.
- Validar compatibilidad fisica entre la placa de audio, bateria/UPS y cualquier breakout de GPIO.
- Validar que el parlante elegido sea compatible con la salida/amplificacion disponible en la placa de audio.
- Elegir botones de panel con cable, terminales Dupont/JST/faston o conexion simple para poder ubicarlos libremente en la carcasa.

---

## Interfaz Física

El dispositivo debe poder operarse sin pantalla externa, teclado ni celular durante el uso normal. La UI fisica combina pantalla OLED, botones cableados y encoder rotativo.

### Pantalla OLED

La pantalla debe ser capaz de mostrar texto de estado en formato compacto. Para la POC se asume una OLED rectangular I2C 128x32 SSD1306 o equivalente.

Cuando hay musica sonando, el display muestra album/playlist, indice actual dentro de la lista, cancion/artista y progreso:

```text
 playlist-happy      3/17
 happy - pharrell williams
    0:45-4:17
```

Cuando no hay musica sonando, muestra estado general:

```text
  21:42   WiFi OK   78%
```

Estados especiales:

| Estado | Comportamiento esperado |
|---|---|
| Vinilo pendiente | Mostrar aviso de disco no cargado/configurado |
| Error de red/API/Spotify | Mostrar mensaje corto de error |
| Sin WiFi | Mostrar estado sin conexion hasta recuperar red |
| Cambia el volumen | Sobreescribir temporalmente la pantalla actual con el nuevo volumen |

Overlay de volumen:

```text
      VOLUME  65%
```

El overlay de volumen debe durar unos segundos y luego volver al estado anterior.

### Botones físicos

Los botones deben ser de panel, momentaneos normalmente abiertos y cableables, para poder ubicarlos en cualquier punto de la carcasa impresa.

| Boton | Accion MVP esperada |
|---|---|
| Previous | Retroceder cancion o volver al track anterior |
| Next | Adelantar cancion |
| Play/Pause | Pausar o reanudar reproduccion |
| Power/Safe shutdown | Solicitar apagado seguro o delegar en el UPS HAT |

### Encoder rotativo

El encoder rotativo controla volumen:

| Accion | Resultado |
|---|---|
| Giro horario | Subir volumen |
| Giro antihorario | Bajar volumen |
| Pulsacion del encoder, si existe | Reservado para mute, play/pause o accion futura |

Cada cambio de volumen debe actualizar Raspotify/sistema de audio y disparar el overlay temporal en la pantalla.

---

## Identidad del Dispositivo

El `device_id` es la **MAC address de la interfaz `wlan0`**, leída automáticamente por el binario al iniciar:

```bash
cat /sys/class/net/wlan0/address
# ej. b8:27:eb:3a:11:cc
```

Este valor se almacena en `config.json`. Para identificación física, anotar este valor durante el setup y pegarlo como sticker en el dispositivo.

---

## Configuración

`config.json` (vive junto al binario):

```json
{
  "device_id": "b8:27:eb:3a:11:cc",
  "api_base_url": "https://your-api-domain.com",
  "shutdown_gpio_pin": 17
}
```

> El `device_id` y `api_base_url` son los únicos datos que el usuario configura. La URL de la API **nunca está hardcodeada** en el binario — siempre se lee de `config.json`.

**Autenticación con el backend:** los endpoints de la Pi (`/devices/heartbeat` y `/play`) requieren el header `X-Device-Key`. Esta key es un shared secret embebido en el binario en tiempo de compilación vía `ldflags` — el usuario nunca la ve ni la configura:

```bash
go build -ldflags "-X main.deviceAPIKey=valor_del_DEVICE_API_KEY" -o orpheus
```

El valor de `DEVICE_API_KEY` proviene del `.env` del servidor y debe coincidir con el que se usó al compilar el binario.

---

## Configuración WiFi Inicial (Captive Portal)

Cuando la Pi no tiene credenciales WiFi guardadas o no puede conectarse a ninguna red conocida, entra en **modo Access Point** y expone una página de configuración accesible desde cualquier teléfono o computadora cercana. No requiere pantalla ni teclado en el dispositivo.

**Herramienta:** [`balena/wifi-connect`](https://github.com/balena-io/wifi-connect) — solución open source lista para usar que maneja el AP, el servidor DHCP y la UI de configuración.

### Flujo

```
Pi enciende
    │
    └─ ¿Hay red WiFi conocida disponible?
            │
            ├─ SÍ  →  se conecta normalmente  →  continúa boot sequence
            │
            └─ NO  →  activa modo Access Point
                        │
                        ├─ SSID: "Orpheus-Setup"
                        ├─ IP local: 192.168.42.1
                        └─ Sirve portal de configuración en esa IP
                                │
                                └─ Usuario conecta su teléfono a "Orpheus-Setup"
                                        │
                                        └─ Abre 192.168.42.1 en el browser
                                                │
                                                └─ Ve lista de redes WiFi disponibles
                                                        │
                                                        └─ Selecciona red + ingresa contraseña
                                                                │
                                                                └─ Pi guarda credenciales
                                                                   y reinicia en modo cliente
```

> **A tener en cuenta:** este flujo aplica tanto al primer setup como a cualquier cambio de red WiFi posterior. Mientras no haya red conocida, la Pi siempre vuelve al modo AP.

---

## Seguridad del Dispositivo

- **SSH deshabilitado** en producción — solo habilitado durante el setup inicial
- **Firewall ufw**: solo tráfico saliente permitido — la Pi no expone ningún puerto
- **SD card en modo read-only** tras el setup — previene modificación del binario y corrupción del OS
- **Binario compilado** — el `DEVICE_API_KEY` embebido via `ldflags` no es legible en texto plano

---

## Secuencia de Boot

```
Encendido
    │
    ├─ 1. Raspotify inicia automáticamente (servicio systemd)
    │
    ├─ 2. Binario Orpheus inicia (servicio systemd)
    │       │
    │       ├─ Lee device_id y api_base_url desde config.json
    │       ├─ Espera conectividad de red (reintenta cada 5s)
    │       │
    │       ├─ 3. POST {api_base_url}/devices/heartbeat  →  API cachea el spotify_device_id
    │       │       └─ Si falla: reintenta 3 veces, luego continúa igual
    │       │
    │       ├─ 4. Registra listener GPIO para el switch de apagado
    │       │
    │       └─ 5. Inicia el loop de lectura RFID
```

---

## Loop de Lectura RFID

El binario escucha el lector RC522 de forma continua.

```
Loop (corre indefinidamente)
    │
    ├─ Espera que se apoye un tag en el lector
    │
    ├─ Lee el UID de fábrica del chip (hardware UID inmutable, 4 o 7 bytes)
    │
    ├─ POST {api_base_url}/play  { device_id, tag_id }
    │       │
    │       ├─ 200 OK        →  reproduciendo normalmente
    │       │
    │       ├─ 201 Created   →  tag nuevo registrado  →  reproduce chime.wav
    │       │
    │       ├─ 202 Accepted  →  vinilo pendiente de configuración  →  reproduce pending.wav
    │       │
    │       ├─ 404 Not Found →  dispositivo no registrado en la API  →  reproduce error.wav
    │       │
    │       ├─ 502 Bad Gateway  →  Spotify o Raspotify offline  →  reproduce error.wav
    │       │
    │       └─ Error de red / timeout  →  reproduce error.wav, reintenta una vez tras 3s
    │
    └─ Espera a que el tag sea retirado antes de aceptar la próxima lectura
         (previene múltiples disparos del mismo tag)
```

---

## Feedback Sonoro

Archivos `.wav` locales almacenados en `sounds/`, reproducidos con `aplay` via llamada al sistema:

| Archivo | Disparador |
|---|---|
| `sounds/chime.wav` | `201` — tag nuevo registrado exitosamente |
| `sounds/pending.wav` | `202` — vinilo existe pero aún no tiene álbum asignado |
| `sounds/error.wav` | `404`, `502` o error de red |

> ⚠️ **A definir:** se está evaluando si usar un único sonido de disco rayado para los casos `201` y `202` en lugar de sonidos separados. Pendiente de decisión antes de implementar el feedback sonoro.

---

## Apagado Seguro

Un switch físico de 3 pines está conectado a un pin GPIO (por defecto: GPIO 17) y GND.

```
Switch movido a OFF
    │
    └─ GPIO detecta flanco FALLING
            │
            └─ Binario ejecuta:  exec.Command("sudo", "poweroff")
                    │
                    └─ OS se apaga limpiamente
                            │
                            └─ Circuito Power Path corta la energía tras completar el shutdown
```

Sin polling — puramente orientado a interrupciones via goroutine.

---

## Servicios Systemd

Dos servicios corren al boot:

### `raspotify.service`
Provisto por el paquete Raspotify. Registra la Pi como parlante Spotify Connect. No requiere configuración manual más allá de setear el nombre del dispositivo en `/etc/raspotify/conf`.

### `orpheus.service`
Corre el binario compilado de Go.

```ini
[Unit]
Description=Orpheus Main Binary
After=network-online.target raspotify.service
Wants=network-online.target

[Service]
ExecStart=/home/pi/orpheus/orpheus
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

---

## Testing

Las dependencias de hardware (SPI/RFID, GPIO, aplay) no están disponibles en una computadora común. Para correr tests unitarios sin hardware, cada interacción con hardware está oculta detrás de una **interfaz Go**. Los tests inyectan implementaciones mock.

### Interfaces

| Interfaz | Implementación real | Qué envuelve |
|---|---|---|
| `RFIDReader` | `RC522Reader` | Lector RC522 via SPI |
| `GPIOController` | `RPiGPIOController` | Pines GPIO |
| `AudioPlayer` | `AplayAudioPlayer` | Reproducción via aplay |
| `APIClient` | `OrpheusAPIClient` | Llamadas HTTP al backend |

### Ejemplo

```go
// producción
reader := NewRC522Reader()
gpio   := NewRPiGPIOController(cfg.ShutdownPin)
audio  := NewAplayAudioPlayer("sounds/")
api    := NewOrpheusAPIClient(cfg.APIBaseURL, cfg.DeviceID)

// tests
reader := NewMockRFIDReader([]string{"04:A2:B3:C4", "", "04:FF:AA:BB"})
gpio   := NewMockGPIOController()
audio  := NewMockAudioPlayer()
api    := NewMockAPIClient(map[string]int{"04:A2:B3:C4": 200, "04:FF:AA:BB": 201})
```

`main.go` recibe estas instancias por inyección de dependencias — lógica central completamente testeable sin hardware.

### Correr los tests

```bash
go test ./...
```

No se requiere hardware ni entorno especial.

---

## Estructura de Carpetas

```
orpheus/
  main.go           ← punto de entrada, secuencia de boot + loop
  config.json       ← configuración del dispositivo (device_id, api_base_url)
  sounds/
    chime.wav       ← tag nuevo registrado (201)
    pending.wav     ← vinilo pendiente de configuración (202)
    error.wav       ← error de dispositivo o red (404, 502)
  orpheus.service   ← archivo de unidad systemd
  orpheus           ← binario compilado (no se commitea)
```

---

## Compilación y Deploy

```bash
# Compilar para Raspberry Pi (ARM 64-bit) desde Mac/Linux
GOOS=linux GOARCH=arm64 go build \
  -ldflags "-X main.deviceAPIKey=TU_DEVICE_API_KEY" \
  -o orpheus

# Copiar el binario a la Pi via scp
scp orpheus pi@raspberry.local:/home/pi/orpheus/orpheus
```

---

## Setup Inicial (primera vez)

1. Flashear Raspberry Pi OS Lite en la tarjeta SD
2. Habilitar SSH temporalmente para el setup inicial
3. Configurar credenciales WiFi (`/etc/wpa_supplicant/wpa_supplicant.conf`)
4. Habilitar la interfaz SPI (`raspi-config` → Interface Options → SPI)
5. Instalar Raspotify y configurar el nombre del dispositivo en `/etc/raspotify/conf`
6. Crear `/home/pi/orpheus/` y copiar el binario compilado + `config.json` + carpeta `sounds/`
7. Completar `config.json` con el `device_id` (MAC) y `api_base_url`
8. Registrar el dispositivo en la web de Orpheus usando la MAC address
9. Habilitar e iniciar el servicio: `sudo systemctl enable --now orpheus.service`
10. Deshabilitar SSH: `sudo systemctl disable ssh`
11. Configurar ufw y SD card en read-only
