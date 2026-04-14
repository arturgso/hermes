package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"commitgen/internal/ai"
	"commitgen/internal/config"
	"commitgen/internal/git"
	"commitgen/internal/ui"

	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "cgen",
		Short: "AI-powered commit message generator",
		Run:   run,
	}
	rootCmd.Flags().BoolP("interactive", "i", true, "Run interactive flow (set --interactive=false to disable)")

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

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	if !git.IsRepo() {
		fmt.Println("Error: Not a git repository.")
		os.Exit(1)
	}

	modified, err := git.GetModifiedFiles()
	if err != nil {
		fmt.Printf("Error getting status: %v\n", err)
		os.Exit(1)
	}

	if len(modified) == 0 {
		diff, _ := git.GetStagedDiff()
		if diff == "" {
			fmt.Println("Nothing to commit (working directory clean).")
			os.Exit(0)
		}
	} else {
		if cfg.StageAllFiles {
			if err := git.StageAll(); err != nil {
				fmt.Printf("Error staging files: %v\n", err)
				os.Exit(1)
			}
		} else if interactive {
			fmt.Printf("Found %d modified/untracked files.\n", len(modified))
			fmt.Print("Stage ALL files? [Y/n]: ")

			var input string
			fmt.Scanln(&input)
			if input == "" || input == "y" || input == "Y" {
				if err := git.StageAll(); err != nil {
					fmt.Printf("Error staging files: %v\n", err)
					os.Exit(1)
				}
			} else {
				selected, err := ui.SelectFiles(modified)
				if err != nil {
					fmt.Printf("Selection error: %v\n", err)
					os.Exit(1)
				}
				if len(selected) > 0 {
					if err := git.StageFiles(selected); err != nil {
						fmt.Printf("Error staging files: %v\n", err)
						os.Exit(1)
					}
				}
			}
		}
	}

	diff, err := git.GetStagedDiff()
	if err != nil {
		fmt.Printf("Error getting diff: %v\n", err)
		os.Exit(1)
	}
	if diff == "" {
		fmt.Println("No staged changes to commit.")
		os.Exit(0)
	}

	history, _ := git.GetLastCommits(3)

	detailLevel := cfg.DetailLevel
	language := cfg.Language
	if interactive {
		detailLevel, err = ui.SelectDetailLevel(cfg.DetailLevel)
		if err != nil {
			fmt.Printf("Detail level selection error: %v\n", err)
			os.Exit(1)
		}

		language, err = ui.SelectLanguage(cfg.Language)
		if err != nil {
			fmt.Printf("Language selection error: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Println("Generating commit message...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	msg, err := ai.GenerateCommitMessage(ctx, diff, history, cfg, detailLevel, language)
	if err != nil {
		fmt.Printf("Error generating message: %v\n", err)
		os.Exit(1)
	}

	if !interactive {
		if err := git.Commit(msg); err != nil {
			fmt.Printf("Git commit failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Commit successful!")
		return
	}

	action, finalMsg, err := ui.ConfirmCommit(msg)
	if err != nil {
		fmt.Println("Error reading input:", err)
		os.Exit(1)
	}

	if action == ui.ActionCommit {
		if err := git.Commit(finalMsg); err != nil {
			fmt.Printf("Git commit failed: %v\n", err)
			os.Exit(1)
		} else {
			fmt.Println("Commit successful!")
		}
	} else {
		fmt.Println("Commit canceled.")
	}
}
