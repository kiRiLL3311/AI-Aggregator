package ai

import (
	"context"
	"fmt"

	"github.com/kiRiLL3311/AI-Aggregator/models"
	"google.golang.org/genai"
)

func CallGemini(req models.AIRequest, resp *models.AIResponse, responses []models.AIResponse) error {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		return err
	}

	// Build combined prompt for judge AI
	judgePrompt := "Analyze the following AI responses and provide a final summarized answer. Dont tell me whether response is strong or not just provide commplete finalyzed answer:\n\n"
	for i, r := range responses {
		judgePrompt += fmt.Sprintf("AI %d (%s): %s\n\n", i+1, r.Source, r.Content)
	}
	judgePrompt += fmt.Sprintf("Original user question: %s", req.Content)

	// Call Gemini to generate the final summarized answer
	result, err := client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		genai.Text(judgePrompt),
		nil,
	)
	if err != nil {
		return err
	}

	resp.Source = "Gemini-Judge"
	resp.Content = result.Text()

	fmt.Println("Gemini Judge response:", resp.Content)
	return nil
}
