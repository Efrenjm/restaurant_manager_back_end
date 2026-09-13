# Documentación del backend

| Documento | Contenido |
| --- | --- |
| [Arquitectura](backend-architecture.md) | Módulos, dependencias y extracción de microservicios |
| [Contratos de API](api-contracts.md) | HTTP, datos, errores y compatibilidad |
| [Seguridad](security.md) | Identidad, permisos, aislamiento y datos sensibles |
| [Calidad de código](code-quality.md) | Pruebas, comprobaciones y criterios de entrega |

Aplicar junto con [AGENTS.md](../AGENTS.md) y la [constitución](../../.specify/memory/constitution.md). Mantener cada regla en un solo documento y enlazarla desde los demás.

Las estructuras y contratos descritos son reglas para nuevas implementaciones; no acreditan capacidades existentes. El módulo principal contiene Go, Gin y las rutas `/ping` y `/health`. La base de datos y el despliegue requieren decisiones explícitas antes de incorporarse.
