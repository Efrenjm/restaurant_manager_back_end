# Seguridad del backend

## Identidad y permisos

- Autenticar identifica al solicitante; autorizar determina qué operación puede realizar. Comprobar ambas condiciones en cada operación protegida.
- Validar en servidor el acceso al restaurante y recurso solicitado. No confiar en roles, propietarios ni identificadores aportados por el cliente sin comprobarlos.
- Limitar consultas, mutaciones y cachés al contexto autorizado. Probar intentos de acceso entre restaurantes.
- Denegar acceso cuando no pueda verificarse identidad o autorización; no continuar con permisos por defecto.
- Usar autenticación sólo como ejemplo documental. Cambios de login, sesión, tokens o credenciales requieren alcance explícito y revisión de su contrato existente.

## Entradas y secretos

- Validar entradas externas, limitar cuerpos y archivos y usar parámetros del driver para consultas. No concatenar entradas en consultas ni comandos.
- Mantener credenciales y secretos fuera del repositorio y de las respuestas. No leer ni mostrar sus valores durante tareas de documentación o diagnóstico.
- No registrar contraseñas, tokens, cookies, cabeceras de autorización ni cuerpos completos con datos personales.
- En operaciones basadas en cookies, definir protección CSRF y atributos de cookie adecuados al flujo. CORS no sustituye autenticación, autorización ni protección CSRF.
- Los endpoints sensibles deben definir límites de solicitudes y mensajes que no revelen información que el solicitante no esté autorizado a conocer.

## Operación

- Propagar contexto y cancelación a llamadas de almacenamiento y servicios. Definir tiempos de espera y límites de recursos.
- Registrar errores con campos estructurados: operación, resultado e identificador de solicitud. No incluir datos sensibles para facilitar correlación.
- Separar diagnóstico interno de respuestas públicas. Los endpoints de salud no exponen configuración ni credenciales.
- Revisar vulnerabilidades y compatibilidad antes de añadir o actualizar dependencias. Un hallazgo bloqueante requiere corrección o excepción constitucional válida.
