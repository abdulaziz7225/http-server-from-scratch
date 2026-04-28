package http1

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
	requestRaw, _, err := reader.ReadLine()

	if err != nil {
		return nil, err
	}

	requestString := string(requestRaw)
	requestStringsSplit := strings.Split(requestString, " ")
	var foundMethod string
	for _, method := range []string{"GET", "POST", "PUT", "DELETE"} {
		if requestStringsSplit[0] == method {
			foundMethod = method
		}
	}

	if foundMethod == "" {
		return nil, errors.New("no valid method")
	}

	request, err := http.NewRequest(foundMethod, requestStringsSplit[1], nil)
	if err != nil {
		return nil, err
	}

	for {
		lineRow, _, err := reader.ReadLine()
		if err != nil {
			return nil, err
		}

		line := string(lineRow)
		if line == "" {
			break
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			request.Header.Add(key, value)
		}
	}

	contentLengthStr := request.Header.Get("Content-Length")
	if contentLengthStr != "" {
		length, err := strconv.Atoi(contentLengthStr)
		if err != nil {
			return nil, errors.New("invalid Content-Length header")
		}

		bodyBytes := make([]byte, length)

		_, err = io.ReadFull(reader, bodyBytes)
		if err != nil {
			return nil, err
		}

		request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	}

	slog.Info("Method: " + request.Method)
	slog.Info("URL: " + request.URL.String())
	slog.Info("User-Agent: " + request.Header.Get("User-Agent"))

	return request, err
}
