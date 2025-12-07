package main

import (
	"log"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// Request/response models

type CodeRequest struct {
	Code string `json:"code"`
}

type HelpRequest struct {
	Query string `json:"query"`
}

type RunResponse struct {
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

type AutoFixResponse struct {
	FixedCode string `json:"fixedCode"`
}

type HelpResponse struct {
	MatchedKeywords []string `json:"matchedKeywords"`
	Tips            []string `json:"tips"`
}

// --- Simulated "run code" logic ---

func simulateRun(code string) (string, string) {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return "", "No code provided"
	}

	lower := strings.ToLower(code)

	// Very simple fake "error" rules just to demonstrate behavior
	if strings.Contains(lower, "panic") {
		return "", "Simulated runtime panic: found 'panic' keyword"
	}
	if strings.Contains(lower, "error") {
		return "", "Simulated compilation error: found 'error' keyword"
	}

	lines := strings.Split(code, "\n")
	nonEmpty := 0
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			nonEmpty++
		}
	}

	output := "Simulated run OK (" + strconv.Itoa(nonEmpty) + " lines executed)."
	return output, ""
}

// --- Auto-fix logic ---

func autoFixCode(code string) string {
	lines := strings.Split(code, "\n")
	var fixedLines []string

	indentLevel := 0

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)

		// Keep blank lines
		if line == "" {
			fixedLines = append(fixedLines, "")
			continue
		}

		// If line starts with a closing brace, reduce indent first
		if strings.HasPrefix(line, "}") {
			if indentLevel > 0 {
				indentLevel--
			}
		}

		// Collapse repeated spaces inside the line
		parts := strings.Fields(line)
		line = strings.Join(parts, " ")

		// Add missing semicolons for "statement-like" lines.
		// Ignore lines ending with { } : , ( ) ;
		trimmed := strings.TrimSpace(line)
		if !strings.HasSuffix(trimmed, ";") &&
			!strings.HasSuffix(trimmed, "{") &&
			!strings.HasSuffix(trimmed, "}") &&
			!strings.HasSuffix(trimmed, ":") &&
			!strings.HasSuffix(trimmed, ",") &&
			!strings.HasSuffix(trimmed, "(") &&
			!strings.HasSuffix(trimmed, ")" ) {
			line = trimmed + ";"
		}

		// Apply indentation (4 spaces per level)
		indent := strings.Repeat("    ", indentLevel)
		fixedLines = append(fixedLines, indent+line)

		// Adjust indent level for next line based on braces
		openCount := strings.Count(line, "{")
		closeCount := strings.Count(line, "}")
		indentLevel += openCount - closeCount
		if indentLevel < 0 {
			indentLevel = 0
		}
	}

	fixed := strings.Join(fixedLines, "\n")

	// Basic bracket balancing
	fixed = balanceBrackets('(', ')', fixed)
	fixed = balanceBrackets('{', '}', fixed)
	fixed = balanceBrackets('[', ']', fixed)

	return fixed
}

func balanceBrackets(open, close rune, s string) string {
	countOpen := strings.Count(s, string(open))
	countClose := strings.Count(s, string(close))
	diff := countOpen - countClose
	if diff <= 0 {
		return s
	}
	return s + strings.Repeat(string(close), diff)
}

// --- Help tips logic ---

var helpTips = map[string]string{
	"loop":      "Loops repeat a block of code. For example, in Go: for i := 0; i < n; i++ { ... }",
	"for":       "A 'for' loop in Go can be used as a traditional loop, a while-loop, or a range loop.",
	"if":        "Use 'if' to conditionally execute code: if condition { ... } else { ... }.",
	"array":     "Arrays have fixed size; slices are more flexible. Prefer slices in Go for dynamic collections.",
	"function":  "Functions in Go are declared with 'func name(params) returnType { ... }'.",
	"error":     "In Go, always check errors: if err != nil { return err }.",
	"goroutine": "Use 'go myFunc()' to start a goroutine for concurrent execution.",
	"fiber":     "With Go Fiber, you can define routes like: app.Get(\"/\", func(c *fiber.Ctx) error { return c.SendString(\"OK\") }).",
	"api":       "Design APIs with clear routes, HTTP verbs, and JSON request/response bodies.",
}

// --- HTTP handlers ---

func main() {
	app := fiber.New()

	// Serve static HTML test page from ./public
	app.Static("/", "./public")

	// Run Code API
	app.Post("/run", func(c *fiber.Ctx) error {
		var req CodeRequest
		if err := c.BodyParser(&req); err != nil || req.Code == "" {
			// If JSON parsing fails, treat entire body as raw code text
			req.Code = string(c.Body())
		}

		output, errStr := simulateRun(req.Code)
		resp := RunResponse{
			Output: output,
			Error:  errStr,
		}
		return c.JSON(resp)
	})

	// Auto-Fix API
	app.Post("/autofix", func(c *fiber.Ctx) error {
		var req CodeRequest
		if err := c.BodyParser(&req); err != nil || req.Code == "" {
			req.Code = string(c.Body())
		}

		fixed := autoFixCode(req.Code)
		resp := AutoFixResponse{
			FixedCode: fixed,
		}
		return c.JSON(resp)
	})

	// Help API
	app.Post("/help", func(c *fiber.Ctx) error {
		var req HelpRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid request body",
			})
		}

		query := strings.ToLower(req.Query)
		if strings.TrimSpace(query) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "query is required",
			})
		}

		var matched []string
		var tips []string

		for keyword, tip := range helpTips {
			if strings.Contains(query, keyword) {
				matched = append(matched, keyword)
				tips = append(tips, tip)
			}
		}

		if len(matched) == 0 {
			tips = append(tips, "No specific tip matched your query. Try using keywords like: loop, array, function, error, goroutine, fiber, api.")
		}

		resp := HelpResponse{
			MatchedKeywords: matched,
			Tips:            tips,
		}
		return c.JSON(resp)
	})

	log.Println("Server listening on http://localhost:3000")
	if err := app.Listen(":3000"); err != nil {
		log.Fatal(err)
	}
}
