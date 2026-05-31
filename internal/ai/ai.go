package ai

import (
	"context"
	"fmt"
	"strings"

	"hermes/internal/prompts"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type Request struct {
	Diff        string
	History     string
	APIKey      string
	Model       string
	BasePrompt  string
	DetailLevel string
	Language    string
}

func GenerateCommitMessage(ctx context.Context, req Request) (string, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(req.APIKey))
	if err != nil {
		return "", fmt.Errorf("failed to create gemini client: %w", err)
	}
	defer client.Close()

	model := client.GenerativeModel(req.Model)
	templates, err := prompts.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load prompts: %w", err)
	}

	promptBuilder := strings.Builder{}
	promptBuilder.WriteString(req.BasePrompt)
	promptBuilder.WriteString("\n\n")

	appendRulesSection(&promptBuilder, "### OUTPUT RULES:", templates.OutputRules)

	detailInstruction, ok := templates.DetailLevelInstructions[req.DetailLevel]
	if !ok {
		return "", fmt.Errorf("unsupported detail level %q", req.DetailLevel)
	}
	promptBuilder.WriteString(detailInstruction)
	promptBuilder.WriteString("\n\n")

	languageInstruction, ok := templates.LanguageInstructions[req.Language]
	if !ok {
		return "", fmt.Errorf("unsupported language %q", req.Language)
	}
	promptBuilder.WriteString(languageInstruction)
	promptBuilder.WriteString("\n\n")

	appendRulesSection(&promptBuilder, "### CONTEXT HANDLING:", templates.ContextHandling)
	appendFormatSpecificationSection(&promptBuilder, templates.FormatSpecification)

	if req.History != "" {
		promptBuilder.WriteString(templates.GetRecentCommitHistoryHeader())
		promptBuilder.WriteString("\n")
		promptBuilder.WriteString(req.History)
		promptBuilder.WriteString("\n\n")
	}

	promptBuilder.WriteString(templates.GetGitDiffHeader())
	promptBuilder.WriteString("\n")
	promptBuilder.WriteString(req.Diff)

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
