package curl

import (
	"reflect"
	"testing"

	"restlab/internal/models"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		curl    string
		want    *models.Request
		wantErr bool
	}{
		{
			name: "Simple GET",
			curl: `curl https://api.example.com`,
			want: &models.Request{
				Method:  "GET",
				URL:     "https://api.example.com",
				Headers: map[string]string{},
			},
			wantErr: false,
		},
		{
			name: "POST with headers and body",
			curl: `curl -X POST https://api.example.com/data -H "Content-Type: application/json" -H 'Authorization: Bearer mytoken' -d '{"key":"value"}'`,
			want: &models.Request{
				Method: "POST",
				URL:    "https://api.example.com/data",
				Headers: map[string]string{
					"Content-Type":  "application/json",
					"Authorization": "Bearer mytoken",
				},
				Body: `{"key":"value"}`,
				Auth: &models.Auth{
					Type:        "bearer",
					BearerToken: "mytoken",
				},
			},
			wantErr: false,
		},
		{
			name: "Implicit POST with data",
			curl: `curl -d "param1=value1&param2=value2" -X POST http://example.com/resource`, // Added -X POST just in case, but let's test the implicit one below
			want: &models.Request{
				Method: "POST",
				URL:    "http://example.com/resource",
				Headers: map[string]string{
					"Content-Type": "application/x-www-form-urlencoded",
				},
				Body: `param1=value1&param2=value2`,
			},
			wantErr: false,
		},
		{
			name: "Implicit POST with data (no -X)",
			curl: `curl -d "param1=value1" http://example.com/resource`,
			want: &models.Request{
				Method: "POST",
				URL:    "http://example.com/resource",
				Headers: map[string]string{
					"Content-Type": "application/x-www-form-urlencoded",
				},
				Body: `param1=value1`,
			},
			wantErr: false,
		},
		{
			name: "Implicit POST with JSON auto-detection",
			curl: `curl -d '{"a": 1}' http://example.com/resource`,
			want: &models.Request{
				Method: "POST",
				URL:    "http://example.com/resource",
				Headers: map[string]string{
					"Content-Type": "application/json",
				},
				Body: `{"a": 1}`,
			},
			wantErr: false,
		},
		{
			name: "Basic Auth",
			curl: `curl -u username:password https://api.example.com`,
			want: &models.Request{
				Method:  "GET",
				URL:     "https://api.example.com",
				Headers: map[string]string{},
				Auth: &models.Auth{
					Type: "basic",
					BasicAuth: &models.Basic{
						Username: "username",
						Password: "password",
					},
				},
			},
			wantErr: false,
		},
		{
			name:    "Invalid command",
			curl:    `wget https://api.example.com`,
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.curl)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse() = \n%+v\nwant \n%+v", got, tt.want)
			}
		})
	}
}
