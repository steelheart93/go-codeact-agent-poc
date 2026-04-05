package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"google.golang.org/api/option"
)

// extractBash parses the LLM response and isolates the executable bash code.
func extractBash(text string) string {
	pattern := "(?s)\\x60\\x60\\x60(?:bash|sh)?\n(.*?)\n?\\x60\\x60\\x60"
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(text)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return strings.TrimSpace(text)
}

// executeScript runs the bash script on the local system and returns its output.
func executeScript(script string) (string, error) {
	cmd := exec.Command("bash", "-c", script)
	output, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(output)), err
}

// getLLMResponse sends a prompt to the model and returns the raw text response.
func getLLMResponse(ctx context.Context, model *genai.GenerativeModel, prompt string) (string, error) {
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", err
	}

	var llmResponse string
	for _, cand := range resp.Candidates {
		if cand.Content != nil && len(cand.Content.Parts) > 0 {
			llmResponse = fmt.Sprintf("%v", cand.Content.Parts[0])
			break
		}
	}
	return llmResponse, nil
}

func main() {
	// 1. Parse command line arguments
	taskPtr := flag.String("task", "", "The task the agent should execute")
	flag.Parse()

	if *taskPtr == "" {
		fmt.Println("Error: You must provide a task.")
		fmt.Println("Usage: go run main.go -task \"your instruction here\"")
		os.Exit(1)
	}
	task := *taskPtr

	// 2. Load environment variables
	_ = godotenv.Load()
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: GEMINI_API_KEY is not set. Please check your .env file.")
	}

	// 3. Initialize Gemini Client
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatalf("Error creating client: %v", err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")

	// 4. Define the CodeAct logic
	promptBase := "Strict instruction: You are a CLI agent. Respond ONLY with executable Bash code inside triple backticks. Zero explanations.\n\nTask: " + task
	maxAttempts := 3
	currentPrompt := promptBase

	// 5. CodeAct Execution and Feedback Loop
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		fmt.Printf("\n--- Attempt %d of %d ---\n", attempt, maxAttempts)
		fmt.Printf("Analyzing task: '%s'...\n", task)

		// Fetch script from LLM
		rawResponse, err := getLLMResponse(ctx, model, currentPrompt)
		if err != nil {
			log.Fatalf("Error generating content: %v", err)
		}

		bashScript := extractBash(rawResponse)
		fmt.Println("Executing script...")

		// Execute natively
		output, execErr := executeScript(bashScript)

		if execErr != nil {
			fmt.Printf("❌ Execution failed: %v\nDetails: %s\n", execErr, output)
			// Construct feedback loop
			currentPrompt = fmt.Sprintf("%s\n\nYour previous script failed with this error:\n%s\nPlease fix the Bash code and return ONLY the new code.", promptBase, output)
		} else {
			fmt.Printf("✅ Execution successful!\n")
			if output != "" {
				fmt.Printf("Output: %s\n", output)
			}
			break // Exit loop on success
		}

		if attempt == maxAttempts {
			fmt.Println("Max attempts reached. Task could not be completed.")
		}
	}
}
