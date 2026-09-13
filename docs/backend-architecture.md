# Arquitectura del backend

## Modelo

- Comenzar con un backend modular y un despliegue. Extraer microservicios cuando exista un requisito documentado de despliegue, escalado o aislamiento independiente.
- Mantener Go y Gin. El módulo raíz y su `go.mod` definen las dependencias de la aplicación.
- `main.go` configura dependencias, rutas y ciclo de vida del servidor; no contiene reglas de negocio.
- Cada módulo posee sus casos de uso, reglas, persistencia y contratos públicos. No acceder directamente a la persistencia de otro módulo.
- Definir interfaces en el paquete consumidor cuando exista una frontera concreta que abstraer. No crear interfaces por cada estructura ni capas que sólo reenvíen llamadas.
- Los casos de uso y las reglas de negocio no dependen de Gin ni de tipos del driver de base de datos.

## Estructura de un módulo

Autenticación ilustra la organización; este esquema no autoriza modificar su implementación ni define endpoints existentes.

```text
backend/
  main.go
  go.mod
  go.sum
  internal/
    auth/
      service.go            # Casos de uso e interfaces consumidoras
      model.go              # Tipos e invariantes del módulo
      service_test.go
      http/
        handler.go          # Adaptación HTTP y DTOs
        handler_test.go
      persistence/
        repository.go       # Adaptador de almacenamiento
        repository_test.go
  docs/
```

Crear archivos y paquetes sólo cuando tengan una responsabilidad implementada. El punto de composición conecta el servicio con sus adaptadores.

## Comunicación y datos

- Dentro del proceso, comunicar módulos mediante operaciones públicas con entradas y salidas explícitas. No introducir HTTP entre módulos del mismo proceso.
- Mantener dependencias acíclicas. Las operaciones que coordinan varios módulos pertenecen a un caso de uso con responsable definido.
- Compartir sólo capacidades técnicas necesarias, como configuración y observabilidad; no crear un paquete global de modelos de negocio.
- Cada módulo es propietario de sus datos, aunque inicialmente compartan una base física. Los demás módulos acceden mediante su contrato.
- Definir la frontera transaccional de cada operación. No asumir transacciones distribuidas al separar servicios.
- Antes de elegir almacenamiento, documentar necesidades de consistencia, consultas, migraciones, respaldo y recuperación.

## Extracción de servicios

- Extraer por capacidad de negocio, no por tabla ni endpoint. No exigir correspondencia uno a uno con microfrontends.
- El servicio extraído tiene módulo Go, datos bajo su propiedad y build, despliegue y rollback independientes.
- Sustituir llamadas locales por un adaptador remoto que preserve el contrato público; definir tiempos de espera y tratamiento de fallos.
- Para operaciones entre servicios, definir consistencia, recuperación y compensación cuando corresponda. Añadir mensajería sólo cuando un requisito la necesite.
- Comprobar contratos, migración de datos, observabilidad y comportamiento ante caída del servicio antes de activar la extracción.
