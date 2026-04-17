package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/kiRiLL3311/AI-Aggregator/models"
)

func CallGroq(req models.AIRequest, resp *models.AIResponse) error {

	// Retrieve API key from environment variables

	apiKey := os.Getenv("GROQ_API_KEY")

	// If the key is missing, fail early
	if apiKey == "" {
		return fmt.Errorf("GROQ_API_KEY not set")
	}

	//  Endpoint for Groq's OpenAI-compatible chat API
	url := "https://api.groq.com/openai/v1/chat/completions" // Check for relevance

	// Build request payload
	// We use map because JSON can contain mixed types
	body := map[string]interface{}{
		"model": "llama-3.3-70b-versatile", // Large, high-quality model; Check for relevance

		// Chat format: array of messages (role + content)
		// This is REQUIRED by modern LLM APIs (not "prompt")
		"messages": []map[string]string{
			{
				"role":    "user",      // Role defines speaker
				"content": req.Content, // Actual user input
			},
		},

		// Limits output size (controls cost + latency)
		"max_tokens": 512,
	}

	// Convert struct/map → JSON ([]byte)
	// HTTP requests require raw bytes, not Go structs
	jsonData, err := json.Marshal(body)
	if err != nil {
		return err // Fail if serialization fails
	}

	// Create HTTP POST request
	// bytes.NewBuffer wraps []byte into an io.Reader (required by HTTP client)
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	// Attach authentication header (Bearer token)
	// This is how the API identifies your account
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	// Tell server we're sending JSON
	httpReq.Header.Set("Content-Type", "application/json")

	// Create HTTP client
	// You can customize timeouts here in production
	client := &http.Client{}

	// Send request over the network
	res, err := client.Do(httpReq)
	if err != nil {
		return err // Network failure, DNS issue, etc
	}

	// Ensure response body is closed (prevents memory leaks)
	defer res.Body.Close()

	// Read entire response body into memory
	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	// Debug: print raw JSON response from Groq
	fmt.Println("Raw Groq response:", string(respBody))

	// Define expected response structure (partial parsing)
	// We only care about choices -> message -> content
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	// Convert JSON to Go struct
	// If structure mismatches, this will fail
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return fmt.Errorf("parse error: %w, body: %s", err, string(respBody))
	}

	// Extract actual AI response.
	if len(parsed.Choices) > 0 {
		resp.Content = parsed.Choices[0].Message.Content
	} else {
		// Edge case: API returned no choices (e.g., error or empty response)
		resp.Content = ""
	}

	// Tag source for your aggregator system.
	resp.Source = "Groq"

	return nil
}
