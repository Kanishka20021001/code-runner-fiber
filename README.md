This project is a simple backend service built using Go Fiber.
It provides the following functionality:

1.Run Code API – Accepts code input and simulates execution, returning output or errors.

2.Auto-Fix API – Applies basic formatting and correction rules on code.

3.Help API – Returns predefined programming tips based on keyword matching.

4.A minimal HTML interface for testing all APIs.

Tech Stack
1.Language: Go (1.20+)
2.Framework: Fiber v2

How to Run the Project
# Clone the repository
git clone https://github.com/Kanishka20021001/code-runner-fiber.git
cd code-runner-fiber

# Install dependencies
go mod tidy

# Run the server
go run main.go


The server starts at:

http://localhost:3000

API Documentation
1. Run Code API

Method: POST
Endpoint: /run

Request Body Example
{
  "code": "print(\"Hello\")"
}


If JSON parsing fails, the entire body is treated as raw code text.

Response Example
{
  "output": "Simulated run OK (1 lines executed).",
  "error": ""
}

Behavior

->If the code contains "panic" → returns a simulated runtime panic.

->If it contains "error" → returns a simulated compilation error.

->Otherwise, counts non-empty lines and returns a success message.

2. Auto-Fix API

Method: POST
Endpoint: /autofix

Request Body Example
{
  "code": "if(x > 0)\n{\nconsole.log(\"positive\")\n}"
}

Auto-Fix Rules Applied

1.Adds missing semicolons where appropriate.
2.Corrects indentation (4 spaces per indentation level).
3.Removes extra or repeated spaces.
4.Balances common brackets ((), {}, []).

Response Example
{
  "fixedCode": "<auto-fixed-code>"
}

3. Help API

Method: POST
Endpoint: /help

Request Body Example
{
  "query": "How do I write a loop in Go?"
}

Response Example
{
  "matchedKeywords": ["loop", "for"],
  "tips": [
    "Loops repeat a block of code...",
    "A 'for' loop in Go can be used in multiple ways..."
  ]
}

Supported Keywords
loop
for
if
array
function
error
goroutine
fiber
api

If none of the keywords match, the API returns a general suggestion.

HTML Testing Interface

To test the APIs visually, open the following in a browser:

http://localhost:3000/

The interface includes the following tools:

1.A Run Code tester
2.An Auto-Fix tester
3.A Help Query tester

All APIs can be tested directly from the browser.

Testing via curl (Linux, Mac, Git Bash)
Run Code
curl -X POST http://localhost:3000/run \
  -H "Content-Type: application/json" \
  -d '{"code":"print(\"Hello from curl\")"}'

Auto-Fix
curl -X POST http://localhost:3000/autofix \
  -H "Content-Type: application/json" \
  -d '{"code":"if(x>0){console.log(\"ok\")}"}'

Help
curl -X POST http://localhost:3000/help \
  -H "Content-Type: application/json" \
  -d '{"query":"how to write a loop in go?"}'

Testing via PowerShell (Windows)
Run Code
Invoke-RestMethod -Method Post -Uri "http://localhost:3000/run" `
  -Headers @{"Content-Type"="application/json"} `
  -Body '{"code":"print(\"Hello from PowerShell\")"}'

Auto-Fix
Invoke-RestMethod -Method Post -Uri "http://localhost:3000/autofix" `
  -Headers @{"Content-Type"="application/json"} `
  -Body '{"code":"if(x>0){console.log(\"ok\")}"}'

Help
Invoke-RestMethod -Method Post -Uri "http://localhost:3000/help" `
  -Headers @{"Content-Type"="application/json"} `
  -Body '{"query":"how to write a loop in go?"}'

Project Summary

This project demonstrates:
->Building REST APIs using Go Fiber
->Working with JSON request/response handling
->Implementing rule-based code formatting logic
->Creating a simple keyword-driven help system
->Serving static files with Fiber
->Structuring and documenting a small backend service

The project completes all assignment requirements:
->Run Code API
->Auto-Fix API
->Help API
->HTML Test Interface
->README documentation
->curl examples
->Screen recording support