# Arquitectura de HackaFarm

HackaFarm opera como un **binario único en Go** con un **War Room en TypeScript embebido** y **estado local-first en `.hackafarm/`**. Todo agente de código (Devin, Claude Code, Codex, Cursor) y todo miembro del equipo leen y mutan el mismo estado validado.

## Decisiones clave de diseño

| Decisión | Elección | Por qué |
| --- | --- | --- |
| Distribución | Un binario Go con UI embebida (`//go:embed`) | Cero setup en una hackathon; funciona en segundos en cualquier máquina. |
| Persistencia | Archivos planos en `.hackafarm/` versionados en Git | Funciona sin WiFi, sin DB ni auth; los agentes locales ven el estado en disco. |
| Protocolo multi-agente | MCP Server + Skills canónicas + CLI `--json` | Compatibilidad nativa con Devin, Claude Code, Codex y futuros agentes sin vendor lock-in. |
| Verificación crítica | Motor determinista en Go (`preflight`) | Los LLMs no son fiables verificando secrets, status HTTP 200 o límites de duración de video. |
| Tiempo real en UI | `fsnotify` + Server-Sent Events (SSE) | Cuando un agente muta `.hackafarm/` por MCP o CLI, el War Room se actualiza al instante. |

## Estructura del monorepo

```text
HackaFarm/
├── cmd/hackafarm/           # Entrypoint CLI (init, status, phase, task, preflight, ui, mcp, agents)
├── internal/
│   ├── domain/              # Tipos Go, validación de esquemas y cálculo de scores
│   ├── store/               # Lectura/escritura atómica en .hackafarm/ + file watcher
│   ├── engine/              # Máquina de estados de fases y timeboxing dinámico
│   ├── preflight/           # Auditorías deterministas (secrets, HTTP, video, git, sponsors, ownership)
│   ├── mcp/                 # Servidor MCP nativo (stdio y HTTP opcional)
│   ├── agents/              # Generador/sincronizador de skills y reglas por cliente
│   └── server/              # API REST + SSE + serving de web/dist embebido
├── skills/                  # Fuente canónica de skills (embebidas en el binario Go)
│   ├── hackafarm/           # Orquestador principal por fase
│   ├── hackafarm-recon/     # Análisis de bases, jueces y bounties
│   ├── hackafarm-ideate/    # Ideación y scoring adversarial
│   ├── hackafarm-blueprint/ # Contratos, timeboxing y ownership
│   ├── hackafarm-demo/      # Demo Mode, UX polish y video (compatible con HyperFrames)
│   └── hackafarm-judge/     # Simulación multi-jurado + Q&A drill
├── web/                     # War Room UI (React + TypeScript + Vite + Tailwind)
└── docs/                    # Arquitectura y plan de implementación
```

## Estado compartido: carpeta `.hackafarm/`

Cuando ejecutas `hackafarm init` dentro de un proyecto de hackathon, se crea `.hackafarm/`:

| Archivo | Contenido principal | Quién lo usa |
| --- | --- | --- |
| `config.json` | Nombre del evento, deadline ISO-8601, duración, modo (`solo` \| `team`), miembros y roles. | CLI, UI, MCP |
| `brief.json` | Reglas duras, tracks, bounties objetivo, perfiles de jueces y pesos de rúbrica. | Recon, Ideate, Judge, UI |
| `ideas.json` | Propuestas evaluadas con score ponderado, riesgo de demo y factibilidad en horas. | Ideate, UI |
| `blueprint.json` | Idea seleccionada, *Magic Moment* (30s), stack, contratos de API y mapa de ownership por rutas. | Blueprint, Build, Preflight |
| `tasks.json` | Tareas por fase, responsable (humano o agente), estado y bloqueos. | Build, UI, MCP |
| `submission.json` | Copy de entrega, links, guion de pitch por segundos, Q&A y último reporte del jurado. | Package, Judge, UI |

## Integración nativa multi-agente

