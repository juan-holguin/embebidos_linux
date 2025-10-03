Resumen: Usé la IA para bosquejar el programa en Go, iteré para asegurar manejo de SIGTERM, fallback y pruebas de fallo.
Qué pedí: diseño de CLI, manejo de señales, formato de log, Makefile y unit file.
Qué acepté: estructura general y la función de timestamp con ms.
Qué modifiqué manualmente: añadí la detección "device explicitamente pasado -> fail fast", añadí flush+fsync tras escritura.
Validación: probé localmente con /dev/urandom, con --device inexistente (debe fallar), y con paths no escribibles (se verificó fallback).

# Reporte de uso de Inteligencia Artificial

## Herramienta utilizada
Para el desarrollo de este proyecto utilicé **ChatGPT (OpenAI GPT-5)** como asistente de programación y documentación.

---

## Actividades en las que utilicé IA

1. **Estructuración del proyecto**  
   - Pedí ayuda para organizar las carpetas del proyecto (`src`, `tests`, `systemd`, `ai`).
   - Esto me permitió seguir buenas prácticas de modularidad.

2. **Creación del Makefile**  
   - La IA me ayudó a generar un `Makefile` con reglas para compilar, limpiar y posteriormente añadir la regla `test`.

3. **Solución de errores de compilación**  
   - Cuando `make` falló por falta del compilador Go, la IA me explicó que debía instalar `golang-go` y repetir el proceso.

4. **Configuración de systemd**  
   - Con la ayuda de la IA aprendí cómo crear el archivo `assignment-sensor.service`, copiarlo a `/etc/systemd/system/` y usar `systemctl` para administrarlo.

5. **Documentación del proyecto**  
   - La IA me ayudó a generar este `README.md` y un `reflection.md` con conclusiones, así como este mismo reporte de IA.

---

## Aprendizajes gracias a la IA
- Comprendí mejor el flujo de trabajo de proyectos en Go.  
- Aprendí cómo funciona `systemd` en Linux y cómo desplegar un servicio.  
- Entendí la importancia de los tests automatizados y de mantener documentación clara.  

---

## Reflexión sobre el uso de la IA
La IA fue un apoyo valioso para acelerar mi trabajo, especialmente en momentos donde no conocía los comandos exactos o la estructura de ciertos archivos.  
Sin embargo, también confirmé que es necesario **validar y probar cada paso por mi cuenta**, ya que no todo se puede copiar sin entender.  

La IA me sirvió como **profesor guía**, pero el aprendizaje fue mío al ejecutar, corregir errores y comprobar que el sistema funcionara correctamente.

---

## Autor
- Juan Camilo Holguín Zuluaga
