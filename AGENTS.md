# Backend

Aplica a `backend/`. Lee primero la [guía raíz](../AGENTS.md) y la
[constitución](../.specify/memory/constitution.md), también al abrir este repositorio directamente.

Consulta la [documentación del backend](docs/README.md) para arquitectura, contratos de API, seguridad y calidad.

## Contexto y límites

- Go; `go.mod` es la fuente de versiones y dependencias. Incluye Gin y MongoDB Driver v2.
- Conserva las convenciones existentes; separa reglas de negocio, transporte y persistencia cuando tengan responsabilidades distintas.
- Valida entradas en el servidor y comprueba permisos y aislamiento por restaurante en cada operación protegida.
- No leas ni expongas archivos de entorno, credenciales o datos sensibles, tampoco en logs.
- Preserva cambios previos y limita las ediciones al alcance solicitado. La autenticación existente queda fuera de cambios incidentales; reporta cualquier impacto antes de editarla.
- Justifica dependencias nuevas. No cambies frontend, remotos ni historial Git como parte incidental de una tarea backend.

## Trabajo y comprobaciones

- Define criterios verificables; prepara un plan para cambios no triviales y tareas pequeñas.
- Para reglas de negocio y correcciones, observa una prueba fallar antes de implementar. Cubre flujos críticos con integración o E2E según el riesgo.
- Desde `backend/`, usa `gofmt` sobre los archivos Go modificados, `go vet ./...`, `go test ./...` y `go build ./...`.
- Antes de entregar, revisa alcance, seguridad, cumplimiento constitucional y documentación afectada.
- Reporta cambios, comandos ejecutados, resultados y pendientes. Una comprobación fallida, ausente o no ejecutada no equivale a éxito; aplica la gobernanza constitucional cuando bloquee la entrega.
