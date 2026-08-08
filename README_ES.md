# First Agent

Proyecto de ejemplo que demuestra cómo construir agentes de IA multi-rol usando [ADK (Agent Development Kit)](https://github.com/google/adk-go) en Go.

## ¿Qué es ADK?

ADK es un framework de Google para desarrollar agentes de inteligencia artificial que pueden usar herramientas (tools), delegar a sub-agentes y ejecutarse en modo conversacional o como API. En este proyecto, los agentes se construyen con `llmagent.New`, reciben un prompt de instrucción, herramientas y opcionalmente sub-agentes a los que delegan tareas específicas.

### Agentes incluidos

| Agente | Descripción | Herramientas | Sub-agentes |
|---|---|---|---|
| `weather_time_agent` | Responde preguntas sobre hora y clima | `time_tool`, `weather_tool` | — |
| `productivity_agent` | Asistente de productividad que delega | — | `tasks_agent`, `bills_agent` |
| `tasks_agent` | Gestión de tareas | `add_task_tool`, `get_tasks_tool` | — |
| `bills_agent` | Gestión de facturas | `add_bill_tool`, `get_bills_tool` | — |

Los datos se almacenan en memoria (`localTasks` y `localBills`) — se pierden al reiniciar.

## Requisitos

- Go 1.26+
- Una clave de API de OpenAI

## Configuración

1. Copia el archivo `.env.example` (si existe) o crea `.env`:

```bash
cp .env.example .env
```

2. Edita `.env` y agrega tu clave de OpenAI:

```
OPENAI_API_KEY=sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

La carga del `.env` se realiza con `godotenv` en `main.go`. Si la variable no está definida, la aplicación se detendrá con un error.

## Uso

El proyecto utiliza el *launcher* completo de ADK (`full.NewLauncher`), que expone subcomandas para ejecutar el servidor web, la interfaz de chat y la API.

### Comandos disponibles

```bash
# Inicia todos los servicios: web, webui y api
go run main.go web webui api

# Inicia solo el servidor web
go run main.go web

# Inicia solo la interfaz de chat webui
go run main.go webui

# Inicia solo la API REST
go run main.go api
```

## Estructura del proyecto

```
.
├── main.go                            # Punto de entrada: carga .env y registra agentes
├── model/
│   └── model.go                       # Configuración del modelo LLM (gpt-4o-mini)
├── bots/
│   ├── time/
│   │   ├── time_bot.go                # Agente weather_time_agent
│   │   └── time_agent.md              # Prompt del agente
│   └── productivity/
│       ├── productivity_bot.go        # Agente principal de productividad
│       ├── agents/
│       │   ├── task.go                # Sub-agente tasks_agent
│       │   └── bill.go                # Sub-agente bills_agent
│       ├── tools/
│       │   ├── local_data.go          # Modelos y datos en memoria
│       │   ├── add_task.go
│       │   ├── get_tasks.go
│       │   ├── add_bill.go
│       │   └── get_bills.go
│       └── prompts/
│           ├── productivity_bot.md
│           ├── task_agent.md
│           └── bill_agent.md
├── .env                               # Variables de entorno (no compartir)
├── go.mod
└── go.sum
```

## Dependencias

- `google.golang.org/adk/v2` — Framework ADK en Go
- `github.com/achetronic/adk-utils-go` — Utilidades para ADK (cliente OpenAI)
- `github.com/joho/godotenv` — Carga de variables de entorno desde `.env`
- `github.com/openai/openai-go/v3` — SDK de OpenAI

Instálalas con:

```bash
go mod tidy
```
