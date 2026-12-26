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
| `--version` | Muestra la versión |
| `--carpeta RUTA` | Busca proyectos solo en esa carpeta |

## Qué reconoce

No usa rutas configuradas: recorre la carpeta personal y los discos locales, y
reconoce cada proyecto por sus archivos.

- **Proyectos:** `.angular/cache`, `node_modules`, `dist`, `target` (Maven, Rust),
  `build` y `.gradle` (Gradle), `.next`, `.nuxt`, `.turbo`, `.parcel-cache`.
- **Servidores Java:** Tomcat, WildFly, Payara/GlassFish, Jetty y temporales de
  Spring Boot. Nunca aplicaciones, datos ni configuración.
- **Herramientas:** npm, Yarn, pip, Gradle, Maven, Electron, Playwright, Go.
- **Navegadores:** caché de Chrome, Chromium, Edge, Brave y Firefox, si están
  cerrados. Vienen sin marcar. Nunca historial, contraseñas ni sesiones.
- **Sistema:** papelera, apt, dnf y registros en Linux; temporales, informes de
  fallos, caché de DirectX y papelera en Windows.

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

## Compilar

Con Go 1.27 o superior: `./compilar.sh`. Los ejecutables quedan en `dist/`.
Tests: `go test .`

## Versiones

Cada PR mergeado a `main` corre los tests y publica una versión nueva con los
ejecutables. El número sale de los commits: `feat:` sube la menor (1.1.0),
`feat!:` la mayor (2.0.0) y cualquier otro el parche (1.0.1).
