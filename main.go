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
	// 1. Recibir la tarea desde la consola
	tareaPtr := flag.String("task", "", "La tarea que el agente debe ejecutar")
	flag.Parse()

	if *tareaPtr == "" {
		fmt.Println("Error: Debes proporcionar una tarea.")
		fmt.Println("Uso: go run main.go -task \"tu instrucción aquí\"")
		os.Exit(1)
	}
	tarea := *tareaPtr

	// 2. Cargar configuración
	_ = godotenv.Load()
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: GEMINI_API_KEY no está configurada")
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatalf("Error creando el cliente: %v", err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")

	promptBase := "Instrucción estricta: Eres un agente CLI. Responde ÚNICAMENTE con código Bash ejecutable dentro de bloques de tres comillas invertidas. Cero explicaciones.\n\nTarea: " + tarea

	maxIntentos := 3
	promptActual := promptBase

	// 3. Bucle CodeAct
	for intento := 1; intento <= maxIntentos; intento++ {
		fmt.Printf("\n--- Intento %d de %d ---\n", intento, maxIntentos)
		fmt.Printf("Analizando la tarea: '%s'...\n", tarea)

		resp, err := model.GenerateContent(ctx, genai.Text(promptActual))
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
		fmt.Println("Ejecutando script...")

		cmd := exec.Command("bash", "-c", scriptBash)
		salida, errCmd := cmd.CombinedOutput()
		salidaStr := strings.TrimSpace(string(salida))

		if errCmd != nil {
			fmt.Printf("❌ Falló la ejecución: %v\nDetalle: %s\n", errCmd, salidaStr)
			promptActual = fmt.Sprintf("%s\n\nTu script anterior falló con este error:\n%s\nPor favor, corrige el código Bash y devuelve solo el nuevo código.", promptBase, salidaStr)
		} else {
			fmt.Printf("✅ ¡Ejecución exitosa!\n")
			if salidaStr != "" {
				fmt.Printf("Salida: %s\n", salidaStr)
			}
			break
		}

		if intento == maxIntentos {
			fmt.Println("Se alcanzó el límite de intentos. La tarea no se completó.")
		}
	}
}
