package prompts

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

type Templates struct {
	BasePrompt              string            `json:"base_prompt"`
	OutputRules             []string          `json:"output_rules"`
	DetailLevelInstructions map[string]string `json:"detail_level_instructions"`
	LanguageInstructions    map[string]string `json:"language_instructions"`
	ContextHandling         []string          `json:"context_handling"`
	Headers                 Headers           `json:"headers"`
	FormatSpecification     FormatSpec        `json:"format_specification"`
	CriticalInstruction     string            `json:"critical_instruction"`

	// Backward compatibility with older prompts schema.
	RecentCommitHistoryHeader string `json:"recent_commit_history_header"`
	GitDiffHeader             string `json:"git_diff_header"`
}

type Headers struct {
	RecentCommitHistory string `json:"recent_commit_history"`
	GitDiff             string `json:"git_diff"`
}

type FormatSpec struct {
	HeaderFormat     string   `json:"header_format"`
	DescriptionRules []string `json:"description_rules"`
	BodyRules        []string `json:"body_rules"`
}

//go:embed prompts.json
var rawPrompts []byte

var (
	once      sync.Once
	cached    *Templates
	cachedErr error
)

func Load() (*Templates, error) {
	once.Do(func() {
		var t Templates
		if err := json.Unmarshal(rawPrompts, &t); err != nil {
			cachedErr = fmt.Errorf("failed to parse prompts JSON: %w", err)
			return
		}
		if err := t.validate(); err != nil {
			cachedErr = err
			return
		}
		cached = &t
	})

	if cachedErr != nil {
		return nil, cachedErr
	}
	return cached, nil
}

func DefaultBasePrompt() (string, error) {
	t, err := Load()
	if err != nil {
		return "", err
	}
	return t.BasePrompt, nil
}

func (t Templates) validate() error {
	if t.BasePrompt == "" {
		return fmt.Errorf("prompts JSON missing base_prompt")
	}
	if t.DetailLevelInstructions == nil || len(t.DetailLevelInstructions) == 0 {
		return fmt.Errorf("prompts JSON missing detail_level_instructions")
	}
	if t.LanguageInstructions == nil || len(t.LanguageInstructions) == 0 {
		return fmt.Errorf("prompts JSON missing language_instructions")
	}
	if t.GetRecentCommitHistoryHeader() == "" {
		return fmt.Errorf("prompts JSON missing headers.recent_commit_history")
	}
	if t.GetGitDiffHeader() == "" {
		return fmt.Errorf("prompts JSON missing headers.git_diff")
	}
	if t.CriticalInstruction == "" {
		return fmt.Errorf("prompts JSON missing critical_instruction")
	}
	return nil
}

func (t Templates) GetRecentCommitHistoryHeader() string {
	if t.Headers.RecentCommitHistory != "" {
		return t.Headers.RecentCommitHistory
	}
	return t.RecentCommitHistoryHeader
}

func (t Templates) GetGitDiffHeader() string {
	if t.Headers.GitDiff != "" {
		return t.Headers.GitDiff
	}
	return t.GitDiffHeader
}
