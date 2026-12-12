package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	apiBaseURL = getEnv("API_BASE_URL", "http://localhost:8080")
	authToken  = os.Getenv("AUTH_TOKEN")
)

func main() {
	// Create MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "myfitnessgoals-api",
		Version: "1.0.0",
	}, nil)

	// Add call_api tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "call_api",
		Description: "Make HTTP requests to the MyFitnessGoals API. Use this to interact with any endpoint.",
	}, callAPIHandler)

	// Add list_endpoints resource
	server.AddResource(&mcp.Resource{
		URI:         "list://endpoints",
		Name:        "API Endpoints",
		Description: "List of all available MyFitnessGoals API endpoints",
		MIMEType:    "application/json",
	}, listEndpointsHandler)

	// Run the server over stdin/stdout
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

// CallAPIParams represents the parameters for the call_api tool
type CallAPIParams struct {
	Method  string            `json:"method" jsonschema:"the HTTP method (GET, POST, PUT, PATCH, DELETE)"`
	Path    string            `json:"path" jsonschema:"the API path (e.g., /api/v1/workouts)"`
	Body    any               `json:"body,omitempty" jsonschema:"request body for POST/PUT/PATCH requests"`
	Headers map[string]string `json:"headers,omitempty" jsonschema:"additional headers to include"`
	Query   map[string]string `json:"query,omitempty" jsonschema:"query parameters"`
}

// CallAPIOutput represents the output from the call_api tool
type CallAPIOutput struct {
	StatusCode int               `json:"status_code" jsonschema:"the HTTP status code"`
	Headers    map[string]string `json:"headers" jsonschema:"response headers"`
	Body       string            `json:"body" jsonschema:"the response body as a string"`
}

// callAPIHandler handles the call_api tool
func callAPIHandler(ctx context.Context, req *mcp.CallToolRequest, args CallAPIParams) (*mcp.CallToolResult, CallAPIOutput, error) {
	// Validate method
	method := strings.ToUpper(args.Method)
	if method == "" {
		method = "GET"
	}

	// Build URL
	targetURL := apiBaseURL + args.Path
	if len(args.Query) > 0 {
		params := url.Values{}
		for k, v := range args.Query {
			params.Add(k, v)
		}
		targetURL = targetURL + "?" + params.Encode()
	}

	// Prepare request body
	var bodyReader io.Reader
	if args.Body != nil && (method == "POST" || method == "PUT" || method == "PATCH") {
		bodyBytes, err := json.Marshal(args.Body)
		if err != nil {
			return nil, CallAPIOutput{}, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		return nil, CallAPIOutput{}, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	// Add auth token if configured
	if authToken != "" {
		httpReq.Header.Set("Authorization", "Bearer "+authToken)
	}

	// Add custom headers
	for k, v := range args.Headers {
		httpReq.Header.Set(k, v)
	}

	// Execute request
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, CallAPIOutput{}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, CallAPIOutput{}, fmt.Errorf("failed to read response: %w", err)
	}

	// Extract headers
	headers := make(map[string]string)
	for k, v := range resp.Header {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}

	// Return result
	return nil, CallAPIOutput{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       string(respBody),
	}, nil
}

// listEndpointsHandler handles the list://endpoints resource
func listEndpointsHandler(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	endpoints := getEndpoints()

	data, err := json.MarshalIndent(endpoints, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal endpoints: %w", err)
	}

	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{
				URI:      req.Params.URI,
				MIMEType: "application/json",
				Text:     string(data),
			},
		},
	}, nil
}

