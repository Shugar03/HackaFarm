# AGENTS.md — HackaFarm

Guía operativa para agentes de código (Devin, Claude Code, Codex) que trabajan en este repositorio.

## Stack y entorno verificado

| Componente | Tecnología | Versión local verificada |
| --- | --- | --- |
| Core / CLI / MCP / Server | Go | `1.26.2` (`windows/amd64`) |
| War Room Frontend | TypeScript + React + Vite + Tailwind | Node `v24.12.0`, pnpm `11.1.2` |
| Control de versiones | Git | `2.52.0` |

## Principios arquitectónicos (invariantes)

1. **Local-first y Git-backed:** Todo el estado de una hackathon vive en `.hackafarm/` en archivos JSON/Markdown legibles y deterministas. Nunca introducir dependencias obligatorias de base de datos externa para el flujo core.
2. **Binario único:** El frontend compilado (`web/dist`) se embebe en el binario Go vía `//go:embed`. El usuario final no debe necesitar Node instalado para ejecutar `hackafarm ui`.
3. **Una sola fuente de verdad para agentes:** Las skills viven canónicamente en `skills/` y se proyectan a los destinos de cada cliente (`.devin/skills/`, `.agents/skills/`, `.claude/skills/`, `AGENTS.md`) mediante `hackafarm agents sync`. No duplicar texto de skills a mano.
4. **Determinismo en auditorías:** Los checks de `internal/preflight/` deben ser deterministas, rápidos y testeables sin llamadas obligatorias a LLMs.
5. **CLI JSON-first:** Todos los comandos pensados para automatización o agentes deben soportar `--json` con contratos estables.

## Comandos previstos (se actualizarán en M0)

- Backend Go: `go test ./...`, `go build ./cmd/hackafarm`
- Frontend TS: `pnpm --dir web install`, `pnpm --dir web build`, `pnpm --dir web typecheck`

## Documentos clave

- `README.md` — resumen del producto y pipeline de 6 fases.
- `docs/ARCHITECTURE.md` — arquitectura técnica y contratos de `.hackafarm/`, MCP y War Room.
- `docs/PLAN.md` — hitos M0–M4 y decisiones abiertas.
