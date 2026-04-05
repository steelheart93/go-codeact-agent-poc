# Local Filesystem CodeAct Agent

A simple, proof-of-concept CLI agent built in Go that follows the "Code-as-Action" (CodeAct) paradigm.

Instead of relying on predefined JSON schemas or text-based function calling, this agent interacts directly with the local filesystem by autonomously generating, executing, and refining Bash scripts to accomplish user-requested tasks.

## How it implements CodeAct

1. **Action through Code:** The agent receives a natural language prompt and generates a raw Bash script.
2. **Execution:** It executes the script natively using Go's `os/exec` package.
3. **Feedback Loop:** If the execution fails, the agent captures the `stderr`, feeds the exact error back to the LLM, and autonomously corrects its own code in a subsequent attempt (up to 3 retries).

## Requirements

- Go 1.20+
- A valid Gemini API Key (set in a `.env` file or as an environment variable)
- A Bash-compatible terminal

## Setup

1. Clone or extract the project.
2. Run `go mod tidy` to install dependencies.
3. Create a `.env` file in the root directory and add your API key:
   `GEMINI_API_KEY=your_api_key_here`

## Usage

Run the agent from the terminal passing the task via the `-task` flag:

```bash
go run main.go -task "Create a folder named backup and move all .txt files into it"
```
