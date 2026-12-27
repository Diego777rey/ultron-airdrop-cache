package reglas

import (
	"path/filepath"
	"regexp"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// servidoresJava reconoce un servidor instalado y agrega sus temporales.
// Se vacían las carpetas pero no se eliminan: Tomcat no arranca sin temp/.
func servidoresJava(c limpieza.Carpeta) (out []*limpieza.Item) {
	add := func(kind string, rels ...string) {
		for _, rel := range rels {
			it := limpieza.Fija(limpieza.CatJava, kind+" ("+rel+") · "+filepath.Base(c.Dir), filepath.Join(c.Dir, filepath.FromSlash(rel)), true, "")
			it.Root, it.Contents, it.Java = c.Dir, true, true
			out = append(out, it)
		}
	}
	n := c.Nombres
	switch {
	case n["conf"] && n["webapps"] && sistema.Exists(filepath.Join(c.Dir, "conf", "server.xml")):
		add("Tomcat", "work", "temp")
	case n["jboss-modules.jar"]:
		add("WildFly", "standalone/tmp", "domain/tmp")
	case n["config"] && sistema.Exists(filepath.Join(c.Dir, "config", "domain.xml")):
		add("Payara/GlassFish", "generated", "osgi-cache")
	case n["start.jar"] && n["work"] && n.Any("webapps", "start.d"):
		add("Jetty", "work")
	}
	return
}

var reJavaTmp = regexp.MustCompile(`^(tomcat\.\d+\.|tomcat\.\d+$|tomcat-docbase\.|jetty-\d|jetty-docbase\.|undertow\.\d+\.|undertow-docbase\.)`)

// temporalesJava son los que deja un Spring Boot que no se cerró bien.
func temporalesJava(e limpieza.Entorno) []*limpieza.Item {
	it := limpieza.Fija(limpieza.CatJava, "Temporales de Spring Boot y servidores embebidos", e.Tmp, true, "")
	it.Contents, it.Java, it.OlderThan, it.Filter = true, true, 24*time.Hour, reJavaTmp.MatchString
	return []*limpieza.Item{it}
}
