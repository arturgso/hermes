package ai

import (
	"context"
	"fmt"
	"strings"

	"commitgen/internal/config"
	"commitgen/internal/prompts"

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
	templates, err := prompts.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load prompts: %w", err)
	}

	promptBuilder := strings.Builder{}
	promptBuilder.WriteString(cfg.Prompt)
	promptBuilder.WriteString("\n\n")

	appendRulesSection(&promptBuilder, "### OUTPUT RULES:", templates.OutputRules)

	detailInstruction, ok := templates.DetailLevelInstructions[detailLevel]
	if !ok {
		return "", fmt.Errorf("unsupported detail level %q", detailLevel)
	}
	promptBuilder.WriteString(detailInstruction)
	promptBuilder.WriteString("\n\n")

	languageInstruction, ok := templates.LanguageInstructions[language]
	if !ok {
		return "", fmt.Errorf("unsupported language %q", language)
	}
	promptBuilder.WriteString(languageInstruction)
	promptBuilder.WriteString("\n\n")

	appendRulesSection(&promptBuilder, "### CONTEXT HANDLING:", templates.ContextHandling)
	appendFormatSpecificationSection(&promptBuilder, templates.FormatSpecification)

	if history != "" {
		promptBuilder.WriteString(templates.GetRecentCommitHistoryHeader())
		promptBuilder.WriteString("\n")
		promptBuilder.WriteString(history)
		promptBuilder.WriteString("\n\n")
	}

	promptBuilder.WriteString(templates.GetGitDiffHeader())
	promptBuilder.WriteString("\n")
	promptBuilder.WriteString(diff)

	promptBuilder.WriteString("\n\n")
	promptBuilder.WriteString(templates.CriticalInstruction)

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

func appendRulesSection(builder *strings.Builder, title string, rules []string) {
	if len(rules) == 0 {
		return
	}

	builder.WriteString(title)
	builder.WriteString("\n")
	for _, rule := range rules {
		builder.WriteString("- ")
		builder.WriteString(rule)
		builder.WriteString("\n")
	}
	builder.WriteString("\n")
}

func appendFormatSpecificationSection(builder *strings.Builder, spec prompts.FormatSpec) {
	if spec.HeaderFormat == "" && len(spec.DescriptionRules) == 0 && len(spec.BodyRules) == 0 {
		return
	}

	builder.WriteString("### FORMAT SPECIFICATION:\n")
	if spec.HeaderFormat != "" {
		builder.WriteString("Header format: ")
		builder.WriteString(spec.HeaderFormat)
		builder.WriteString("\n")
	}

	if len(spec.DescriptionRules) > 0 {
		builder.WriteString("Description rules:\n")
		for _, rule := range spec.DescriptionRules {
			builder.WriteString("- ")
			builder.WriteString(rule)
			builder.WriteString("\n")
		}
	}

	if len(spec.BodyRules) > 0 {
		builder.WriteString("Body rules:\n")
		for _, rule := range spec.BodyRules {
			builder.WriteString("- ")
			builder.WriteString(rule)
			builder.WriteString("\n")
		}
	}
	builder.WriteString("\n")
}
