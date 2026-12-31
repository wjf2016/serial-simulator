**English** | [简体中文](README_ZH.md)

# Serial Device Simulator

A general-purpose Windows serial device simulator built with **Go + MyGo**. Configure **Device Presets + Variables + Work Modes + Segment Blocks + Response Rules** visually to simulate RS232 / USB peripherals (such as electronic pricing scales, meters, and sensors) without physical hardware.

[Website (ZH / EN)](https://wjf2016.github.io/serial-simulator/) · [Releases](https://github.com/wjf2016/serial-simulator/releases/latest) · [Glossary](GLOSSARY.md) · [ADRs](docs/adr/)

---

## Key Features

1. **Simulation Run**
   - Enumerates system COM ports (including virtual COM pairs) with a one-click jump to the Virtual COM tab.
   - Switch device presets and work modes live; adjust variables while computed variables recalculate in real time (e.g., `max(0, round(weight * unitPrice, 2))`).
   - Built-in testing toolkit: zeroing, stability toggle, delayed auto-stabilization after edits (`800 ms` default), zero-drift offset (`-0.020` default), quick-value buttons, and manual single-frame send.
   - Live frame preview (`TXT` control-char annotations + `HEX` + byte count + fixed-width overflow warning).
   - TX/RX log with `ALL / TX / RX` filtering, `ASCII / HEX` toggle, export, and clear.

2. **Device Configuration**
   - Persists presets as JSON files under `%AppData%\serial-simulator\presets\` and seeds built-in presets on first launch.
   - Create, duplicate, delete, import/export JSON, open the config folder, or restore built-in defaults.
   - **Visual Segment Blocks** (no placeholder DSL or embedded scripting required):
     - `fixed`: fixed ASCII text or Hex byte sequences (e.g., STX `02`, spaces `20 20`, trailer `0A 0D`)
     - `scaled_int`: scaled integer variable (e.g., net weight ×1000 with fixed width, sign policy, and zero/space padding)
     - `decimal_text`: formatted decimal variable with configurable decimals, total width, alignment, and padding
     - `state_text`: emits true/false text based on stability state (e.g., `S` / `U`)
   - **Response Rules**: exact or prefix matching, optional trailing `CR/LF` ignore, poll-mode-only toggle, and actions to reply with the active mode frame, a specified mode frame, fixed bytes, or no reply (`none`) paired with automatic mode switching (`switchModeId`).

3. **Virtual COM (com0com)**
   - Embeds the signed `Setup_com0com_v3.0.0.0_W7_x64_signed.exe` installer (extracted to `%AppData%\serial-simulator\drivers\com0com\`), plus a manual installer picker fallback.
   - Built executable embeds `app.manifest` (`requireAdministrator`) to install/uninstall the driver silently and create or remove persistent virtual COM pairs (e.g., `COM10 ↔ COM11`).
   - Detects Windows Device Manager `Error Code 52 / 577` driver signature blocks and surfaces troubleshooting guidance.

4. **Multilingual UI (Simplified Chinese / English)**
   - Automatically detects the Windows preferred UI language on startup: supports **Simplified Chinese (`zh-CN`)** and **English (`en`)**, falling back to **English** whenever the system language does not match.
   - Switch anytime from the top bar (`Lang: System / 简体中文 / English`); updates window title, tray menu, logs, and all tabs live, and persists the preference in `%AppData%\serial-simulator\settings.json`.

---

## Built-in Presets

### 1. Dahua ACS-30AB (`9600 / 8 / N / 1`)

| Mode | Kind | Frame Format | Sample (`0.200 kg`, unit price `2.00`) |
| --- | --- | --- | --- |
| `232-0 Off` | `off` | No active output | — |
| `232-1 Continuous` | `interval` (`417 ms` ≈ 2.4 fps) | 22 bytes: `5B net + 2 spaces + 5B price + 2 spaces + 6B total + 0A 0D` | `20 30 32 30 30 20 20 20 20 32 30 30 20 20 20 20 20 20 34 30 0A 0D` |
| `232-2 Stable` | `stable` (`417 ms`) | 7 bytes: `5B net + 0A 0D` (sent only when stable) | `20 30 32 30 30 0A 0D` |
| `232-3 Poll` | `poll` | On `P` (`0x50`, optional `\r\n`), replies 11 bytes: `02 + 7B decimal net + " KG"` | `02 20 20 30 2E 32 30 30 20 4B 47` |

### 2. Yintuo QY-A126 (`9600 / 8 / N / 1`, `6 kg / 15 kg` dual range)

| Mode / Command | Description | Sample (`0.240 kg`) |
| --- | --- | --- |
| `Active - Net (kga)` | Every `400 ms`: `[S\|U]  00.240kga\r\n` (`S` stable / `U` unstable) | `S  00.240kga\r\n` |
| `Active - Gross (kgg)` | Every `400 ms`: `[S\|U]  00.240kgg\r\n` (`S` stable / `U` unstable) | `S  00.240kgg\r\n` |
| `Passive (<AL>)` | Stops active streaming (no passive query defined) | — |
| `<PB>\t\n` | `3C 50 42 3E 09 0A` — switches back to `Active - Net (kga)` | No reply |
| `<AL>\t\n` | `3C 41 4C 3E 09 0A` — switches to `Passive (<AL>)` | No reply |

### 3. Generic ASCII Device (`9600 / 8 / N / 1`)

A starting template for thermometers, meters, and custom ASCII instruments:

- **Interval**: emits `VAL=<value>\r\n` every `1000 ms`
- **Poll**: replies with the current reading on `READ` (optional `\r\n`)

---

## Quick Start

1. Download from [Releases](https://github.com/wjf2016/serial-simulator/releases/latest) or build locally, then launch the executable (approve the UAC prompt if you need driver or virtual COM management).
2. Without physical serial cables, open the **Virtual COM** tab, install `com0com`, and create a linked pair (e.g., `COM10 ↔ COM11`).
3. In the **Run** tab, choose one port (e.g., `COM10`) and a preset, then open the port.
4. Connect your host application under test to the paired port (e.g., `COM11`) with matching serial parameters (e.g., `9600 / 8 / N / 1`).

---

## Project Structure

```text
serial-simulator/
├── assets/                 # App icon and tray icon
├── docs/adr/               # Architecture Decision Records (ADRs)
├── internal/
│   ├── i18n/               # Simplified Chinese / English dictionary & system detection
│   ├── preset/             # Built-in presets & %AppData% JSON storage
│   ├── protocol/           # Protocol model, formula eval, segment encoding & matching
│   ├── serialio/           # Port enumeration & TX/RX scheduling engine
│   ├── settings/           # App settings persistence
│   ├── ui/                 # MyGo native three-tab desktop UI
│   └── vcom/               # Embedded com0com management & signature diagnostics
├── website/                # Bilingual GitHub Pages static site
├── app.manifest            # Windows UAC requireAdministrator manifest
├── build.ps1               # Windows amd64 build script with manifest embedding
├── GLOSSARY.md             # Domain glossary
├── main.go                 # Entry point
└── mygo.json               # MyGo app metadata
```

---

## Development & Build

### Prerequisites

- Windows 10 / 11 (`amd64`)
- Go (see [go.mod](go.mod), currently `1.27.3`, uses `go tool mygo`)
- Windows SDK `mt.exe` (required to embed `app.manifest`)

### Commands

```powershell
# Run unit tests
go test ./...

# Build Windows executable with embedded UAC manifest
.\build.ps1
```

Output executable: `build\windows-amd64\串口设备模拟器.exe`.

---

## Troubleshooting

### Error Code 52 / 577 under Secure Boot

On Windows 10 / 11 systems with Secure Boot enabled, older cross-signed `com0com` drivers may be blocked with Device Manager Error Code 52 or 577. The Virtual COM tab detects this automatically and shows guidance: disable Secure Boot or enable Windows test signing in a test environment, or use physical/USB serial cables instead.

### Local Data Paths

- Presets directory: `%AppData%\serial-simulator\presets\`
- Extracted driver directory: `%AppData%\serial-simulator\drivers\com0com\`
- App preferences: `%AppData%\serial-simulator\settings.json`

---

## Documentation

- Website source: [website/](website/) (auto-deployed via [.github/workflows/pages.yml](.github/workflows/pages.yml))
- Domain glossary: [GLOSSARY.md](GLOSSARY.md)
- ADR 0001: [Embed com0com and on-demand elevation](docs/adr/0001-embed-com0com-and-on-demand-uac.md)
- ADR 0002: [Visual segment blocks instead of template DSL](docs/adr/0002-visual-segment-blocks-instead-of-template-dsl.md)
