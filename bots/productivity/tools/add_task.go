package tools

import (
	"fmt"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

func handlerAddTaskTool(_ agent.Context, task Task) (string, error) {
	localTasks = append(localTasks, task)

	return fmt.Sprintf("He creado la tarea %s", task.Name), nil
}

func AddTaskTool() tool.Tool {
	tool, err := functiontool.New(
		functiontool.Config{
			Name:        "add_tasks_tool",
			Description: "Add user task.",
		},
		handlerAddTaskTool,
	)
	if err != nil {
		panic(err)
	}

	return tool
}
