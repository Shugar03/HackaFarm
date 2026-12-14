# HackaFarm

HackaFarm es una sala de comando local-first para competir en hackathons con agentes de código. Combina un **binario único en Go** (CLI + servidor MCP + War Room web embebido) con **skills canónicas** para Devin, Claude Code, Codex y otros agentes compatibles con MCP.

La idea es simple: el agente investiga, propone, construye y ensaya; HackaFarm mantiene la disciplina, el estado compartido, el tiempo restante, las decisiones y las verificaciones finales en `.hackafarm/` dentro del repositorio del proyecto.

## Qué resuelve

- **Recon:** importa reglas, premios y restricciones desde una URL y guarda inteligencia de mercado/ángulos.
- **Ideación:** rankea ideas con scoring determinista según factibilidad, impacto en demo, riesgo y rúbrica del jurado.
- **Grill:** una skill socrática para atacar supuestos débiles antes de congelar el blueprint.
- **Blueprint:** congela Magic Moment, stack, contratos, timeboxing y ownership de equipo.
- **Build/Demo:** guía ejecución vertical con modo demo determinista (`?demo=1`).
- **Package:** genera README, Devpost/DoraHacks, guion de pitch y scaffold HyperFrames.
- **Judge/Preflight:** checks deterministas de secrets, deploy, reglas, video, sponsors y ownership, más reportes de jurado simulado.
- **Learn:** guarda un post-mortem local/global para mejorar la próxima hackathon.

## Stack

| Capa | Tecnología |
| --- | --- |
| CLI / MCP / servidor | Go `1.26+` |
| War Room | React 19 + TypeScript + Vite + Tailwind CSS v4 |
| Estado del proyecto | `.hackafarm/*.json` + Markdown, versionable en Git |
| Tiempo real | `fsnotify` + Server-Sent Events (SSE) |
| Distribución | Un binario con `web/dist` embebido vía `//go:embed` |

## Quickstart

### 1. Compilar desde fuente

Requisitos: Go `1.26+`, Node/pnpm para compilar la UI.

```bash
pnpm --dir web install
pnpm --dir web build
go build -o bin/hackafarm ./cmd/hackafarm
```

En Windows el ejecutable queda como `bin/hackafarm.exe`. También puedes usar `./scripts/build.ps1` para compilar y copiarlo a `%USERPROFILE%\.local\bin`.

### 2. Inicializar una hackathon

Dentro de la carpeta del proyecto:

```bash
hackafarm init \
  --name "MiProyecto" \
  --hackathon "NombreHackathon" \
  --mode solo \
  --preset mixed \
  --hours 36 \
  --sync-agents devin,agents
```

Modos disponibles: `solo` o `team`. Presets: `mixed`, `ai-agents`, `saas`, `web3`.

### 3. Importar bases y abrir la War Room

```bash
hackafarm recon --url https://hackathon.example.com
hackafarm ui --port 7777 --open
```

Para compartir la War Room en la LAN del equipo:

```bash
hackafarm ui --host 0.0.0.0 --port 7777
```

## Flujo recomendado con agentes

1. `hackafarm-recon` → extrae reglas duras, rúbrica, bounties, jueces y market intel.
2. `hackafarm-ingest`/CLI → `hackafarm recon --url <url>` guarda la fuente limpia.
3. `hackafarm-ideate` → genera y rankea ideas con `rubric_scores`.
4. `hackafarm-grill` → interroga la idea ganadora antes de congelar.
5. `hackafarm-blueprint` → congela contratos y decisiones.
6. `hackafarm-demo` → implementa el flujo vertical y `?demo=1`.
7. `hackafarm-judge` → simula jurado, prepara Q&A y ejecuta preflight.
8. `hackafarm export --format all --scaffold` → genera entregables y proyecto HyperFrames.

Las skills canónicas viven en `skills/` y se instalan/proyectan con:

```bash
hackafarm agents sync --targets devin,agents,claude,codex,cursor --force
hackafarm agents mcp-config --client all
```

## MCP

`hackafarm mcp` expone el estado validado como herramientas/resources para agentes MCP. Incluye herramientas para leer contexto, guardar brief/market intel, ingerir URLs, agregar ideas, congelar blueprint, actualizar tareas, ejecutar preflight, guardar submission/judge report, exportar y registrar post-mortems.

Ejemplo de configuración MCP:

```json
{
  "mcpServers": {
    "hackafarm": {
      "command": "hackafarm",
      "args": ["mcp"]
    }
  }
}
```

## Comandos principales

| Comando | Uso |
| --- | --- |
| `hackafarm init` | Crea `.hackafarm/` con config, brief, ideas, blueprint, tasks y submission. |
| `hackafarm status` | Muestra fase, deadline, freeze y próximo bloque de tiempo. |
| `hackafarm phase next/set` | Avanza o cambia la fase del ciclo de vida. |
| `hackafarm recon --url` | Descarga y limpia una página de hackathon en `.hackafarm/recon-source.*`. |
| `hackafarm idea add/list/score/select` | Gestiona ideas y scoring determinista. |
| `hackafarm blueprint show/freeze` | Inspecciona o congela el blueprint. |
| `hackafarm task add/list/update/done` | Gestiona tareas por fase y owner. |
| `hackafarm preflight` | Ejecuta checks deterministas antes de entregar. |
| `hackafarm demo-kit` | Genera helper `demoMode.ts`/`demoMode.js` para `?demo=1`. |
| `hackafarm export` | Genera README, Devpost, DoraHacks y scaffold HyperFrames. |
| `hackafarm guard check` | Verifica secrets y ownership en modo equipo. |
| `hackafarm learn` | Registra aprendizaje post-hackathon. |
| `hackafarm agents sync/mcp-config` | Sincroniza skills y configuración MCP por cliente. |
| `hackafarm ui` | Levanta la War Room embebida. |

La mayoría de comandos soporta `--json` para automatización.

## Estructura

```text
cmd/hackafarm/       CLI y entrypoint
internal/domain/     Tipos y normalización del estado
internal/store/      Persistencia atómica + watcher de .hackafarm/
internal/engine/     Fases, timeboxing, presets y scoring
internal/preflight/  Checks deterministas
internal/recon/      Ingesta de URLs de hackathons
internal/exporter/   Exportaciones y scaffold HyperFrames/demo kit
internal/mcp/        Servidor MCP stdio/HTTP
internal/server/     API REST + SSE + UI embebida
internal/agents/     Sync de skills y configs MCP
skills/              Skills canónicas de agentes
web/                 War Room React + Vite + Tailwind
docs/                Arquitectura y plan
```

## Desarrollo

```bash
go test ./...
go vet ./...
pnpm --dir web typecheck
pnpm --dir web build
```

## Licencia

MIT — ver [LICENSE](LICENSE).
