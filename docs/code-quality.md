# Pruebas y calidad de código

## Reglas de Go

- Formatear código con `gofmt` y mantener paquetes con responsabilidad única.
- Manejar errores explícitamente y conservar su causa cuando deban propagarse. No ignorarlos ni usar `panic` para fallos esperados.
- Usar tipos concretos. Limitar `any` a fronteras que lo necesiten, validar su contenido y justificar su uso.
- Usar `context.Context` como primer parámetro en operaciones cancelables; no almacenarlo en estructuras ni sustituir el contexto recibido sin motivo.
- No iniciar goroutines sin definir cancelación, cierre y tratamiento de errores.

## Pruebas

| Nivel | Comportamiento que verifica |
| --- | --- |
| Unitarias | Invariantes y casos de uso sin infraestructura externa |
| Integración | Colaboración entre componentes reales y adaptadores con infraestructura aislada |
| Contratos | Compatibilidad de solicitudes, respuestas y errores HTTP |
| E2E | Flujos críticos completos desde su entrada observable |

- Cada regla de negocio nueva y corrección debe tener una prueba que falle antes de implementar y pase después.
- Clasificar flujos con dinero, permisos, acciones destructivas o coordinación entre componentes; cubrir los críticos con integración o E2E donde el riesgo sea observable.
- Usar datos sintéticos y recursos aislados. No ejecutar pruebas contra datos de producción ni depender de servicios externos compartidos.
- Probar comportamiento y contratos públicos; no detalles internos ni llamadas a mocks como resultado principal.
- No omitir, deshabilitar ni relajar pruebas para permitir la integración.

## Comprobaciones

Ejecutar desde el módulo raíz `backend/`:

| Comando | Comprobación |
| --- | --- |
| `gofmt -l <archivos.go>` | No debe listar archivos pendientes de formato; su código de salida por sí solo no acredita formato correcto |
| `go vet ./...` | Diagnósticos estáticos de Go |
| `go test ./...` | Pruebas de los paquetes del módulo |
| `go build ./...` | Compilación y comprobación de tipos |

- Los comandos `./...` no incluyen el módulo anidado `tmp/`. Una ejecución sin tests no acredita cobertura.
- `go vet` no sustituye un linter adicional cuando éste sea un gate requerido. No declarar herramientas, hooks o pipelines como disponibles sin configuración y ejecución verificables.
- La configuración de infraestructura de pruebas, análisis de carreras y auditoría de dependencias debe incorporarse cuando sus gates sean aplicables. Su ausencia no equivale a éxito.
- Revisar criterios, contratos, seguridad, alcance y documentación antes de entregar. Reportar comandos, resultados y pendientes; los gates obligatorios sin evidencia bloquean la entrega salvo excepción constitucional válida.
