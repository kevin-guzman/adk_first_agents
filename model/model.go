package model

import (
	"errors"
	"os"

	"github.com/achetronic/adk-utils-go/genai/openai"
	"google.golang.org/adk/v2/model"
)

var m model.LLM

func GetModel() model.LLM {
	if m == nil {
		key := os.Getenv("OPENAI_API_KEY")
		if key == "" {
			panic(errors.New("No OPENAI_API_KEY provided"))
		}

		m = openai.New(openai.Config{
			APIKey:    key,
			ModelName: "gpt-4o-mini",
		})
	}

	return m
}
