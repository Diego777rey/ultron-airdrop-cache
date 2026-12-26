# Ultron Airdrop Cache

Encuentra cachés, dependencias y compilaciones viejas, muestra cuánto ocupa cada
una y las borra con un click. Un solo ejecutable, sin instalar nada más.
Funciona en Windows, Debian y Fedora (64 bits).

## Uso

Abrí el ejecutable. Analiza solo, muestra la lista con lo recomendado ya marcado
y borra al apretar **Limpiar**. Nada se borra antes de ese click. El borrado es
definitivo: no pasa por la papelera.

En Linux, si no abre con doble click: `chmod +x ultron-airdrop-cache-linux`.

| Opción | Qué hace |
|---|---|
| `--listar` | Muestra lo encontrado sin borrar nada |
| `--limpiar` | Borra lo recomendado **sin preguntar** (sirve para programarlo) |
| `--dias N` | Días sin tocar un proyecto para considerarlo viejo (30) |
| `--carpeta RUTA` | Busca proyectos solo en esa carpeta |

## Qué reconoce

No usa rutas configuradas: recorre la carpeta personal y los discos locales, y
reconoce cada proyecto por sus archivos.

- **Proyectos:** `.angular/cache`, `node_modules`, `dist`, `target` (Maven, Rust),
  `build` y `.gradle` (Gradle), `.next`, `.nuxt`, `.turbo`, `.parcel-cache`.
- **Servidores Java:** Tomcat, WildFly, Payara/GlassFish, Jetty y temporales de
  Spring Boot. Nunca aplicaciones, datos ni configuración.
- **Herramientas:** npm, Yarn, pip, Gradle, Maven, Electron, Playwright, Go.
- **Sistema:** papelera, apt, dnf y registros en Linux; temporales, informes de
  fallos, caché de DirectX y papelera en Windows.

## Qué no toca

- Proyectos o servidores en uso.
- Carpetas con archivos guardados en git.
- El destino de los enlaces simbólicos y junctions.
- Unidades de red y programas instalados.

La papelera, el repositorio de Maven y todo lo dudoso se listan sin marcar.

## Compilar

Con Go 1.27 o superior: `./compilar.sh`. Los ejecutables quedan en `dist/`.
Tests: `go test .`
