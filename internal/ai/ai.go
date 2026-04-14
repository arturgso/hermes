package ai

import (
	"context"
	"fmt"
	"strings"

	"commitgen/internal/config"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func GenerateCommitMessage(ctx context.Context, diff string, history string, cfg *config.Config, detailLevel string, language string) (string, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(cfg.GoogleAPIKey))
	if err != nil {
		return "", fmt.Errorf("failed to create gemini client: %w", err)
	}
	defer client.Close()

	model := client.GenerativeModel(cfg.Model)

	promptBuilder := strings.Builder{}
	promptBuilder.WriteString(cfg.Prompt)
	promptBuilder.WriteString("\n\n")

	switch detailLevel {
	case "Short (just header)":
		promptBuilder.WriteString("The user wants a SHORT message. Provide only the single-line header (type: description).\n")
	case "Standard (header + concise body)":
		promptBuilder.WriteString("The user wants a STANDARD message. Provide a header and a concise list of major changes as body.\n")
	case "Detailed (header + detailed body)":
		promptBuilder.WriteString("The user wants a DETAILED message. Provide a header, a comprehensive body describing all changes and their rationale.\n")
	}
	promptBuilder.WriteString("\n")

	switch language {
	case "pt-BR":
		promptBuilder.WriteString("Write the commit message in Brazilian Portuguese (pt-BR). Keep the Conventional Commit type in English (feat, fix, docs, style, refactor, test, chore).\n\n")
	default:
		promptBuilder.WriteString("Write the commit message in English (en-US).\n\n")
	}

	if history != "" {
		promptBuilder.WriteString("### RECENT COMMIT HISTORY (For Context):\n")
		promptBuilder.WriteString(history)
		promptBuilder.WriteString("\n\n")
	}

	promptBuilder.WriteString("### GIT DIFF TO ANALYZE:\n")
	promptBuilder.WriteString(diff)

	promptBuilder.WriteString("\n\nCRITICAL: Do NOT use markdown bold markers (like **) in the output. The message must be plain text compatible with git logs.")

	resp, err := model.GenerateContent(ctx, genai.Text(promptBuilder.String()))
	if err != nil {
		return "", fmt.Errorf("gemini generation error: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response from AI")
	}

	var result strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			result.WriteString(string(txt))
		}
	}

	msg := strings.TrimSpace(result.String())
	msg = strings.ReplaceAll(msg, "**", "")

	return msg, nil
}
