package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/cli/go-gh/v2"
	"github.com/fatih/color"
)

type PR struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	Title  string `json:"title"`
}

type User struct {
	Login string `json:"login"`
}

type Comment struct {
	URL       string `json:"url"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	User      User   `json:"user"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	// 1. Get PR details
	pr, err := getPR()
	if err != nil {
		color.Red("Error: Could not find PR.")
		fmt.Println("Ensure you are in a git repository with a checked out PR branch, or provide a PR number/URL.")
		return err
	}

	color.Cyan("PR #%d: %s", pr.Number, pr.Title)
	color.HiBlack(pr.URL)
	fmt.Println("")

	color.Blue("Fetching comments...")

	// 2. Fetch comments
	comments, err := getComments(pr.Number)
	if err != nil {
		color.Red("Failed to fetch comments.")
		return err
	}

	if len(comments) == 0 {
		color.Green("No comments found.")
		return nil
	}

	fmt.Printf("Found %d comments.\n\n", len(comments))

	reader := bufio.NewReader(os.Stdin)
	var toDelete []Comment

	// Setup markdown renderer
	r, _ := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(80),
	)

	// 3. Iterate comments
	for i, comment := range comments {
		dateStr := comment.CreatedAt
		t, err := time.Parse(time.RFC3339, comment.CreatedAt)
		if err == nil {
			dateStr = t.Local().Format("2006-01-02 15:04:05")
		}

		color.HiBlack(strings.Repeat("=", 50))
		// Mimicking JS: `${chalk.yellow(`Comment ${i + 1}/${comments.length}`)} by ${chalk.bold(comment.user.login)} at ${date}`
		fmt.Printf("%s by %s at %s\n",
			color.YellowString("Comment %d/%d", i+1, len(comments)),
			color.New(color.Bold).Sprint(comment.User.Login),
			dateStr,
		)
		color.HiBlack(strings.Repeat("=", 50))

		rendered, err := r.Render(comment.Body)
		if err != nil {
			fmt.Println(comment.Body)
		} else {
			fmt.Print(rendered)
		}
		color.HiBlack(strings.Repeat("=", 50))

		quit := false
		for {
			fmt.Print(color.New(color.Bold).Sprint("Action? [d]elete / [S]kip / [q]uit: "))
			input, _ := reader.ReadString('\n')
			action := strings.TrimSpace(strings.ToLower(input))

			if action == "q" {
				fmt.Println("Bye.")
				quit = true
				break
			} else if action == "s" || action == "" {
				fmt.Println("Skipping...")
				break
			} else if action == "d" {
				toDelete = append(toDelete, comment)
				color.Red("Marked for deletion.")
				break
			}
		}

		if quit {
			break
		}
		fmt.Println("")
	}

	// 4. Delete comments
	if len(toDelete) > 0 {
		fmt.Println("")
		color.Blue("Deleting %d marked comments...", len(toDelete))

		var wg sync.WaitGroup
		errChan := make(chan error, len(toDelete))

		for _, c := range toDelete {
			wg.Add(1)
			go func(url string) {
				defer wg.Done()
				// gh api -X DELETE "{url}"
				_, _, err := gh.Exec("api", "-X", "DELETE", url)
				if err != nil {
					errChan <- err
				}
			}(c.URL)
		}
		wg.Wait()
		close(errChan)

		if len(errChan) > 0 {
			color.Red("Some deletions failed.")
		} else {
			color.Green("Deletions complete.")
		}

	} else {
		fmt.Println("No comments deleted.")
	}

	return nil
}

func getPR() (*PR, error) {
	// process.argv.slice(2) equivalent
	// In Go, os.Args[1:] are the arguments passed to the executable.
	// However, when running as a gh extension `gh delete-comments arg1 arg2`,
	// os.Args[0] is the binary, and os.Args[1:] are the arguments.
	args := os.Args[1:]

	ghArgs := []string{"pr", "view"}
	ghArgs = append(ghArgs, args...)
	ghArgs = append(ghArgs, "--json", "number,url,title")

	stdOut, _, err := gh.Exec(ghArgs...)
	if err != nil {
		return nil, err
	}

	var pr PR
	if err := json.Unmarshal(stdOut.Bytes(), &pr); err != nil {
		return nil, err
	}

	return &pr, nil
}

func getComments(prNumber int) ([]Comment, error) {
	// gh api "repos/{owner}/{repo}/issues/{number}/comments"
	// {owner} and {repo} are automatically resolved by gh api if we don't specify them,
	// assuming we are in the repo context.

	apiPath := fmt.Sprintf("repos/{owner}/{repo}/issues/%d/comments", prNumber)
	stdOut, _, err := gh.Exec("api", apiPath)
	if err != nil {
		return nil, err
	}

	var comments []Comment
	if err := json.Unmarshal(stdOut.Bytes(), &comments); err != nil {
		return nil, err
	}
	return comments, nil
}
