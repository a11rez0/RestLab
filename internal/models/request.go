package models

// Request represents an HTTP request to be sent
type Request struct {
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	Headers     map[string]string `json:"headers"`
	QueryParams map[string]string `json:"queryParams"`
	Body        string            `json:"body"`
	Auth        *Auth             `json:"auth,omitempty"`
}

// Auth represents authentication credentials
type Auth struct {
	Type        string `json:"type"` // "bearer", "basic", "apikey", etc.
	BearerToken string `json:"bearerToken,omitempty"`
	BasicAuth   *Basic `json:"basicAuth,omitempty"`
	APIKey      *Key   `json:"apiKey,omitempty"`
}

// Basic represents basic authentication credentials
type Basic struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Key represents API key authentication
type Key struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	In    string `json:"in"` // "header" or "query"
}

// Response represents the result of an HTTP request
type Response struct {
	StatusCode int               `json:"statusCode"`
	Status     string            `json:"status"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	TimeMs     int64             `json:"timeMs"`
	SizeBytes  int64             `json:"sizeBytes"`
}
