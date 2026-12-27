<img src="internal/logo/logo.png" width="96" alt="">

# Ultron Airdrop Cache

Encuentra cachés, dependencias y compilaciones viejas, muestra cuánto ocupa cada
una y las borra con un click. Un solo ejecutable, sin instalar nada más.
Funciona en Windows, Debian y Fedora (64 bits).

## Descargar

En [Releases](https://github.com/Diego777rey/ultron-airdrop-cache/releases/latest)
está la última versión: `ultron-airdrop-cache-windows.exe` para Windows y
`ultron-airdrop-cache-linux` para Debian y Fedora.

## Uso

Abrí el ejecutable. Analiza solo, muestra la lista con lo recomendado ya marcado
y borra al apretar **Limpiar**. Nada se borra antes de ese click. El borrado es
definitivo: no pasa por la papelera.

En Linux, si no abre con doble click: `chmod +x ultron-airdrop-cache-linux`.

| Opción | Qué hace |
|---|---|
| `--listar` | Muestra lo encontrado sin borrar nada |
| `--limpiar` | Borra lo recomendado **sin preguntar** (sirve para programarlo) |
| `--dias N` | Marca `node_modules` y compilaciones solo si el proyecto lleva N días sin tocarse (30) |
| `--actualizar` | Instala la última versión publicada |
| `--version` | Muestra la versión |
| `--carpeta RUTA` | Busca proyectos solo en esa carpeta |

## Actualizaciones

**Buscar actualizaciones** muestra la versión instalada y, si hay una más nueva, la instala.
Además, al abrir la aplicación por primera vez queda un aviso automático: un
proceso que arranca con la sesión, consulta GitHub cada 6 horas y muestra una
notificación; al hacerle click, actualiza. Se apaga en esa misma pantalla.

Antes de reemplazar el ejecutable se comprueba su SHA-256 y que arranque. En
Linux también se agrega la aplicación al menú.

## Qué reconoce

No usa rutas configuradas: recorre la carpeta personal y los discos locales, y
reconoce cada proyecto por sus archivos.

- **Proyectos:** `.angular/cache`, `node_modules`, `dist`, `target` (Maven, Rust),
  `build` y `.gradle` (Gradle), `.next`, `.nuxt`, `.turbo`, `.parcel-cache`.
- **Agentes y editores:** caché de Cursor, Antigravity, Windsurf y VS Code, y
  versiones viejas de Claude Code y Cursor CLI. Nunca conversaciones.
- **Worktrees de git:** solo si no tienen cambios, archivos propios ignorados
  (como un `.env`) ni commits sin subir. Vienen marcados los que creó un agente
  (`.claude/worktrees/…`, `~/.cursor/worktrees/…`) y llevan 7 días quietos. La rama siempre se conserva.
- **Servidores Java:** Tomcat, WildFly, Payara/GlassFish, Jetty y temporales de
  Spring Boot. Nunca aplicaciones, datos ni configuración.
- **Herramientas:** npm, npx, nvm, SDKMAN, Yarn, pip, Gradle, Maven, Electron, Playwright, Go.
- **Navegadores:** caché de Chrome, Chromium, Edge, Brave y Firefox, si están
  cerrados. Vienen sin marcar. Nunca historial, contraseñas ni sesiones.
- **Contenedores:** imágenes de Docker y Podman sin usar, sin marcar. Nunca volúmenes.
- **Debian y Fedora:** papelera, paquetes descargados de `apt` y `dnf`, paquetes
  huérfanos de `apt` (sin marcar), informes de fallos, registros, y caché y
  componentes sin usar de Flatpak.
- **Windows:** papelera, temporales, descargas de Windows Update, informes de
  fallos, caché de DirectX y miniaturas (sin marcar: reinicia el Explorador).

## Qué no toca

- **Tu código y tus documentos.** De un proyecto solo borra lo que se vuelve a
  generar (`node_modules`, compilaciones, cachés), nunca el proyecto.
- Compilaciones con documentos o datos adentro (PDF, Excel, bases, certificados):
  se listan sin marcar.
- Proyectos o servidores en uso.
- Carpetas con archivos guardados en git.
- El destino de los enlaces simbólicos y junctions.
- Unidades de red y programas instalados.

El repositorio de Maven y todo lo dudoso se listan sin marcar. La papelera viene
marcada: todo lo que haya ahí, incluidos documentos y proyectos, se borra
definitivamente. Con `--limpiar` se saltea lo que pide contraseña, salvo como root.

## Organización del código

| Carpeta | Qué hay |
|---|---|
| `cmd/ultron` | Arranque y opciones de la línea de comandos |
| `internal/limpieza` | Motor: recorre, mide, protege y borra. No sabe qué busca |
| `internal/reglas` | Catálogo de lo que se limpia, un archivo por tema |
| `internal/sistema` | Lo propio de cada sistema operativo |
| `internal/actualizacion` | Versiones de GitHub, instalación y avisos |
| `internal/interfaz` | Ventana y su servidor local |

Los archivos terminados en `_linux.go` y `_windows.go` se compilan solo para ese
sistema. **Para agregar una limpieza** alcanza con escribir la regla en
`internal/reglas` y sumarla en `Todas()`, con su test.

## Compilar

Con Go 1.27 o superior: `./compilar.sh`. Los ejecutables quedan en `dist/`.
Tests: `go test ./...`

El ícono del `.exe` está en `cmd/ultron/logo_windows_amd64.syso`. Si cambia el logo:
`x86_64-w64-mingw32-windres internal/logo/logo.rc -O coff -o cmd/ultron/logo_windows_amd64.syso`

## Versiones

Cada PR mergeado a `main` corre los tests y publica una versión nueva con los
ejecutables. El número sale de los commits: `feat:` sube la menor (1.1.0),
`feat!:` la mayor (2.0.0) y cualquier otro el parche (1.0.1).
