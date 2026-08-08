# First Agent

A sample project demonstrating how to build multi-agent AI systems using [ADK (Agent Development Kit)](https://github.com/google/adk-go) in Go.

## What is ADK?

ADK is Google's framework for developing AI agents that can use tools, delegate to sub-agents, and run conversationally or as an API. In this project, agents are built with `llmagent.New`, receive an instruction prompt, tools, and optionally sub-agents to which they delegate specific tasks.

### Agents

| Agent | Description | Tools | Sub-agents |
|---|---|---|---|
| `weather_time_agent` | Answers questions about time and weather | `time_tool`, `weather_tool` | — |
| `productivity_agent` | Productivity assistant that delegates | — | `tasks_agent`, `bills_agent` |
| `tasks_agent` | Task management | `add_task_tool`, `get_tasks_tool` | — |
| `bills_agent` | Bill management | `add_bill_tool`, `get_bills_tool` | — |

Data is stored in memory (`localTasks` and `localBills`) and is lost on restart.

## Requirements

- Go 1.26+
- An OpenAI API key

## Setup

1. Create a `.env` file:

```bash
touch .env
```

2. Add your OpenAI API key:

```
OPENAI_API_KEY=sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

The `.env` file is loaded with `godotenv` in `main.go`. If the key is missing, the application will panic.

## Usage

The project uses ADK's full launcher (`full.NewLauncher`), which exposes subcommands to run the web server, the chat UI, and the API.

### Available commands

```bash
# Start all services: web, webui, and api
go run main.go web webui api

# Start only the web server
go run main.go web

# Start only the web chat UI
go run main.go webui

# Start only the REST API
go run main.go api
```

## Project structure

```
.
├── main.go                            # Entry point: loads .env and registers agents
├── model/
│   └── model.go                       # LLM configuration (gpt-4o-mini)
├── bots/
│   ├── time/
│   │   ├── time_bot.go                # weather_time_agent
│   │   └── time_agent.md              # Agent prompt
│   └── productivity/
│       ├── productivity_bot.go        # Main productivity agent
│       ├── agents/
│       │   ├── task.go                # tasks_agent sub-agent
│       │   └── bill.go                # bills_agent sub-agent
│       ├── tools/
│       │   ├── local_data.go          # Models and in-memory data
│       │   ├── add_task.go
│       │   ├── get_tasks.go
│       │   ├── add_bill.go
│       │   └── get_bills.go
│       └── prompts/
│           ├── productivity_bot.md
│           ├── task_agent.md
│           └── bill_agent.md
├── .env                               # Environment variables (do not share)
├── go.mod
└── go.sum
```

## Dependencies

- `google.golang.org/adk/v2` — ADK framework for Go
- `github.com/achetronic/adk-utils-go` — ADK utilities (OpenAI client)
- `github.com/joho/godotenv` — Loads env vars from `.env`
- `github.com/openai/openai-go/v3` — OpenAI SDK

Install with:

```bash
go mod tidy
```
