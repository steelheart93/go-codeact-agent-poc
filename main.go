package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"google.golang.org/api/option"
)

func extractBash(text string) string {
	patron := "(?s)\\x60\\x60\\x60(?:bash|sh)?\n(.*?)\n?\\x60\\x60\\x60"
	re := regexp.MustCompile(patron)
	matches := re.FindStringSubmatch(text)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return strings.TrimSpace(text)
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Aviso: No se encontró archivo .env, usando variables de entorno del sistema")
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: GEMINI_API_KEY no está configurada en el archivo .env")
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatalf("Error creando el cliente: %v", err)
	}
	defer client.Close()

	// Solución definitiva al 404: modelo universal
	model := client.GenerativeModel("gemini-pro")

	tarea := "Crea un archivo llamado agente_estuvo_aqui.txt y escribe 'Hola Mundo' dentro de él."

	promptCompleto := "Instrucción estricta: Eres un agente CLI. Responde ÚNICAMENTE con código Bash ejecutable dentro de bloques de tres comillas invertidas. Cero explicaciones.\n\nTarea: " + tarea

	fmt.Printf("Enviando tarea al LLM: '%s'\n", tarea)
	resp, err := model.GenerateContent(ctx, genai.Text(promptCompleto))
	if err != nil {
		log.Fatalf("Error generando contenido: %v", err)
	}

	var llmResponse string
	for _, cand := range resp.Candidates {
		if cand.Content != nil && len(cand.Content.Parts) > 0 {
			llmResponse = fmt.Sprintf("%v", cand.Content.Parts[0])
			break
		}
	}

	scriptBash := extractBash(llmResponse)

	fmt.Println("\n--- Código Bash Extraído ---")
	fmt.Println(scriptBash)
	fmt.Println("----------------------------")
}
