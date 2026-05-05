# Dunobot TODO List

Este documento rastrea el progreso del desarrollo de Dunobot y las funcionalidades planificadas según las necesidades del proyecto.

## 👥 Administración de Usuarios

- [ ] Implementar sistema de asignación y revocación de roles dinámicos.
- [ ] Crear comandos de moderación básica (kick, ban, timeout/mute).
- [ ] Implementar un sistema de advertencias (warnings) con seguimiento de historial.
- [ ] Integrar una base de datos (SQLite/PostgreSQL) para persistir las configuraciones y estados de los usuarios especiales.
- [ ] Generar un sistema de registro (logs) de acciones administrativas realizadas por el bot.

## 📺 Gestión de Canales Especiales

- [ ] Crear comandos para configurar canales específicos (ej. canal de bienvenida, canal de auditoría/logs).
- [ ] Implementar un sistema de "Tickets" para soporte técnico privado dentro del servidor.
- [ ] Habilitar bloqueos de comandos por canal (forzar el uso de bots a un canal de `#comandos` específico).
- [ ] Funcionalidad para limpiar (purge) mensajes masivamente en canales temporales o de pruebas.

## 💻 Integración con APIs de Programación

- [x] Comando `/leetcode` para obtener problemas aleatorios.
- [ ] Integración con la API de GitHub para buscar repositorios, issues o perfiles de usuario.
- [ ] Integración con la API de StackOverflow para resolver dudas comunes directamente en el chat.
- [ ] Herramienta de evaluación de código (eval) integrada mediante APIs como Piston para ejecutar y probar código desde Discord.
- [ ] Búsqueda rápida de documentación de herramientas y lenguajes (GoDocs, MDN, DevDocs).