// getEndpoints returns the list of all API endpoints
func getEndpoints() map[string]any {
	return map[string]any{
		"base_url": apiBaseURL,
		"endpoints": []map[string]any{
			// Health
			{"method": "GET", "path": "/health", "description": "Health check endpoint"},
			{"method": "GET", "path": "/", "description": "API info and version"},

			// Account
			{"method": "POST", "path": "/api/v1/accounts/login", "description": "Login to get auth token", "body_fields": []string{"email", "password"}},
			{"method": "POST", "path": "/api/v1/accounts/fcmtoken", "description": "Register FCM push notification token", "body_fields": []string{"token"}, "auth": true},
			{"method": "DELETE", "path": "/api/v1/accounts/fcmtoken", "description": "Unregister FCM push notification token", "auth": true},
			{"method": "POST", "path": "/api/v1/accounts/confirm-email", "description": "Confirm email address from the link token (no login needed)", "body_fields": []string{"token"}},
			{"method": "POST", "path": "/api/v1/accounts/resend-confirmation", "description": "Send a new email confirmation link to the current user", "auth": true},
			{"method": "PATCH", "path": "/api/v1/accounts/email", "description": "Change the current user's email while it is unconfirmed", "body_fields": []string{"email"}, "auth": true},
			{"method": "GET", "path": "/api/v1/accounts/email-status", "description": "Current user's email and whether it is confirmed", "auth": true},
			{"method": "GET", "path": "/api/v1/trainers/me/invite", "description": "Trainer's invite code, link, contract length and joined count", "auth": true},
			{"method": "PATCH", "path": "/api/v1/trainers/me/invite", "description": "Change the contract length (1-12 months) and/or set a personal code (4-16 letters/digits; 409 with fields.suggestion if taken; old codes keep working)", "auth": true, "body_fields": []string{"contract_months", "code"}},
			{"method": "GET", "path": "/api/v1/invites/:code", "description": "Which trainer an invite code belongs to (no login needed)"},
			{"method": "POST", "path": "/api/v1/invites/:code/join", "description": "Logged-in client joins the trainer (pending contract to accept)", "auth": true},
			{"method": "POST", "path": "/api/v1/accounts/forgot-password", "description": "Request password reset email", "body_fields": []string{"email"}},
			{"method": "POST", "path": "/api/v1/accounts/reset-password", "description": "Reset password with token", "body_fields": []string{"token", "password"}},
			{"method": "POST", "path": "/api/v1/accounts/change-password", "description": "Change password for logged in user", "body_fields": []string{"current_password", "new_password"}, "auth": true},
			{"method": "GET", "path": "/api/v1/accounts/refresh-token", "description": "Refresh auth token using refresh token", "auth": true},
			{"method": "POST", "path": "/api/v1/accounts/upload-asset", "description": "Upload an asset (profile image, etc.)", "body_fields": []string{"file", "type"}, "content_type": "multipart/form-data", "auth": true},
			{"method": "DELETE", "path": "/api/v1/accounts/delete-asset/:asset_id", "description": "Delete an uploaded asset", "path_params": []string{"asset_id"}, "auth": true},
			{"method": "DELETE", "path": "/api/v1/accounts/delete", "description": "Delete user account", "auth": true},

			// Trainer
			{"method": "POST", "path": "/api/v1/trainers/register", "description": "Register a new trainer account", "body_fields": []string{"email", "password", "first_name", "last_name"}},
			{"method": "GET", "path": "/api/v1/trainers/me", "description": "Get current trainer profile", "auth": true},
			{"method": "GET", "path": "/api/v1/trainers", "description": "Get paginated list of trainers", "query_params": []string{"page", "page_size", "search"}, "auth": true},

			// Client
			{"method": "POST", "path": "/api/v1/clients/register", "description": "Register a new client account (optional invite_code connects a trainer)", "body_fields": []string{"email", "password", "first_name", "last_name", "invite_code"}},
			{"method": "GET", "path": "/api/v1/clients/me", "description": "Get current client profile", "auth": true},
			{"method": "PATCH", "path": "/api/v1/clients/me/measurements", "description": "Update client measurements", "body_fields": []string{"weight", "height", "body_fat_percentage"}, "auth": true},

			// Workouts
			{"method": "GET", "path": "/api/v1/workouts", "description": "Get paginated workouts", "query_params": []string{"page", "page_size", "search", "user_id"}, "auth": true},
			{"method": "POST", "path": "/api/v1/workouts/create", "description": "Create a new workout", "body_fields": []string{"title", "description", "routine_id", "start_time", "end_time", "exercises"}, "auth": true},
			{"method": "GET", "path": "/api/v1/workouts/:id", "description": "Get workout by ID", "path_params": []string{"id"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/workouts/:id", "description": "Update workout", "path_params": []string{"id"}, "body_fields": []string{"title", "description", "start_time", "end_time"}, "auth": true},
			{"method": "DELETE", "path": "/api/v1/workouts/:id", "description": "Delete workout", "path_params": []string{"id"}, "auth": true},

			// Routines
			{"method": "GET", "path": "/api/v1/routines", "description": "Get paginated routines", "query_params": []string{"page", "page_size", "search", "user_id", "created_by", "assigned"}, "auth": true},
			{"method": "POST", "path": "/api/v1/routines/create", "description": "Create a new routine", "body_fields": []string{"title", "description", "exercises"}, "auth": true},
			{"method": "POST", "path": "/api/v1/routines/:id/assign", "description": "Assign routine to a client", "path_params": []string{"id"}, "body_fields": []string{"client_id"}, "auth": true},
			{"method": "GET", "path": "/api/v1/routines/:id", "description": "Get routine by ID", "path_params": []string{"id"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/routines/:id", "description": "Update routine", "path_params": []string{"id"}, "body_fields": []string{"title", "description", "exercises"}, "auth": true},
			{"method": "DELETE", "path": "/api/v1/routines/:id", "description": "Delete routine", "path_params": []string{"id"}, "auth": true},

			// Exercises
			{"method": "POST", "path": "/api/v1/exercises/create", "description": "Create a new exercise", "body_fields": []string{"workout_id", "exercise_template_id", "order", "notes"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/exercises/:id", "description": "Update exercise", "path_params": []string{"id"}, "body_fields": []string{"order", "notes"}, "auth": true},
			{"method": "DELETE", "path": "/api/v1/exercises/:id", "description": "Delete exercise", "path_params": []string{"id"}, "auth": true},

			// Exercise Templates
			{"method": "GET", "path": "/api/v1/exercises/template", "description": "Get paginated exercise templates", "query_params": []string{"page", "page_size", "search"}, "auth": true},
			{"method": "POST", "path": "/api/v1/exercises/template", "description": "Create exercise template", "body_fields": []string{"name", "description", "muscle_groups", "equipment"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/exercises/template/:id", "description": "Update exercise template", "path_params": []string{"id"}, "body_fields": []string{"name", "description", "muscle_groups", "equipment"}, "auth": true},
			{"method": "DELETE", "path": "/api/v1/exercises/template/:id", "description": "Delete exercise template", "path_params": []string{"id"}, "auth": true},

			// Sets
			{"method": "POST", "path": "/api/v1/sets/create", "description": "Create a new set", "body_fields": []string{"exercise_id", "weight", "reps", "order", "rest_time", "notes"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/sets/:id", "description": "Update set", "path_params": []string{"id"}, "body_fields": []string{"weight", "reps", "order", "rest_time", "notes"}, "auth": true},
			{"method": "DELETE", "path": "/api/v1/sets/:id", "description": "Delete set", "path_params": []string{"id"}, "auth": true},

			// Training Contracts
			{"method": "GET", "path": "/api/v1/trainingcontract", "description": "Get paginated training contracts", "query_params": []string{"page", "page_size", "search", "status"}, "auth": true},
			{"method": "POST", "path": "/api/v1/trainingcontract/new", "description": "Create new training contract request", "body_fields": []string{"client_id"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/trainingcontract/:training_contract_id/accept", "description": "Accept training contract", "path_params": []string{"training_contract_id"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/trainingcontract/:training_contract_id/cancel", "description": "Cancel training contract", "path_params": []string{"training_contract_id"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/trainingcontract/:training_contract_id/reject", "description": "Reject training contract", "path_params": []string{"training_contract_id"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/trainingcontract/:training_contract_id/withdraw", "description": "Withdraw a pending training contract request (sender only)", "path_params": []string{"training_contract_id"}, "auth": true},
			{"method": "POST", "path": "/api/v1/trainingcontract/:training_contract_id/renew", "description": "Ask to renew an active contract from its end date (either party); returns the pending renewal", "path_params": []string{"training_contract_id"}, "body_fields": []string{"end_date"}, "auth": true},

			// Notification preferences
			{"method": "GET", "path": "/api/v1/notification-preferences", "description": "List the current user's notification types with on/off state", "auth": true},
			{"method": "PATCH", "path": "/api/v1/notification-preferences", "description": "Turn notification types on or off", "body_fields": []string{"preferences"}, "auth": true},

			// Chat
			{"method": "GET", "path": "/api/v1/chat/sse", "description": "Server-Sent Events for real-time messages", "auth": true},
			{"method": "POST", "path": "/api/v1/chat", "description": "Create a new chat", "body_fields": []string{"recipient_id"}, "auth": true},

			// Messages
			{"method": "POST", "path": "/api/v1/messages", "description": "Send a message; optional reply_to_message_id quotes an earlier message in the same chat (400 reply_to_message_invalid otherwise); optional attachment_keys are files uploaded via /messages/attachment-uploads", "body_fields": []string{"chat_id", "receiver_id", "text", "reply_to_message_id", "attachment_keys"}, "auth": true},
			{"method": "POST", "path": "/api/v1/messages/attachment-uploads", "description": "Get upload URLs for a message's files (max 5 files, 150 MiB total). PUT each file to upload_url with the returned headers, then send the message with the keys in attachment_keys", "body_fields": []string{"chat_id", "files[].file_name", "files[].content_type", "files[].size"}, "auth": true},
			{"method": "POST", "path": "/api/v1/messages/with-attachment", "description": "Legacy: send a message with up to 5 files (files[], 150 MiB total) through the API; large files fail behind proxies, use /messages/attachment-uploads instead; optional reply_to_message_id", "body_fields": []string{"chat_id", "receiver_id", "text", "reply_to_message_id", "files[]"}, "content_type": "multipart/form-data", "auth": true},
			{"method": "GET", "path": "/api/v1/messages/old", "description": "Get older messages", "query_params": []string{"chat_id", "created_at"}, "auth": true},
			{"method": "POST", "path": "/api/v1/messages/upload-asset", "description": "Upload message attachment", "body_fields": []string{"message_id", "file"}, "content_type": "multipart/form-data", "auth": true},
			{"method": "PUT", "path": "/api/v1/messages/:message_id/seen", "description": "Mark message as seen", "path_params": []string{"message_id"}, "auth": true},
			{"method": "PUT", "path": "/api/v1/messages/chats/:chat_id/seen", "description": "Mark all chat messages as seen", "path_params": []string{"chat_id"}, "auth": true},
			{"method": "DELETE", "path": "/api/v1/messages/:message_id", "description": "Delete a message you sent (204; also when already deleted). Clears text and attachments; both sides get sync_messages and an SSE `deleted` event", "path_params": []string{"message_id"}, "auth": true},

			// User Profile
			{"method": "PATCH", "path": "/api/v1/me/password", "description": "Update user password", "body_fields": []string{"current_password", "new_password"}, "auth": true},
			{"method": "PATCH", "path": "/api/v1/me", "description": "Update user profile", "body_fields": []string{"first_name", "last_name", "profile_image_url"}, "auth": true},

			// Subscriptions
			{"method": "POST", "path": "/api/v1/subscriptions/create", "description": "Create subscription checkout session", "body_fields": []string{"plan_id"}, "auth": true},
			{"method": "GET", "path": "/api/v1/subscriptions/plans", "description": "Get available subscription plans", "auth": true},
			{"method": "POST", "path": "/api/v1/subscriptions/webhook", "description": "Stripe webhook handler"},

			// Dashboard
			{"method": "GET", "path": "/api/v1/dashboard", "description": "Get dashboard data", "query_params": []string{"performance_period"}, "auth": true},

			// Sync endpoints
			{"method": "GET", "path": "/api/v1/sync/trainers", "description": "Sync trainers data", "query_params": []string{"since"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/clients", "description": "Sync clients data", "query_params": []string{"since"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/trainingcontracts", "description": "Sync training contracts data", "query_params": []string{"since"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/chats", "description": "Sync chats data", "query_params": []string{"since"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/messages", "description": "Sync messages data", "query_params": []string{"since", "chat_id"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/init/chats", "description": "Initial chat sync", "auth": true},
			{"method": "GET", "path": "/api/v1/sync/exercise-templates", "description": "Sync exercise templates", "query_params": []string{"since"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/routines", "description": "Sync routines data", "query_params": []string{"since"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/workouts", "description": "Sync workouts data", "query_params": []string{"since"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/exercises", "description": "Sync exercises data", "query_params": []string{"since"}, "auth": true},
			{"method": "GET", "path": "/api/v1/sync/sets", "description": "Sync sets data", "query_params": []string{"since"}, "auth": true},

			// Affiliates
			{"method": "POST", "path": "/api/v1/affiliates/accept", "description": "Accept affiliate contract invitation", "auth": true},
			{"method": "GET", "path": "/api/v1/affiliates/me", "description": "Get current trainer affiliate summary", "auth": true},
			{"method": "GET", "path": "/api/v1/affiliates/referrals", "description": "Get current trainer affiliate referrals", "query_params": []string{"page", "page_size"}, "auth": true},

			// Analytics
			{"method": "GET", "path": "/api/v1/analytics/clients/:client_id/trends", "description": "Get client workout trends", "path_params": []string{"client_id"}, "query_params": []string{"from", "to", "granularity", "timezone", "exercise_ids"}, "auth": true},
			{"method": "GET", "path": "/api/v1/analytics/me/trends", "description": "Get own workout trends (for clients)", "query_params": []string{"from", "to", "granularity", "timezone", "exercise_ids"}, "auth": true},
			{"method": "POST", "path": "/api/v1/analytics/clients/:client_id/body-metrics", "description": "Create body measurement for client", "path_params": []string{"client_id"}, "body_fields": []string{"weight", "body_fat_percentage", "recorded_at"}, "auth": true},
			{"method": "GET", "path": "/api/v1/analytics/clients/:client_id/body-metrics", "description": "List client body measurements", "path_params": []string{"client_id"}, "query_params": []string{"from", "to", "limit"}, "auth": true},
			{"method": "POST", "path": "/api/v1/analytics/me/readiness", "description": "Create readiness entry for self", "body_fields": []string{"score", "notes", "recorded_at"}, "auth": true},
			{"method": "GET", "path": "/api/v1/analytics/me/readiness", "description": "List own readiness entries", "query_params": []string{"from", "to", "limit"}, "auth": true},
			{"method": "GET", "path": "/api/v1/analytics/clients/:client_id/readiness", "description": "List client readiness entries", "path_params": []string{"client_id"}, "query_params": []string{"from", "to", "limit"}, "auth": true},
			{"method": "POST", "path": "/api/v1/analytics/clients/:client_id/goal-phases", "description": "Create goal phase for client", "path_params": []string{"client_id"}, "body_fields": []string{"name", "start_date", "end_date", "goals"}, "auth": true},
			{"method": "GET", "path": "/api/v1/analytics/clients/:client_id/goal-phases", "description": "List client goal phases", "path_params": []string{"client_id"}, "query_params": []string{"active_on"}, "auth": true},

			// Message Key Backups
			{"method": "PUT", "path": "/api/v1/message-key-backups", "description": "Save encrypted message key backup", "body_fields": []string{"encrypted_key"}, "auth": true},
			{"method": "GET", "path": "/api/v1/message-key-backups", "description": "Get encrypted message key backup", "auth": true},

			// Admin
			{"method": "POST", "path": "/api/v1/admin/auth", "description": "Admin login with Azure AD token", "body_fields": []string{"azure_token"}},
			{"method": "GET", "path": "/api/v1/admin/trainers", "description": "Get paginated trainers (admin)", "query_params": []string{"page", "page_size", "search", "status"}, "auth": true, "admin": true},
			{"method": "PATCH", "path": "/api/v1/admin/trainers/:id/free-access", "description": "Update trainer free access status", "path_params": []string{"id"}, "body_fields": []string{"has_free_access"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/actions", "description": "Get admin action logs", "query_params": []string{"page", "page_size"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/stats", "description": "Get admin dashboard stats", "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/webhooks", "description": "Get webhook events", "query_params": []string{"page", "page_size", "from", "to", "category"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/webhooks/stats", "description": "Get webhook statistics", "query_params": []string{"from", "to"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/payments/queue", "description": "Get payment queue", "query_params": []string{"page", "page_size", "status", "search", "from", "to"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/invoices", "description": "Get invoices list", "query_params": []string{"page", "page_size", "status", "search", "from", "to"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/invoices/:id", "description": "Get invoice by ID", "path_params": []string{"id"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/trainers/:id/invoices", "description": "Get trainer invoices", "path_params": []string{"id"}, "query_params": []string{"page", "page_size", "status", "from", "to"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/deletions", "description": "Get account deletion records", "query_params": []string{"page", "page_size", "status", "account_type", "search", "from", "to"}, "auth": true, "admin": true},
			{"method": "GET", "path": "/api/v1/admin/affiliates", "description": "Get affiliate invitations", "query_params": []string{"page", "page_size", "search", "status"}, "auth": true, "admin": true},
			{"method": "POST", "path": "/api/v1/admin/affiliates/invite", "description": "Invite trainer to affiliate program", "body_fields": []string{"trainer_id", "contract_terms"}, "auth": true, "admin": true},
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