Una única fuente de verdad (`skills/` + `internal/domain/`) alimenta tres superficies:

### 1. MCP Server (`hackafarm mcp`)
Expone herramientas y recursos validados por esquema para que los agentes operen el estado sin corromper archivos:
- **Tools:** `get_context`, `save_brief`, `score_ideas`, `freeze_blueprint`, `upsert_task`, `log_decision`, `run_preflight`, `save_judge_report`, `export_submission`.
- **Resources:** `hackafarm://state`, `hackafarm://brief`, `hackafarm://rubric`, `hackafarm://blueprint`, `hackafarm://tasks`.

### 2. Sincronizador de Skills (`hackafarm agents sync`)
Proyecta las skills embebidas y el bloque de instrucciones hacia los destinos que el usuario elija:
- **Devin:** `.devin/skills/` (y configuración MCP).
- **Estándar cross-agent / Codex:** `.agents/skills/` y `AGENTS.md`.
- **Claude Code:** `.claude/skills/` y bloque gestionado en `CLAUDE.md` (solo cuando se solicita ese target).

### 3. CLI JSON-first (`--json`)
Todos los subcomandos soportan `--json` y códigos de salida deterministas (`0` OK, `1` error de ejecución, `2` bloqueo de preflight) para agentes con shell o pipelines de CI.

## Motor de Preflight determinista (`internal/preflight/`)

| Check | Qué valida | Severidad |
| --- | --- | --- |
| `secrets` | Patrones de API keys, tokens y `.env` rastreados en working tree o commits recientes. | Bloqueante |
| `rules` | Restricciones de `brief.json` (licencia, repo público, límites obligatorios). | Bloqueante |
| `deploy` | URL pública responde HTTP `200`, tiempo razonable y HTML no vacío. | Bloqueante |
| `demo-mode` | Ruta o flag `?demo=1` responde sin error cuando está configurado. | Advertencia / Bloqueante |
| `video` | Duración y formato del video demo (vía `ffprobe` si está instalado) bajo el máximo permitido. | Bloqueante |
| `sponsors` | Evidencia de cada bounty objetivo en código, README y guion de pitch. | Advertencia |
| `ownership` | En modo `team`, detecta archivos modificados fuera de las rutas asignadas al miembro actual. | Advertencia |

## War Room UI (`web/`)

Servido en `http://localhost:7777` con `hackafarm ui` (opcionalmente `--host 0.0.0.0` para red local de equipo):

1. **Command Center:** Countdown total, bloque de tiempo activo, alertas automáticas de *Feature Freeze* y *Early Submission* (T-2h).
2. **Rubric & Bounty Matrix:** Cobertura visual por criterio del jurado y por sponsor objetivo.
3. **Blueprint & Team Board:** Contratos congelados, ownership de rutas y tablero de tareas actualizado en vivo.
4. **Preflight Center:** Ejecución con un clic y detalle de bloqueantes antes de entregar.
5. **Pitch Studio:** Teleprompter cronometrado por bloque de segundos + tarjetas de práctica para Q&A.

## Diferencias operativas: Solo vs. Equipo

| Dimensión | Modo Solo | Modo Equipo |
| --- | --- | --- |
| Timeboxing | Bloques compactos sin ventanas de merge; foco en 1 flujo vertical. | Incluye checkpoints de integración cada 4h y *Feature Freeze* duro en T-4h / T-6h. |
| Contratos | Opcional (monolito / monorepo mínimo). | Obligatorio congelar tipos/endpoints en `.hackafarm/blueprint.json` antes de H3. |
| Ownership | Desactivado. | Activo por rutas/módulos; respetado por humanos y por agentes vía MCP/Skills. |
| Coordinación | Un binario local + agente. | Git + `.hackafarm/` + opción de compartir War Room en LAN (`--host 0.0.0.0`). |

## Siguiente paso

Revisar [docs/PLAN.md](PLAN.md) para validar el orden de hitos y cerrar las decisiones abiertas antes de iniciar el Hito 1.
