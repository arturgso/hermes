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
		Use:   "commitgen",
		Short: "AI-powered commit message generator",
		Run:   run,
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) {
	// 1. Load Config
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// 2. Check Git Repo
	if !git.IsRepo() {
		fmt.Println("Error: Not a git repository.")
		os.Exit(1)
	}

	// 3. Check Status
	// If already staged, ask if user wants to use staged only?
	// For simplicity, let's always check modified files.
	
	// diffCached, _ := git.GetStagedDiff() // check if something is already staged
	
	modified, err := git.GetModifiedFiles()
	if err != nil {
		fmt.Printf("Error getting status: %v\n", err)
		os.Exit(1)
	}

	if len(modified) == 0 {
		// Check if something is staged
		diff, _ := git.GetStagedDiff()
		if diff == "" {
			fmt.Println("Nothing to commit (working directory clean).")
			os.Exit(0)
		}
		// Proceed with existing stage
	} else {
		// Ask user: Stage all?
		// Simple CLI interaction before bubbletea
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
			// Select files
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

	// 4. Get Diff
	diff, err := git.GetStagedDiff()
	if err != nil {
		fmt.Printf("Error getting diff: %v\n", err)
		os.Exit(1)
	}
	if diff == "" {
		fmt.Println("No staged changes to commit.")
		os.Exit(0)
	}

	// 5. Get History
	history, _ := git.GetLastCommits(3)

	// 6. Select Detail Level
	detailLevel, err := ui.SelectDetailLevel()
	if err != nil {
		fmt.Printf("Detail level selection error: %v\n", err)
		os.Exit(1)
	}

	// 7. Call AI
	fmt.Println("Generating commit message...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	msg, err := ai.GenerateCommitMessage(ctx, diff, history, cfg, detailLevel)
	if err != nil {
		fmt.Printf("Error generating message: %v\n", err)
		os.Exit(1)
	}

	// 8. Confirm
	action, finalMsg, err := ui.ConfirmCommit(msg)
	if err != nil {
		fmt.Println("Error reading input:", err)
		os.Exit(1)
	}

	if action == ui.ActionCommit {
		if err := git.Commit(finalMsg); err != nil {
			fmt.Printf("Git commit failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Commit successful!")
	} else {
		fmt.Println("Commit canceled.")
	}
}
