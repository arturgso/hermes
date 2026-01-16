package ai

import (
	"context"
	"fmt"
	"strings"

	"commitgen/internal/config"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func GenerateCommitMessage(ctx context.Context, diff string, history string, cfg *config.Config) (string, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(cfg.GoogleAPIKey))
	if err != nil {
		return "", fmt.Errorf("failed to create gemini client: %w", err)
	}
	defer client.Close()

	model := client.GenerativeModel(cfg.Model)
	
	// Prepare the prompt
	promptBuilder := strings.Builder{}
	promptBuilder.WriteString(cfg.Prompt)
	promptBuilder.WriteString("\n\n")
	
	if history != "" {
		promptBuilder.WriteString("### RECENT COMMIT HISTORY (For Context):\n")
		promptBuilder.WriteString(history)
		promptBuilder.WriteString("\n\n")
	}

	promptBuilder.WriteString("### GIT DIFF TO ANALYZE:\n")
	promptBuilder.WriteString(diff)

	resp, err := model.GenerateContent(ctx, genai.Text(promptBuilder.String()))
	if err != nil {
		return "", fmt.Errorf("gemini generation error: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response from AI")
	}

	// Extract text from the first candidate
	var result strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			result.WriteString(string(txt))
		}
	}

	return strings.TrimSpace(result.String()), nil
}
