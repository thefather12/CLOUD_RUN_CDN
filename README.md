# TURBO GCP Proxy

Proxy websocket para Google Cloud Run: Google te da un dominio
`*.run.app` y el contenedor pasa la conexión websocket a tu servidor
(OVH / CloudCone). Es el truco del `gcp_host`: el payload llama al
`run.app` y la conexión verdadera termina en tu servidor.

## Rutas
- `/ssh` → puerto websocket SSH de tu servidor
- `/vless`, `/vmess`, `/trojan-ws`, `/ss-ws` → inbounds WS de Xray
- cualquier otra ruta (ej. `/sv001`) → también va al puerto SSH

## Variables de entorno (en Cloud Run)
| Variable | Qué es |
|---|---|
| `TARGET_HOST` o `DHOST` | IP o dominio de tu servidor (obligatoria; `DHOST` es el alias del script XRAYPRO) |
| `BACKEND_PORT` o `DPORT` | Puerto de tu servidor (defecto `8880`; `DPORT=22` = SSH directo, puente crudo) |
| `SSH_PORT` / `VLESS_PORT` / `VMESS_PORT` / `TROJAN_PORT` / `SS_PORT` | Puerto por ruta, si difieren |
| `PATH_PREFIX` | Prefijo secreto opcional, ej. `/turbo123` |

## Desplegar desde GitHub
Cloud Run → Crear servicio → **Conectar repositorio** → elige este repo,
rama `main`, tipo de compilación **Dockerfile** (está en la raíz).
Permitir invocaciones no autenticadas, instancias mínimas `0`,
máximas `1`, tiempo de espera `3600`. Guía completa en
`GUIA_CLOUD_RUN.txt`.

## v2 — igual al proxy del script XRAYPRO (Herramientas > 12)
El servicio creado desde el script (`langeles-cdn`, us-west1) funcionó en
Claro SV. Esta v2 deja el contenedor de GitHub idéntico a ese: acepta
`DHOST`/`DPORT` además de `TARGET_HOST`/`BACKEND_PORT`, y con `DPORT=22`
hace puente crudo a SSH directo.

Ajustes de despliegue que usa el script y conviene copiar:
público (sin autenticación), puerto 8080, timeout 3600, concurrencia 100,
memoria 1 Gi, CPU 2, instancias mín. 0 / máx. 1, `DHOST=<IP servidor>`,
`DPORT=8880` (WebSocket XRAYPRO). Región recomendada: **us-west1**.
