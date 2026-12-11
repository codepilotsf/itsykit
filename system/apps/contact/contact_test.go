package contact

import (
	"testing"

	"itsy/internal/appapi"
)

func TestFlows(t *testing.T) {
	for _, tc := range []struct {
		name      string
		req       appapi.BinaryRequest
		status    int
		wantEmail bool
	}{
		{
			name:      "valid",
			req:       appapi.BinaryRequest{Name: "contact", Method: "POST", Path: "/", Fields: map[string]any{"name": "Alex", "email": "a@example.test", "message": "Hello"}},
			status:    200,
			wantEmail: true,
		},
		{
			name:   "invalid email",
			req:    appapi.BinaryRequest{Name: "contact", Method: "POST", Path: "/", Fields: map[string]any{"name": "Alex", "email": "bad", "message": "Hello"}},
			status: 422,
		},
		{
			name:   "repeated field",
			req:    appapi.BinaryRequest{Name: "contact", Method: "POST", Path: "/", Fields: map[string]any{"name": []any{"Alex", "Other"}, "email": "a@example.test", "message": "Hello"}},
			status: 422,
		},
		{
			name:      "spam trap",
			req:       appapi.BinaryRequest{Name: "contact", Method: "POST", Path: "/", Fields: map[string]any{"name": "Alex", "email": "a@example.test", "message": "Hello", "website": "spam"}},
			status:    200,
			wantEmail: false,
		},
		{
			name:   "unknown field",
			req:    appapi.BinaryRequest{Name: "contact", Method: "POST", Path: "/", Fields: map[string]any{"name": "Alex", "email": "a@example.test", "message": "Hello", "to": "attacker"}},
			status: 422,
		},
		{
			name:   "wrong method",
			req:    appapi.BinaryRequest{Name: "contact", Method: "GET", Path: "/"},
			status: 405,
		},
		{
			name:   "wrong path",
			req:    appapi.BinaryRequest{Name: "contact", Method: "POST", Path: "/other", Fields: map[string]any{}},
			status: 400,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := Handle(tc.req)
			if resp.Status != tc.status {
				t.Fatalf("status = %d, want %d (%+v)", resp.Status, tc.status, resp)
			}
			if (resp.Email != nil) != tc.wantEmail {
				t.Fatalf("email = %+v, wantEmail=%v", resp.Email, tc.wantEmail)
			}
			if tc.wantEmail && (resp.Email.Name != "Alex" || resp.Email.Email != "a@example.test" || resp.Email.Message != "Hello") {
				t.Fatalf("unexpected email intent: %+v", resp.Email)
			}
			if resp.Status == 200 && resp.Redirect != "thank-you" {
				t.Fatalf("success must use mount-relative thank-you: %+v", resp)
			}
			if resp.Status == 422 {
				if _, leaked := resp.Data["to"]; leaked {
					t.Fatalf("unknown field redisplayed: %+v", resp.Data)
				}
			}
		})
	}
}
