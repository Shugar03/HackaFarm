# Plan de implementación de HackaFarm

Construiremos HackaFarm en **5 hitos incrementales (M0–M4)**. Cada hito entrega software utilizable en una hackathon real, priorizando primero la base compartida (Go + `.hackafarm/` + Skills + MCP) y conectando después el War Room embebido y las utilidades avanzadas de equipo y entrega.

## Resumen de hitos

| Hito | Objetivo principal | Entregable usable |
| --- | --- | --- |
| **M0 — Fundamentos** | Cerrar decisiones abiertas, inicializar módulos Go/TS y CI local. | Repo compilable (`go build`, `pnpm build`). |
| **M1 — Core CLI + Skills** | Modelos `.hackafarm/`, CLI de ciclo de vida y suite de 6 skills multi-agente. | Puedes gestionar una hackathon completa desde terminal + agente. |
| **M2 — MCP + Preflight** | Servidor `hackafarm mcp` y motor determinista de auditoría previa a entrega. | Devin, Claude Code y Codex operan HackaFarm nativamente con validación real. |
| **M3 — War Room UI** | App React+TS embebida en Go con sincronización en vivo vía SSE. | Dashboard local en tiempo real (`hackafarm ui`) con reloj, rúbrica y pitch studio. |
| **M4 — Equipo + Empaquetado** | Ownership guard, exportadores Devpost/DoraHacks/README y preset HyperFrames. | Flujo completo listo para ganar solo o en equipo con entrega en 1 comando. |

---

## Detalle por hito

### M0 — Fundamentos y Setup del Monorepo
- Inicializar `go.mod` (`hackafarm`) y `web/` (Vite + React + TypeScript + Tailwind v4 con `pnpm`).
- Configurar scripts de build unificado (compilar `web/dist` y embeberlo en el binario Go).
- Definir convención de tests (Go `testing` + golden files para esquemas y generadores).

**Criterio de salida M0:**
- [x] Decisiones abiertas cerradas con el usuario.
- [x] `go test ./...` y build del frontend pasan en limpio en Windows.

### M1 — Core CLI, Estado `.hackafarm/` y Suite de Skills
- Implementar modelos tipados y persistencia atómica en `internal/domain/` e `internal/store/`.
- Implementar motor de fases y timeboxing dinámico (`internal/engine/`) para duraciones configurables (12h, 24h, 36h, 48h, 1–4 semanas) y modos (`solo` | `team`).
- Comandos CLI con soporte `--json`:
  - `hackafarm init` (wizard interactivo o por flags)
  - `hackafarm status` / `hackafarm phase`
  - `hackafarm task add|list|done`
  - `hackafarm agents sync` (instala skills y reglas para los targets elegidos)
- Autoría de las 6 skills canónicas embebidas en `skills/`:
  1. `hackafarm` (orquestador)
  2. `hackafarm-recon`
  3. `hackafarm-ideate`
  4. `hackafarm-blueprint`
  5. `hackafarm-demo`
  6. `hackafarm-judge`

**Criterio de salida M1:**
- [ ] `hackafarm init` genera `.hackafarm/` válido en un proyecto de prueba.
- [ ] `hackafarm agents sync` proyecta skills válidas para Devin, Claude Code y Codex desde una sola fuente.
- [ ] Tests unitarios cubren validaciones de dominio, timeboxing y sincronización de skills.

### M2 — Servidor MCP Nativo + Motor de Preflight
- Implementar `hackafarm mcp` (transporte `stdio` por defecto; opción HTTP para clientes remotos) con tools y resources documentados en `docs/ARCHITECTURE.md`.
- Implementar `hackafarm preflight` con chequeos paralelos en Go:
  - Escaneo de secrets y archivos `.env`.
  - Validación de reglas duras de `brief.json`.
  - Healthcheck HTTP del deploy y de `?demo=1`.
  - Validación de duración de video (si existe `ffprobe`).
  - Matriz de cobertura de sponsors y rúbrica.
- Comando `hackafarm agents mcp-config` que imprime/configura el snippet MCP exacto para cada agente.

**Criterio de salida M2:**
- [ ] Un agente puede consultar contexto, mutar tareas/brief y correr preflight vía MCP sin editar JSON manualmente.
- [x] `hackafarm preflight --json` detecta fallos reales inyectados en fixtures de test y devuelve exit code `2` en bloqueantes.

### M3 — War Room Web UI Embebida (`hackafarm ui`)
- API HTTP local + stream SSE impulsado por `fsnotify` sobre `.hackafarm/`.
- Compilación de `web/` embebida en Go con `//go:embed`.
- Vistas esenciales de la v1:
  - **Command Center** (countdown global + bloque actual + hitos de freeze/entrega).
  - **Rubric & Bounty Matrix** (pesos, estado de evidencia y score proyectado).
  - **Blueprint & Tasks** (lectura/edición rápida sincronizada con agentes).
  - **Preflight Center** (ejecución y reporte visual).
  - **Pitch Studio** (teleprompter con cronómetro + drill de Q&A).

**Criterio de salida M3:**
- [ ] `hackafarm ui` levanta en <1s desde el binario único sin requerir Node corriendo.
- [ ] Un cambio hecho por CLI o MCP se refleja automáticamente en el navegador en <500ms.

### M4 — Modo Equipo, Exportadores y Flujo de Video Demo
- **Ownership Guard:** validación en `preflight` (y hook opcional pre-commit) que detecta cambios fuera de las rutas asignadas en modo `team`.
- **Exportadores (`hackafarm export`):** genera `README.md` estructurado por rúbrica, borrador de Devpost/DoraHacks y checklist final.
- **Bridge con HyperFrames:** genera un guion estructurado por escenas y duraciones (`submission.json` -> briefing listo para renderizar video demo con la skill `hyperframes`).
- **Post-mortem (`hackafarm learn`):** guarda aprendizajes de cada hackathon en un historial local opcional para mejorar futuras participaciones.

**Criterio de salida M4:**
- [x] Flujo completo probado end-to-end simulando una hackathon real (de `init` hasta `preflight` + `export`).

---

## Estado

**M0�M4 completados y verificados en la v1.**

## Fuera de alcance en v1 (para evitar sobreingeniería)

- Backend cloud multi-tenant, cuentas de usuario, OAuth o sincronización en base de datos remota.
- Scrapers frágiles acoplados al DOM privado de plataformas que requieren login (en v1 se ingesta texto/URL pública o pegado directo en `recon`).
- Integraciones de pago o publicación automática directa en Devpost/DoraHacks sin revisión humana.

## Decisiones cerradas

| Decisión | Resolución | Impacto |
| --- | --- | --- |
| Presets objetivo | Set balanceado: `mixed`, `ai-agents`, `saas` y `web3`. | Rúbricas, reglas y tareas iniciales adaptables a cualquier hackathon sin perder especificidad. |
| Identidad del War Room | Estética **Tactical Cyberpunk War Room**. | CLI, documentación y M3 comparten un lenguaje visual/ofensivo de sala de operaciones. |
| Colaboración | `.hackafarm/` local-first versionado en Git + exposición LAN con `--host 0.0.0.0`. | Sincronización simple, auditable y sin backend cloud en v1. |
| Distribución | Uso personal/equipo mediante **binario único** (`go build`). | Menos fricción operativa; releases públicos quedan fuera del camino crítico inicial. |
