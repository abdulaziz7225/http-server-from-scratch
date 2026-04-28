package parser

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

func TestParseRequest_WithBody(t *testing.T) {
	rawRequest := "POST /users HTTP/1.1\r\n" +
		"Host: localhost:8080\r\n" +
		"Content-Length: 20\r\n" +
		"Content-Type: application/json\r\n" +
		"\r\n" +
		`{"name":"Abdulaziz"}`

	reader := bufio.NewReader(strings.NewReader(rawRequest))

	req, err := ParseRequest(reader)
	if err != nil {
		t.Fatalf("ParseRequest failed: %v", err)
	}

	// Check method, URL and headers
	if req.Method != "POST" {
		t.Errorf("Expected POST, but got %s", req.Method)
	}
	if req.URL.String() != "/users" {
		t.Errorf("Expected /users, but got %s", req.URL.String())
	}
	if req.Body == nil {
		t.Fatal("Expected req.Body not to be nil")
	}

	// Check the request body
	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("Failed to read body: %v", err)
	}
	if string(bodyBytes) != `{"name":"Abdulaziz"}` {
		t.Errorf("Expected body to be `{\"name\":\"Abdulaziz\"}`, got `%s`", string(bodyBytes))
	}
}
