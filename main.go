package main

import (
	"context"
	"first_agent/bots/productivity"
	"first_agent/bots/time"
	"log"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}

	timeAgent := time.GetBot()
	productivityAgent := productivity.GetBot()

	agentLoader, err := agent.NewMultiLoader(
		timeAgent,
		productivityAgent,
	)
	if err != nil {
		panic(err)
	}

	config := &launcher.Config{
		AgentLoader: agentLoader,
	}

	launcher := full.NewLauncher()

	if err := launcher.Execute(context.Background(), config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, launcher.CommandLineSyntax())
	}
}
