// TURBO GCP Proxy: recibe websocket en Cloud Run (dominio *.run.app)
// y lo pasa tal cual a tu servidor (OVH / CloudCone).
//
// Variables de entorno:
//
//	TARGET_HOST    IP o dominio de tu servidor (obligatoria)
//	BACKEND_PORT   puerto websocket de tu servidor (defecto 8880)
//	SSH_PORT       puerto para /ssh y cualquier otra ruta (defecto BACKEND_PORT)
//	VLESS_PORT     puerto para /vless     (defecto BACKEND_PORT)
//	VMESS_PORT     puerto para /vmess     (defecto BACKEND_PORT)
//	TROJAN_PORT    puerto para /trojan-ws (defecto BACKEND_PORT)
//	SS_PORT        puerto para /ss-ws     (defecto BACKEND_PORT)
//	PATH_PREFIX    prefijo secreto opcional, ej. /turbo123
//	               (las rutas quedan /turbo123/vless, etc.)
//	PORT           puerto de escucha (Cloud Run lo pone solo, defecto 8080)
package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

var (
	targetHost = env("TARGET_HOST", "")
	backend    = env("BACKEND_PORT", "8880")
	pathPrefix = strings.TrimSuffix(env("PATH_PREFIX", ""), "/")
	routePorts = map[string]string{}
)

func init() {
	routePorts["/ssh"] = env("SSH_PORT", backend)
	routePorts["/vless"] = env("VLESS_PORT", backend)
	routePorts["/vmess"] = env("VMESS_PORT", backend)
	routePorts["/trojan-ws"] = env("TROJAN_PORT", backend)
	routePorts["/ss-ws"] = env("SS_PORT", backend)
}

// puertoPara devuelve el puerto del servidor según la ruta pedida.
// Cualquier ruta desconocida va al puerto SSH (así el payload
// GET /[path] con el código que sea también llega).
func puertoPara(path string) (string, bool) {
	if pathPrefix != "" {
		if path != pathPrefix && !strings.HasPrefix(path, pathPrefix+"/") {
			return "", false
		}
		path = strings.TrimPrefix(path, pathPrefix)
		if path == "" {
			path = "/ssh"
		}
	}
	for ruta, puerto := range routePorts {
		if path == ruta || strings.HasPrefix(path, ruta+"/") || strings.HasPrefix(path, ruta+"?") {
			return puerto, true
		}
	}
	return routePorts["/ssh"], true
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || r.URL.Path == "/health" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "TURBO GCP Proxy activo")
		return
	}
	if targetHost == "" {
		http.Error(w, "Falta TARGET_HOST", http.StatusServiceUnavailable)
		return
	}
	puerto, ok := puertoPara(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "Se requiere websocket", http.StatusUpgradeRequired)
		return
	}

	// Conectar con tu servidor.
	destino := net.JoinHostPort(targetHost, puerto)
	backendConn, err := net.DialTimeout("tcp", destino, 15*time.Second)
	if err != nil {
		log.Printf("sin conexion a %s: %v", destino, err)
		http.Error(w, "Servidor no alcanzable", http.StatusBadGateway)
		return
	}
	defer backendConn.Close()

	// Reenviar la petición original (método, ruta y cabeceras websocket).
	// Solo se cambia el Host por el de tu servidor.
	r2 := r.Clone(r.Context())
	r2.Host = destino
	r2.RequestURI = ""
	// Quitar cabeceras que pone Google y que estorban al websocket.
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Proto", "X-Forwarded-Host", "Forwarded", "Via"} {
		r2.Header.Del(h)
	}
	if err := r2.Write(backendConn); err != nil {
		http.Error(w, "Error al enviar al servidor", http.StatusBadGateway)
		return
	}

	// Tomar el control de la conexión del cliente y copiar en ambos sentidos.
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Upgrade no soportado", http.StatusInternalServerError)
		return
	}
	clientConn, clientBuf, err := hijacker.Hijack()
	if err != nil {
		return
	}
	defer clientConn.Close()

	// Lo que el cliente ya haya mandado en el búfer va primero.
	if clientBuf.Reader.Buffered() > 0 {
		if _, err := io.CopyN(backendConn, clientBuf, int64(clientBuf.Reader.Buffered())); err != nil {
			return
		}
	}

	done := make(chan struct{}, 2)
	go func() { io.Copy(backendConn, clientConn); done <- struct{}{} }()
	go func() { io.Copy(clientConn, backendConn); done <- struct{}{} }()
	<-done
}

func main() {
	port := env("PORT", "8080")
	if targetHost == "" {
		log.Println("AVISO: falta TARGET_HOST, pon la IP de tu servidor en las variables")
	}
	log.Printf("TURBO GCP Proxy escuchando en :%s -> %s (ssh=%s vless=%s vmess=%s trojan=%s ss=%s)",
		port, targetHost, routePorts["/ssh"], routePorts["/vless"],
		routePorts["/vmess"], routePorts["/trojan-ws"], routePorts["/ss-ws"])
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: http.HandlerFunc(handler),
		// Sin timeouts de lectura/escritura: el websocket vive horas.
		ReadHeaderTimeout: 30 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
