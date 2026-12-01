package main

import (
	"context"
	"fmt"
	"log"
	"time"
	"os"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	key := os.Getenv("GOOGLE_API_KEY")
	client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: key})
	if err != nil {
		log.Fatal(err)
	}

	input := interactions.NewInteractionsInput("Explain how AI works in a few words.")

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{
		Body: operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
			Model: interactions.Model("gemini-3.5-flash-lite"),
			Input: &input,
		}),
	})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	} else {
		fmt.Println("no output text returned")
	}
}