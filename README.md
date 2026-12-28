# WebCheck

> Un proyecto pequeño para aprender Go construyendo algo útil.

WebCheck es un monitor web local que comprueba la disponibilidad de **YouTube, Wikipedia, Google y Amazon** desde un panel visual. Muestra si cada servicio responde, su código HTTP y el tiempo de respuesta.

Este proyecto ha sido creado con ayuda de un **agente de IA** como ejemplo sencillo y práctico para empezar a explorar Go. Está pensado para leerlo, ejecutarlo y modificarlo paso a paso.

![WebCheck](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-22c55e?style=flat-square)

## Qué incluye

- Interfaz web responsive, servida por el propio servidor Go.
- Botones para comprobar cada web individualmente.
- Comprobación paralela de todos los servicios.
- Estado `Online` o `No disponible`.
- Código HTTP y latencia de cada respuesta.
- API JSON sencilla para separar frontend y backend.
- Sin frameworks ni dependencias externas: solo la librería estándar de Go.

## Captura de la aplicación

La interfaz presenta un panel de disponibilidad con tarjetas por servicio, un resumen general y feedback visual durante cada comprobación.

## Requisitos

- Go 1.22 o superior.
- Un navegador web moderno.

## Ejecutar en local

Clona el repositorio y arranca el servidor:

```bash
git clone https://github.com/cblemke/webcheck-go.git
cd webcheck-go
go run .
```

Abre [http://localhost:8080](http://localhost:8080) en el navegador.

## Compilar un binario

Go puede empaquetar la aplicación en un único ejecutable:

```bash
go build -o webcheck .
./webcheck
```

En Windows, el binario generado tendrá normalmente extensión `.exe`.

## API disponible

| Endpoint | Descripción |
| --- | --- |
| `GET /api/sites` | Devuelve la lista de servicios monitorizados. |
| `GET /api/check?site=google` | Comprueba un servicio concreto. |
| `GET /api/check?site=all` | Comprueba todos los servicios en paralelo. |

Ejemplo:

```bash
curl "http://localhost:8080/api/check?site=all"
```

## Estructura del proyecto

```text
.
├── main.go              # Servidor HTTP, API y comprobaciones
├── go.mod               # Módulo y versión de Go
└── static/
    └── index.html       # Interfaz web
```

## Ideas para seguir aprendiendo

- Añadir más servicios desde la interfaz.
- Guardar un historial de latencias.
- Incorporar comprobaciones automáticas cada cierto intervalo.
- Persistir resultados en SQLite.
- Añadir tests para la API y las comprobaciones.
- Crear un endpoint de métricas para Prometheus.
- Añadir autenticación si se expone fuera del equipo local.

## Nota educativa

WebCheck es un ejemplo de aprendizaje, no un sistema de monitorización de producción. Las comprobaciones se ejecutan desde el equipo donde se lanza el servidor y dependen de su conexión de red.

## Licencia

Este proyecto se distribuye bajo la licencia MIT.
