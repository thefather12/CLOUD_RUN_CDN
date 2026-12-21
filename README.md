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
| `TARGET_HOST` | IP o dominio de tu servidor (obligatoria) |
| `BACKEND_PORT` | Puerto websocket de tu servidor (defecto `8880`) |
| `SSH_PORT` / `VLESS_PORT` / `VMESS_PORT` / `TROJAN_PORT` / `SS_PORT` | Puerto por ruta, si difieren |
| `PATH_PREFIX` | Prefijo secreto opcional, ej. `/turbo123` |

## Desplegar desde GitHub
Cloud Run → Crear servicio → **Conectar repositorio** → elige este repo,
rama `main`, tipo de compilación **Dockerfile** (está en la raíz).
Permitir invocaciones no autenticadas, instancias mínimas `0`,
máximas `1`, tiempo de espera `3600`. Guía completa en
`GUIA_CLOUD_RUN.txt`.
