package core

import "context"

// Tool defines an executable capability that an Agent can call.
type Tool interface {
    // Execute runs the function with provided parameters.
    Execute(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error)
    // Definition returns the JSON Schema for LLM function-calling registration.
    Definition() string
}
