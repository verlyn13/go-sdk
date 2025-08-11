package main

import (
	"context"
	"fmt"
	"log"
	"os"

	infisical "github.com/infisical/go-sdk"
)

func main() {
	// Create a new Infisical client
	ctx := context.Background()
	client := infisical.NewInfisicalClient(ctx, infisical.Config{
		SiteUrl: "https://app.infisical.com", // or your self-hosted URL
	})

	// Example: Authenticate with Universal Auth
	// You'll need to set these environment variables:
	// INFISICAL_CLIENT_ID
	// INFISICAL_CLIENT_SECRET
	clientId := os.Getenv("INFISICAL_CLIENT_ID")
	clientSecret := os.Getenv("INFISICAL_CLIENT_SECRET")

	if clientId == "" || clientSecret == "" {
		log.Fatal("Please set INFISICAL_CLIENT_ID and INFISICAL_CLIENT_SECRET environment variables")
	}

	// Authenticate
	_, err := client.Auth().UniversalAuthLogin(clientId, clientSecret)
	if err != nil {
		log.Fatalf("Authentication failed: %v", err)
	}

	fmt.Println("Successfully authenticated with Infisical!")

	// Example: List secrets from a project
	// You'll need to set these:
	// INFISICAL_PROJECT_ID
	// INFISICAL_ENVIRONMENT (e.g., "dev", "staging", "prod")
	projectId := os.Getenv("INFISICAL_PROJECT_ID")
	environment := os.Getenv("INFISICAL_ENVIRONMENT")
	
	if projectId == "" || environment == "" {
		fmt.Println("Set INFISICAL_PROJECT_ID and INFISICAL_ENVIRONMENT to test secret operations")
		return
	}

	// List secrets
	secrets, err := client.Secrets().List(infisical.ListSecretsOptions{
		ProjectID:   projectId,
		Environment: environment,
		SecretPath:  "/",
	})
	
	if err != nil {
		log.Printf("Failed to list secrets: %v", err)
		return
	}

	fmt.Printf("\nFound %d secrets in %s environment:\n", len(secrets), environment)
	for _, secret := range secrets {
		fmt.Printf("- %s: %s\n", secret.SecretKey, secret.SecretValue)
	}
}