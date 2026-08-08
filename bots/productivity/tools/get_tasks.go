package tools

import (
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

type TasksResponse struct {
	Tasks []Task `json:"tasks"`
}

func handlerGetTasksTool(ctx agent.Context, _ struct{}) (TasksResponse, error) {
	return TasksResponse{
		Tasks: localTasks,
	}, nil
}

func GetTasksTool() tool.Tool {
	tool, err := functiontool.New(
		functiontool.Config{
			Name:        "get_tasks_tool",
			Description: "Returns the user tasks.",
		},
		handlerGetTasksTool,
	)
	if err != nil {
		panic(err)
	}

	return tool
}
