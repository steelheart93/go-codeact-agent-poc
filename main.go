package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func main() {
	// 1. Validar que la API Key exista en el entorno
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: La variable de entorno GEMINI_API_KEY no está configurada. Ejecuta: export GEMINI_API_KEY='tu_clave'")
	}

	ctx := context.Background()

	// 2. Inicializar el cliente de Gemini
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatalf("Error creando el cliente: %v", err)
	}
	defer client.Close()

	// 3. Usamos el modelo Flash (ideal por velocidad y porque el nivel gratuito es muy generoso)
	model := client.GenerativeModel("gemini-1.5-flash")

	// 4. Enviar un prompt de prueba
	fmt.Println("Conectando con el LLM...")
	resp, err := model.GenerateContent(ctx, genai.Text("Hola, ¿estás vivo? Responde en una sola oración y dime tu nombre."))
	if err != nil {
		log.Fatalf("Error generando contenido: %v", err)
	}

	// 5. Imprimir la respuesta
	fmt.Println("\n--- Respuesta del LLM ---")
	for _, cand := range resp.Candidates {
		if cand.Content != nil {
			for _, part := range cand.Content.Parts {
				fmt.Printf("%v\n", part)
			}
		}
	}
	fmt.Println("-------------------------")
}
