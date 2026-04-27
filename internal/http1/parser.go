package http1

import (
	"bufio"
	"errors"
	"log/slog"
	"net/http"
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
	slog.Info("Method: " + request.Method)
	slog.Info("URL: " + request.URL.String())

	return request, err
}
