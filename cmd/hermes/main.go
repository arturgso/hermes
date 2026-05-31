package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"hermes/internal/ai"
	"hermes/internal/cache"
	"hermes/internal/git"
	"hermes/internal/prompts"
	"hermes/internal/ui"

	"github.com/spf13/cobra"
)

const (
	defaultModel       = "gemini-2.5-flash-lite"
	defaultDetailLevel = "Standard (header + concise body)"
	defaultLanguage    = "en-US"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "hermes",
		Short: "AI-powered commit message generator",
		Run:   run,
	}
	rootCmd.Flags().BoolP("interactive", "i", false, "Run interactive flow")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) {
	interactive, err := cmd.Flags().GetBool("interactive")
	if err != nil {
		fmt.Printf("Error reading flags: %v\n", err)
		os.Exit(1)
	}

	if !git.IsRepo() {
		fmt.Println("Error: Not a git repository.")
		os.Exit(1)
	}

	stageChanges(interactive)

	diff, err := git.GetStagedDiff()
	if err != nil {
		fmt.Printf("Error getting diff: %v\n", err)
		os.Exit(1)
	}
	if diff == "" {
		fmt.Println("No staged changes to commit.")
		os.Exit(0)
	}

	stagedFiles, err := git.GetStagedFiles()
	if err != nil {
		fmt.Printf("Error getting staged files: %v\n", err)
		os.Exit(1)
	}

	msg, reused, err := loadReusableMessage(stagedFiles, diff)
	if err != nil {
		fmt.Printf("Error reading cached commit message: %v\n", err)
		os.Exit(1)
	}

	if !reused {
		apiKey := os.Getenv("GOOGLE_API_KEY")
		if apiKey == "" {
			fmt.Println("Error: GOOGLE_API_KEY is required.")
			os.Exit(1)
		}

		basePrompt, err := prompts.DefaultBasePrompt()
		if err != nil {
			fmt.Printf("Error loading prompts: %v\n", err)
			os.Exit(1)
		}

		detailLevel := defaultDetailLevel
		language := defaultLanguage
		if interactive {
			detailLevel, err = ui.SelectDetailLevel(defaultDetailLevel)
			if err != nil {
				fmt.Printf("Detail level selection error: %v\n", err)
				os.Exit(1)
			}

			language, err = ui.SelectLanguage(defaultLanguage)
			if err != nil {
				fmt.Printf("Language selection error: %v\n", err)
				os.Exit(1)
			}
		}

		history, _ := git.GetLastCommits(3)

		fmt.Println("Generating commit message...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		msg, err = ai.GenerateCommitMessage(ctx, ai.Request{
			Diff:        diff,
			History:     history,
			APIKey:      apiKey,
			Model:       defaultModel,
			BasePrompt:  basePrompt,
			DetailLevel: detailLevel,
			Language:    language,
		})
		if err != nil {
			fmt.Printf("Error generating message: %v\n", err)
			os.Exit(1)
		}
	}

	finalMsg := msg
	if interactive {
		action, editedMsg, err := ui.ConfirmCommit(msg)
		if err != nil {
			fmt.Println("Error reading input:", err)
			os.Exit(1)
		}
		if action != ui.ActionCommit {
			fmt.Println("Commit canceled.")
			os.Exit(0)
		}
		finalMsg = editedMsg
	}

	if err := cache.Save(cache.NewEntry(finalMsg, stagedFiles, diff)); err != nil {
		fmt.Printf("Error saving commit message cache: %v\n", err)
		os.Exit(1)
	}

	if err := git.Commit(finalMsg); err != nil {
		fmt.Printf("Git commit failed: %v\n", err)
		fmt.Printf("Commit message saved at: %s\n", cache.Path())
		os.Exit(1)
	}

	if err := cache.Clear(); err != nil {
		fmt.Printf("Warning: commit succeeded, but cache cleanup failed: %v\n", err)
	}
	fmt.Println("Commit successful!")
}

func stageChanges(interactive bool) {
	modified, err := git.GetModifiedFiles()
	if err != nil {
		fmt.Printf("Error getting status: %v\n", err)
		os.Exit(1)
	}

	if len(modified) == 0 {
		return
	}

	if !interactive {
		if err := git.StageAll(); err != nil {
			fmt.Printf("Error staging files: %v\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Printf("Found %d modified/untracked files.\n", len(modified))
	fmt.Print("Stage ALL files? [Y/n]: ")

	var input string
	fmt.Scanln(&input)
	if input == "" || input == "y" || input == "Y" {
		if err := git.StageAll(); err != nil {
			fmt.Printf("Error staging files: %v\n", err)
			os.Exit(1)
		}
		return
	}

	selected, err := ui.SelectFiles(modified)
	if err != nil {
		fmt.Printf("Selection error: %v\n", err)
		os.Exit(1)
	}
	if len(selected) == 0 {
		return
	}
	if err := git.StageFiles(selected); err != nil {
		fmt.Printf("Error staging files: %v\n", err)
		os.Exit(1)
	}
}

func loadReusableMessage(stagedFiles []string, diff string) (string, bool, error) {
	entry, ok, err := cache.LoadMatching(stagedFiles, diff)
	if err != nil {
		return "", false, err
	}
	if !ok {
		return "", false, nil
	}

	fmt.Println("A cached commit message matches the currently staged changes:")
	fmt.Println("--------------------------------------------------")
	fmt.Println(entry.Message)
	fmt.Println("--------------------------------------------------")
	fmt.Print("Reuse this message? [Y/n]: ")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", false, err
	}

	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" || input == "y" || input == "yes" {
		return entry.Message, true, nil
	}
	return "", false, nil
}
