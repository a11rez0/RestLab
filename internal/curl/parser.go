package curl

import (
	"errors"
	"strings"

	"github.com/google/shlex"
	"restlab/internal/models"
)

// Parse takes a cURL command string and converts it to a models.Request.
func Parse(curlCmd string) (*models.Request, error) {
	curlCmd = strings.TrimSpace(curlCmd)
	if !strings.HasPrefix(curlCmd, "curl ") {
		return nil, errors.New("invalid curl command: must start with 'curl'")
	}

	// Use shlex to properly handle quotes and spaces
	args, err := shlex.Split(curlCmd)
	if err != nil {
		return nil, err
	}

	if len(args) < 2 {
		return nil, errors.New("invalid curl command: missing URL")
	}

	req := &models.Request{
		Method:  "GET", // Default method
		Headers: make(map[string]string),
	}

	var dataParts []string
	hasGetOption := containsOption(args, "-G") || containsOption(args, "--get")

	// Skip the 'curl' binary name
	for i := 1; i < len(args); i++ {
		arg := args[i]

		switch arg {
		case "-X", "--request":
			if i+1 < len(args) {
				req.Method = strings.ToUpper(args[i+1])
				i++
			}
		case "-H", "--header":
			if i+1 < len(args) {
				headerParts := strings.SplitN(args[i+1], ":", 2)
				if len(headerParts) == 2 {
					key := strings.TrimSpace(headerParts[0])
					val := strings.TrimSpace(headerParts[1])
					req.Headers[key] = val
				}
				i++
			}
		case "-d", "--data", "--data-raw", "--data-binary", "--data-urlencode":
			if i+1 < len(args) {
				dataParts = append(dataParts, args[i+1])
				// If method isn't explicitly set, curl defaults to POST when data is sent
				if req.Method == "GET" && !hasGetOption {
					req.Method = "POST"
				}
				i++
			}
		case "-A", "--user-agent":
			if i+1 < len(args) {
				req.Headers["User-Agent"] = args[i+1]
				i++
			}
		case "-e", "--referer":
			if i+1 < len(args) {
				req.Headers["Referer"] = args[i+1]
				i++
			}
		case "-u", "--user":
			if i+1 < len(args) {
				creds := strings.SplitN(args[i+1], ":", 2)
				username := creds[0]
				password := ""
				if len(creds) == 2 {
					password = creds[1]
				}

				req.Auth = &models.Auth{
					Type: "basic",
					BasicAuth: &models.Basic{
						Username: username,
						Password: password,
					},
				}
				i++
			}
		default:
			if !strings.HasPrefix(arg, "-") && req.URL == "" {
				req.URL = arg
			}
		}
	}

	if req.URL == "" {
		return nil, errors.New("invalid curl command: URL not found")
	}

	if len(dataParts) > 0 {
		req.Body = strings.Join(dataParts, "&")
		// Standard curl behavior sets content-type to application/x-www-form-urlencoded if not provided
		if _, exists := req.Headers["Content-Type"]; !exists {
			// Do a simple check, if it looks like JSON we don't force form-urlencoded (though strict curl does)
			// But since this is a UI tool, let's just leave it blank or detect basic JSON.
			if isJSON(req.Body) {
				req.Headers["Content-Type"] = "application/json"
			} else {
				req.Headers["Content-Type"] = "application/x-www-form-urlencoded"
			}
		}
	}

	// Try to extract bearer token from headers to populate Auth model for better UI UX
	if authHeader, exists := req.Headers["Authorization"]; exists {
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			token := authHeader[7:]
			req.Auth = &models.Auth{
				Type:        "bearer",
				BearerToken: strings.TrimSpace(token),
			}
			// Optionally remove it from headers to avoid duplication in UI,
			// but we'll leave it for now to be safe.
		}
	}

	return req, nil
}

func containsOption(args []string, opt string) bool {
	for _, a := range args {
		if a == opt {
			return true
		}
	}
	return false
}

func isJSON(s string) bool {
	s = strings.TrimSpace(s)
	// Very simple check
	return (strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}")) ||
		(strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]"))
}
