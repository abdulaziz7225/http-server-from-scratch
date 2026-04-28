package parser

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

func ParseRequest(reader *bufio.Reader) (*http.Request, error) {
	req, err := parseRequestLine(reader)

	if err != nil {
		return nil, err
	}

	if err := parseHeaders(reader, req); err != nil {
		return nil, err
	}

	if err := parseBody(reader, req); err != nil {
		return nil, err
	}

	slog.Info("Method: " + req.Method)
	slog.Info("URL: " + req.URL.String())
	slog.Info("User-Agent: " + req.Header.Get("User-Agent"))

	return req, err
}

func parseRequestLine(reader *bufio.Reader) (*http.Request, error) {
	requestRaw, _, err := reader.ReadLine()

	if err != nil {
		return nil, err
	}

	requestString := string(requestRaw)
	requestStringsSplit := strings.Split(requestString, " ")

	if len(requestStringsSplit) < 2 {
		return nil, errors.New("malformed request line")
	}

	var foundMethod string

	for _, method := range []string{"GET", "POST", "PUT", "DELETE"} {
		if requestStringsSplit[0] == method {
			foundMethod = method
			break
		}
	}

	if foundMethod == "" {
		return nil, errors.New("no valid method")
	}

	return http.NewRequest(foundMethod, requestStringsSplit[1], nil)
}

func parseHeaders(reader *bufio.Reader, req *http.Request) error {
	for {
		lineRow, _, err := reader.ReadLine()
		if err != nil {
			return err
		}

		line := string(lineRow)
		if line == "" {
			break
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			req.Header.Add(key, value)
		}
	}
	return nil
}

func parseBody(reader *bufio.Reader, req *http.Request) error {
	contentLengthStr := req.Header.Get("Content-Length")
	if contentLengthStr == "" {
		return nil
	}

	length, err := strconv.Atoi(contentLengthStr)
	if err != nil {
		return errors.New("invalid Content-Length header")
	}

	bodyBytes := make([]byte, length)

	_, err = io.ReadFull(reader, bodyBytes)
	if err != nil {
		return err
	}

	req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	return nil
}
