package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/Shopify/go-lua"
	"github.com/ohler55/ojg/jp"
	"github.com/xeipuuv/gojsonschema"

	"github.com/agentstation/pocket"
	"github.com/agentstation/pocket/yaml"
)

const (
	schemaNumber = "number"
	schemaWrite  = "write"
)

const (
	schemaInput     = "input"
	schemaRead      = "read"
	schemaTimestamp = "timestamp"
	schemaYaml      = "yaml"
)

const (
	schemaBoolean = "boolean"
	schemaFormat  = "format"
	schemaJson    = "json"
	schemaList    = "list"
	schemaName    = "name"
	schemaType    = "type"
)

const (
	initialNodeVersion       = "1.0.0"
	exampleTimestamp         = "2024-01-01T00:00:00Z"
	defaultTimeoutText       = "30s"
	schemaAge                = "age"
	exampleUserName          = "Alice"
	schemaArgs               = "args"
	schemaArray              = "array"
	schemaBody               = "body"
	schemaCommand            = "command"
	schemaComplete           = "complete"
	schemaConditions         = "conditions"
	schemaConfig             = "config"
	schemaContent            = "content"
	schemaCore               = "core"
	schemaCount              = "count"
	schemaData               = "data"
	schemaDateTime           = "date-time"
	schemaDefault            = "default"
	schemaDelay              = "delay"
	schemaDescription        = "description"
	schemaDuration           = "duration"
	schemaEcho               = "echo"
	schemaElse               = "else"
	schemaEmail              = "email"
	schemaEnum               = "enum"
	schemaErrors             = "errors"
	schemaExists             = "exists"
	schemaField              = "field"
	schemaFile               = "file"
	schemaFiles              = "files"
	schemaGET                = "GET"
	schemaHeaders            = "headers"
	schemaHelloWorld         = "Hello, World!"
	schemaHttpGet            = "http_get"
	schemaInteger            = "integer"
	schemaIsDir              = "isDir"
	schemaItems              = "items"
	schemaKey                = "key"
	schemaMerge              = "merge"
	schemaMessage            = "message"
	schemaMethod             = "method"
	schemaMinimum            = "minimum"
	schemaMode               = "mode"
	schemaModified           = "modified"
	schemaNode               = "node"
	schemaObject             = "object"
	schemaOneOf              = "oneOf"
	schemaOperation          = "operation"
	schemaOriginal           = "original"
	schemaPath               = "path"
	schemaProcessingComplete = "Processing complete"
	schemaProperties         = "properties"
	schemaRequired           = "required"
	schemaSchema             = "schema"
	schemaScore              = "score"
	schemaScript             = "script"
	schemaSize               = "size"
	schemaStatus             = "status"
	schemaString             = "string"
	schemaTask               = "task"
	schemaTasks              = "tasks"
	schemaTemplate           = "template"
	schemaThen               = "then"
	schemaTimeout            = "timeout"
	schemaTransform          = "transform"
	schemaTransformed        = "transformed"
	schemaUrl                = "url"
	schemaUser               = "user"
	schemaValid              = "valid"
	schemaValue              = "value"
)

// EchoNodeBuilder builds echo nodes.
type EchoNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *EchoNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        schemaEcho,
		Category:    schemaCore,
		Description: "Outputs a message and passes through input",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaMessage: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Message to output",
					schemaDefault:     "Hello from echo node",
				},
			},
		},
		OutputSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaMessage: map[string]interface{}{schemaType: schemaString},
				schemaInput:   map[string]interface{}{schemaType: []string{"null", schemaObject, schemaString, schemaNumber, schemaBoolean, schemaArray}},
				schemaNode:    map[string]interface{}{schemaType: schemaString},
			},
		},
		Examples: []Example{
			{
				Name:        "Simple echo",
				Description: "Output a message",
				Config: map[string]interface{}{
					schemaMessage: schemaHelloWorld,
				},
				Output: map[string]interface{}{
					schemaMessage: schemaHelloWorld,
					schemaInput:   nil,
					schemaNode:    "echo1",
				},
			},
			{
				Name:        "Echo with input",
				Description: "Echo message with input passthrough",
				Config: map[string]interface{}{
					schemaMessage: schemaProcessingComplete,
				},
				Input: map[string]interface{}{schemaData: "test"},
				Output: map[string]interface{}{
					schemaMessage: schemaProcessingComplete,
					schemaInput:   map[string]interface{}{schemaData: "test"},
					schemaNode:    "echo2",
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates an echo node from a definition.
func (b *EchoNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	message := "Hello from echo node"
	if msgInterface, ok := def.Config[schemaMessage]; ok {
		if msg, ok := msgInterface.(string); ok {
			message = msg
		}
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			if b.Verbose {
				log.Printf("[%s] Echo: %s", def.Name, message)
			}
			return map[string]interface{}{
				schemaMessage: message,
				schemaInput:   input,
				schemaNode:    def.Name,
			}, nil
		},
	}), nil
}

// DelayNodeBuilder builds delay nodes.
type DelayNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *DelayNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        schemaDelay,
		Category:    schemaCore,
		Description: "Delays execution for a specified duration",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaDuration: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Duration to delay (e.g., '1s', '500ms')",
					schemaDefault:     "1s",
					"pattern":         "^[0-9]+[a-z]+$",
				},
			},
		},
		Examples: []Example{
			{
				Name:        "Simple delay",
				Description: "Delay for 1 second",
				Config: map[string]interface{}{
					schemaDuration: "1s",
				},
			},
			{
				Name:        "Short delay",
				Description: "Delay for 500 milliseconds",
				Config: map[string]interface{}{
					schemaDuration: "500ms",
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a delay node from a definition.
func (b *DelayNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	duration := 1 * time.Second
	if durInterface, ok := def.Config[schemaDuration]; ok {
		if durStr, ok := durInterface.(string); ok {
			if d, err := time.ParseDuration(durStr); err == nil {
				duration = d
			}
		}
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			if b.Verbose {
				log.Printf("[%s] Delaying for %v", def.Name, duration)
			}
			select {
			case <-time.After(duration):
				return input, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
	}), nil
}

// RouterNodeBuilder builds router nodes.
type RouterNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *RouterNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "router",
		Category:    schemaCore,
		Description: "Routes to a specific node based on configuration",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				"route": map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "The route/action to take",
					schemaDefault:     schemaDefault,
				},
			},
		},
		Examples: []Example{
			{
				Name:        "Simple routing",
				Description: "Route to a specific action",
				Config: map[string]interface{}{
					"route": "success",
				},
			},
			{
				Name:        "Default routing",
				Description: "Use default route",
				Config:      map[string]interface{}{},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a router node from a definition.
func (b *RouterNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	route := schemaDefault
	if routeInterface, ok := def.Config["route"]; ok {
		if r, ok := routeInterface.(string); ok {
			route = r
		}
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Post: func(ctx context.Context, store pocket.StoreWriter, input, prep, exec any) (any, string, error) {
			if b.Verbose {
				log.Printf("[%s] Routing to: %s", def.Name, route)
			}
			return exec, route, nil
		},
	}), nil
}

// TransformNodeBuilder builds transform nodes.
type TransformNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *TransformNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        schemaTransform,
		Category:    schemaData,
		Description: "Transforms input data",
		ConfigSchema: map[string]interface{}{
			schemaType:       schemaObject,
			schemaProperties: map[string]interface{}{
				// TODO: Add expression support
			},
		},
		OutputSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaTransformed: map[string]interface{}{schemaType: schemaBoolean},
				schemaOriginal:    map[string]interface{}{schemaType: []string{"null", schemaObject, schemaString, schemaNumber, schemaBoolean, schemaArray}},
				schemaTimestamp:   map[string]interface{}{schemaType: schemaString, schemaFormat: schemaDateTime},
				schemaNode:        map[string]interface{}{schemaType: schemaString},
			},
		},
		Examples: []Example{
			{
				Name:        "Simple transform",
				Description: "Wrap input with metadata",
				Config:      map[string]interface{}{},
				Input:       map[string]interface{}{schemaValue: 42},
				Output: map[string]interface{}{
					schemaTransformed: true,
					schemaOriginal:    map[string]interface{}{schemaValue: 42},
					schemaTimestamp:   exampleTimestamp,
					schemaNode:        "transform1",
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a transform node from a definition.
func (b *TransformNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			if b.Verbose {
				log.Printf("[%s] Transforming input", def.Name)
			}

			// Simple transformation: wrap input in a result
			result := map[string]interface{}{
				schemaTransformed: true,
				schemaOriginal:    input,
				schemaTimestamp:   time.Now().Format(time.RFC3339),
				schemaNode:        def.Name,
			}

			// For testing conditional, add a score if the node name suggests it
			if strings.Contains(def.Name, schemaScore) {
				// Generate a random score
				score := rand.Float64() // #nosec G404 - This is for example data generation, not security
				result[schemaScore] = score
				if b.Verbose {
					log.Printf("[%s] Generated score: %.2f", def.Name, score)
				}
			}

			return result, nil
		},
	}), nil
}

// ConditionalNodeBuilder builds conditional routing nodes.
type ConditionalNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *ConditionalNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "conditional",
		Category:    schemaCore,
		Description: "Routes to different nodes based on conditions",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaConditions: map[string]interface{}{
					schemaType: schemaArray,
					schemaItems: map[string]interface{}{
						schemaType: schemaObject,
						schemaProperties: map[string]interface{}{
							"if":       map[string]interface{}{schemaType: schemaString},
							schemaThen: map[string]interface{}{schemaType: schemaString},
						},
						schemaRequired: []string{"if", schemaThen},
					},
				},
				schemaElse: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Default route if no conditions match",
				},
			},
			schemaRequired: []string{schemaConditions},
		},
		Examples: []Example{
			{
				Name: "Route by score",
				Config: map[string]interface{}{
					schemaConditions: []map[string]interface{}{
						{"if": "{{gt .score 0.8}}", schemaThen: "high"},
						{"if": "{{gt .score 0.5}}", schemaThen: "medium"},
					},
					schemaElse: "low",
				},
			},
			{
				Name: "Route by type",
				Config: map[string]interface{}{
					schemaConditions: []map[string]interface{}{
						{"if": "{{eq .type \"error\"}}", schemaThen: "error-handler"},
						{"if": "{{eq .type \"warning\"}}", schemaThen: "warning-handler"},
					},
					schemaElse: "success",
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a conditional node from a definition.
func (b *ConditionalNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	// Extract conditions
	conditionsRaw, ok := def.Config[schemaConditions].([]interface{})
	if !ok {
		return nil, fmt.Errorf("conditions must be an array")
	}

	type condition struct {
		expr  *template.Template
		route string
	}

	conditions := make([]condition, 0, len(conditionsRaw))
	for i, c := range conditionsRaw {
		cond, ok := c.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("condition %d must be an object", i)
		}

		ifExpr, ok := cond["if"].(string)
		if !ok {
			return nil, fmt.Errorf("condition %d missing 'if'", i)
		}

		thenRoute, ok := cond[schemaThen].(string)
		if !ok {
			return nil, fmt.Errorf("condition %d missing 'then'", i)
		}

		tmpl, err := template.New(fmt.Sprintf("cond_%d", i)).Parse(ifExpr)
		if err != nil {
			return nil, fmt.Errorf("condition %d invalid template: %w", i, err)
		}

		conditions = append(conditions, condition{
			expr:  tmpl,
			route: thenRoute,
		})
	}

	defaultRoute, _ := def.Config[schemaElse].(string)

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Post: func(ctx context.Context, store pocket.StoreWriter, input, prep, exec any) (any, string, error) {
			// Evaluate conditions in order
			for _, cond := range conditions {
				var buf bytes.Buffer
				if err := cond.expr.Execute(&buf, exec); err != nil {
					if b.Verbose {
						log.Printf("[%s] Condition evaluation error: %v", def.Name, err)
					}
					continue // Skip failed conditions
				}

				// Check if result is truthy
				result := strings.TrimSpace(buf.String())
				if result == "true" || result == "1" {
					if b.Verbose {
						log.Printf("[%s] Condition matched, routing to: %s", def.Name, cond.route)
					}
					return exec, cond.route, nil
				}
			}

			// No conditions matched, use default
			if b.Verbose {
				log.Printf("[%s] No conditions matched, routing to: %s", def.Name, defaultRoute)
			}
			return exec, defaultRoute, nil
		},
	}), nil
}

// TemplateNodeBuilder builds template rendering nodes.
type TemplateNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *TemplateNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        schemaTemplate,
		Category:    schemaData,
		Description: "Renders Go templates with input data",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaTemplate: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Go template string to render",
				},
				schemaFile: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Path to template file (alternative to inline template)",
				},
				"output_format": map[string]interface{}{
					schemaType:        schemaString,
					schemaEnum:        []string{schemaString, schemaJson, schemaYaml},
					schemaDefault:     schemaString,
					schemaDescription: "Output format for the rendered template",
				},
			},
			schemaOneOf: []map[string]interface{}{
				{schemaRequired: []string{schemaTemplate}},
				{schemaRequired: []string{schemaFile}},
			},
		},
		Examples: []Example{
			{
				Name:        "Simple greeting",
				Description: "Render a greeting message",
				Config: map[string]interface{}{
					schemaTemplate: "Hello, {{.name}}! Your score is {{.score}}.",
				},
				Input: map[string]interface{}{
					schemaName:  exampleUserName,
					schemaScore: 95,
				},
				Output: "Hello, Alice! Your score is 95.",
			},
			{
				Name:        "JSON output",
				Description: "Render template and output as JSON",
				Config: map[string]interface{}{
					schemaTemplate:  `{"message": "Welcome {{.user}}", "timestamp": "{{.time}}"}`,
					"output_format": schemaJson,
				},
				Input: map[string]interface{}{
					schemaUser: "Bob",
					"time":     exampleTimestamp,
				},
				Output: map[string]interface{}{
					schemaMessage:   "Welcome Bob",
					schemaTimestamp: exampleTimestamp,
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a template node from a definition.
func (b *TemplateNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	// Get template configuration
	templateStr, hasTemplate := def.Config[schemaTemplate].(string)
	templateFile, hasFile := def.Config[schemaFile].(string)

	if !hasTemplate && !hasFile {
		return nil, fmt.Errorf("either 'template' or 'file' must be specified")
	}

	outputFormat, _ := def.Config["output_format"].(string)
	if outputFormat == "" {
		outputFormat = schemaString
	}

	// Parse template at build time for validation
	var tmpl *template.Template
	var err error

	if hasTemplate {
		tmpl, err = template.New(def.Name).Parse(templateStr)
		if err != nil {
			return nil, fmt.Errorf("invalid template: %w", err)
		}
	} else {
		// For file templates, we'll parse at execution time
		// to allow for dynamic template updates
		tmpl = nil
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			var execTemplate *template.Template

			// Use pre-parsed template or load from file
			if tmpl != nil {
				execTemplate = tmpl
			} else {
				// Read and parse template file
				content, err := os.ReadFile(templateFile) // #nosec G304 - Template files are user-configured
				if err != nil {
					return nil, fmt.Errorf("failed to read template file: %w", err)
				}

				execTemplate, err = template.New(def.Name).Parse(string(content))
				if err != nil {
					return nil, fmt.Errorf("failed to parse template file: %w", err)
				}
			}

			// Execute template
			var buf bytes.Buffer
			if err := execTemplate.Execute(&buf, input); err != nil {
				return nil, fmt.Errorf("template execution failed: %w", err)
			}

			result := buf.String()

			if b.Verbose {
				log.Printf("[%s] Rendered template: %s", def.Name, result)
			}

			// Format output based on output_format
			switch outputFormat {
			case schemaJson:
				var jsonData interface{}
				if err := json.Unmarshal([]byte(result), &jsonData); err != nil {
					return nil, fmt.Errorf("failed to parse JSON output: %w", err)
				}
				return jsonData, nil

			case schemaYaml:
				// For YAML, we'll keep it as string since we don't have a YAML parser imported
				// in the nodes package. The downstream can parse it if needed.
				return map[string]interface{}{
					schemaYaml:   result,
					schemaFormat: schemaYaml,
				}, nil

			default: // "string"
				return result, nil
			}
		},
	}), nil
}

// HTTPNodeBuilder builds HTTP client nodes.
type HTTPNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *HTTPNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "http",
		Category:    "io",
		Description: "Makes HTTP requests with retry and timeout support",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaUrl: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "URL to request (supports templating)",
				},
				schemaMethod: map[string]interface{}{
					schemaType:    schemaString,
					schemaEnum:    []string{schemaGET, "POST", "PUT", "DELETE", "PATCH"},
					schemaDefault: schemaGET,
				},
				schemaHeaders: map[string]interface{}{
					schemaType:        schemaObject,
					schemaDescription: "HTTP headers",
				},
				schemaBody: map[string]interface{}{
					schemaType:        []string{schemaString, schemaObject},
					schemaDescription: "Request body (for POST/PUT/PATCH)",
				},
				schemaTimeout: map[string]interface{}{
					schemaType:        schemaString,
					schemaDefault:     defaultTimeoutText,
					schemaDescription: "Request timeout",
				},
				"retry": map[string]interface{}{
					schemaType: schemaObject,
					schemaProperties: map[string]interface{}{
						"max_attempts": map[string]interface{}{schemaType: schemaInteger, schemaDefault: 3},
						schemaDelay:    map[string]interface{}{schemaType: schemaString, schemaDefault: "1s"},
					},
				},
			},
			schemaRequired: []string{schemaUrl},
		},
		OutputSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaStatus:  map[string]interface{}{schemaType: schemaInteger},
				schemaHeaders: map[string]interface{}{schemaType: schemaObject},
				schemaBody:    map[string]interface{}{schemaType: []string{schemaObject, schemaString}},
			},
		},
		Examples: []Example{
			{
				Name: "GET request",
				Config: map[string]interface{}{
					schemaUrl:    "https://api.example.com/data",
					schemaMethod: schemaGET,
				},
			},
			{
				Name: "POST with retry",
				Config: map[string]interface{}{
					schemaUrl:    "https://api.example.com/submit",
					schemaMethod: "POST",
					schemaHeaders: map[string]interface{}{
						"Content-Type": "application/json",
					},
					schemaBody: map[string]interface{}{
						schemaKey: schemaValue,
					},
					"retry": map[string]interface{}{
						"max_attempts": 5,
						schemaDelay:    "2s",
					},
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates an HTTP node from a definition.
//
//nolint:gocyclo // Configuration parsing requires handling many options
func (b *HTTPNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	url, _ := def.Config[schemaUrl].(string)
	if url == "" {
		return nil, fmt.Errorf("url is required")
	}

	method, _ := def.Config[schemaMethod].(string)
	if method == "" {
		method = schemaGET
	}

	headers := make(map[string]string)
	if h, ok := def.Config[schemaHeaders].(map[string]interface{}); ok {
		for k, v := range h {
			headers[k] = fmt.Sprint(v)
		}
	}

	body := def.Config[schemaBody]

	timeoutStr, _ := def.Config[schemaTimeout].(string)
	timeout, _ := time.ParseDuration(timeoutStr)
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	// Parse retry config
	maxAttempts := 3
	retryDelay := time.Second
	if retry, ok := def.Config["retry"].(map[string]interface{}); ok {
		if ma, ok := retry["max_attempts"].(int); ok {
			maxAttempts = ma
		}
		if d, ok := retry[schemaDelay].(string); ok {
			if pd, err := time.ParseDuration(d); err == nil {
				retryDelay = pd
			}
		}
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			// Support URL templating with input data
			finalURL := url
			if strings.Contains(url, "{{") {
				tmpl, err := template.New(schemaUrl).Parse(url)
				if err != nil {
					return nil, fmt.Errorf("invalid URL template: %w", err)
				}
				var buf bytes.Buffer
				if err := tmpl.Execute(&buf, input); err != nil {
					return nil, fmt.Errorf("URL template execution failed: %w", err)
				}
				finalURL = buf.String()
			}

			client := &http.Client{
				Timeout: timeout,
			}

			var lastErr error
			for attempt := 0; attempt < maxAttempts; attempt++ {
				if attempt > 0 {
					if b.Verbose {
						log.Printf("[%s] Retry attempt %d/%d", def.Name, attempt+1, maxAttempts)
					}
					time.Sleep(retryDelay)
				}

				// Prepare request body
				var bodyReader io.Reader
				if body != nil && method != schemaGET && method != "DELETE" {
					switch v := body.(type) {
					case string:
						bodyReader = strings.NewReader(v)
					default:
						jsonBody, err := json.Marshal(v)
						if err != nil {
							return nil, fmt.Errorf("failed to marshal body: %w", err)
						}
						bodyReader = bytes.NewReader(jsonBody)
						if headers["Content-Type"] == "" {
							headers["Content-Type"] = "application/json"
						}
					}
				}

				req, err := http.NewRequestWithContext(ctx, method, finalURL, bodyReader)
				if err != nil {
					return nil, err
				}

				// Add headers
				for k, v := range headers {
					req.Header.Set(k, v)
				}

				resp, err := client.Do(req)
				if err != nil {
					lastErr = err
					continue
				}

				// Read and close body immediately to avoid defer in loop
				respBody, err := io.ReadAll(resp.Body)
				closeErr := resp.Body.Close()
				if closeErr != nil && b.Verbose {
					log.Printf("[%s] Failed to close response body: %v", def.Name, closeErr)
				}
				if err != nil {
					lastErr = err
					continue
				}

				// Parse JSON if content type is JSON
				var bodyData interface{} = string(respBody)
				contentType := resp.Header.Get("Content-Type")
				if strings.Contains(contentType, "application/json") {
					var jsonData interface{}
					if err := json.Unmarshal(respBody, &jsonData); err == nil {
						bodyData = jsonData
					}
				}

				result := map[string]interface{}{
					schemaStatus:  resp.StatusCode,
					schemaHeaders: resp.Header,
					schemaBody:    bodyData,
				}

				if b.Verbose {
					log.Printf("[%s] HTTP %s %s - Status: %d", def.Name, method, finalURL, resp.StatusCode)
				}

				// Retry on 5xx errors
				if resp.StatusCode >= 500 && attempt < maxAttempts-1 {
					lastErr = fmt.Errorf("server error: %d", resp.StatusCode)
					continue
				}

				return result, nil
			}

			return nil, fmt.Errorf("all attempts failed: %w", lastErr)
		},
	}), nil
}

// JSONPathNodeBuilder builds JSONPath extraction nodes.
type JSONPathNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *JSONPathNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "jsonpath",
		Category:    schemaData,
		Description: "Extracts data from JSON using JSONPath expressions",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaPath: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "JSONPath expression to extract data",
				},
				"multiple": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDefault:     false,
					schemaDescription: "Return all matches as array (true) or first match only (false)",
				},
				schemaDefault: map[string]interface{}{
					schemaDescription: "Default value if path not found",
				},
				"unwrap": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDefault:     true,
					schemaDescription: "Unwrap single-element arrays",
				},
			},
			schemaRequired: []string{schemaPath},
		},
		OutputSchema: map[string]interface{}{
			schemaDescription: "Extracted value(s) from the JSONPath query",
		},
		Examples: []Example{
			{
				Name:        "Extract user name",
				Description: "Get user name from nested object",
				Config: map[string]interface{}{
					schemaPath: "$.user.name",
				},
				Input: map[string]interface{}{
					schemaUser: map[string]interface{}{
						schemaName: exampleUserName,
						schemaAge:  30,
					},
				},
				Output: exampleUserName,
			},
			{
				Name:        "Extract all prices",
				Description: "Get all prices from array of items",
				Config: map[string]interface{}{
					schemaPath: "$.items[*].price",
					"multiple": true,
				},
				Input: map[string]interface{}{
					schemaItems: []interface{}{
						map[string]interface{}{schemaName: "Book", "price": 10.99},
						map[string]interface{}{schemaName: "Pen", "price": 2.50},
					},
				},
				Output: []interface{}{10.99, 2.50},
			},
			{
				Name:        "Extract with default",
				Description: "Use default value when path not found",
				Config: map[string]interface{}{
					schemaPath:    "$.missing.field",
					schemaDefault: "Not found",
				},
				Input:  map[string]interface{}{"other": schemaData},
				Output: "Not found",
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a JSONPath node from a definition.
func (b *JSONPathNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	pathStr, ok := def.Config[schemaPath].(string)
	if !ok || pathStr == "" {
		return nil, fmt.Errorf("path is required")
	}

	// Parse JSONPath expression at build time for validation
	expr, err := jp.ParseString(pathStr)
	if err != nil {
		return nil, fmt.Errorf("invalid JSONPath expression: %w", err)
	}

	multiple, _ := def.Config["multiple"].(bool)
	defaultValue := def.Config[schemaDefault]
	unwrap := true
	if u, ok := def.Config["unwrap"].(bool); ok {
		unwrap = u
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			// Find matches using JSONPath
			results := expr.Get(input)

			if b.Verbose {
				log.Printf("[%s] JSONPath '%s' found %d matches", def.Name, pathStr, len(results))
			}

			// Handle no matches
			if len(results) == 0 {
				if defaultValue != nil {
					if b.Verbose {
						log.Printf("[%s] No matches, returning default value", def.Name)
					}
					return defaultValue, nil
				}
				if multiple {
					return []interface{}{}, nil
				}
				return nil, nil
			}

			// Return results based on configuration
			if multiple {
				// Return all matches as array
				return results, nil
			}

			// Return first match only
			result := results[0]

			// Unwrap single-element arrays if configured
			if unwrap {
				if arr, ok := result.([]interface{}); ok && len(arr) == 1 {
					result = arr[0]
				}
			}

			return result, nil
		},
	}), nil
}

// ValidateNodeBuilder builds JSON Schema validation nodes.
type ValidateNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *ValidateNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "validate",
		Category:    schemaData,
		Description: "Validates data against JSON Schema",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaSchema: map[string]interface{}{
					schemaType:        schemaObject,
					schemaDescription: "JSON Schema to validate against",
				},
				"schema_file": map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Path to JSON Schema file (alternative to inline schema)",
				},
				"fail_on_error": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDefault:     true,
					schemaDescription: "Return error on validation failure (true) or continue with validation result (false)",
				},
			},
			schemaOneOf: []map[string]interface{}{
				{schemaRequired: []string{schemaSchema}},
				{schemaRequired: []string{"schema_file"}},
			},
		},
		OutputSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaValid: map[string]interface{}{schemaType: schemaBoolean},
				schemaErrors: map[string]interface{}{
					schemaType: schemaArray,
					schemaItems: map[string]interface{}{
						schemaType: schemaObject,
						schemaProperties: map[string]interface{}{
							schemaField:       map[string]interface{}{schemaType: schemaString},
							schemaType:        map[string]interface{}{schemaType: schemaString},
							schemaDescription: map[string]interface{}{schemaType: schemaString},
						},
					},
				},
				schemaData: map[string]interface{}{
					schemaDescription: "The original input data",
				},
			},
		},
		Examples: []Example{
			{
				Name:        "Validate user object",
				Description: "Ensure user data matches expected schema",
				Config: map[string]interface{}{
					schemaSchema: map[string]interface{}{
						schemaType: schemaObject,
						schemaProperties: map[string]interface{}{
							schemaName:  map[string]interface{}{schemaType: schemaString},
							schemaEmail: map[string]interface{}{schemaType: schemaString, schemaFormat: schemaEmail},
							schemaAge:   map[string]interface{}{schemaType: schemaInteger, schemaMinimum: 0},
						},
						schemaRequired: []string{schemaName, schemaEmail},
					},
				},
				Input: map[string]interface{}{
					schemaName:  exampleUserName,
					schemaEmail: "alice@example.com",
					schemaAge:   30,
				},
				Output: map[string]interface{}{
					schemaValid:  true,
					schemaErrors: []interface{}{},
					schemaData: map[string]interface{}{
						schemaName:  exampleUserName,
						schemaEmail: "alice@example.com",
						schemaAge:   30,
					},
				},
			},
			{
				Name:        "Validation failure",
				Description: "Handle invalid data gracefully",
				Config: map[string]interface{}{
					schemaSchema: map[string]interface{}{
						schemaType: schemaObject,
						schemaProperties: map[string]interface{}{
							schemaScore: map[string]interface{}{
								schemaType:    schemaNumber,
								schemaMinimum: 0,
								"maximum":     100,
							},
						},
						schemaRequired: []string{schemaScore},
					},
					"fail_on_error": false,
				},
				Input: map[string]interface{}{
					schemaScore: 150,
				},
				Output: map[string]interface{}{
					schemaValid: false,
					schemaErrors: []interface{}{
						map[string]interface{}{
							schemaField:       schemaScore,
							schemaType:        "number_gte",
							schemaDescription: "Must be less than or equal to 100",
						},
					},
					schemaData: map[string]interface{}{
						schemaScore: 150,
					},
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a validate node from a definition.
func (b *ValidateNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	// Get schema configuration
	schema, hasSchema := def.Config[schemaSchema]
	schemaFile, hasFile := def.Config["schema_file"].(string)

	if !hasSchema && !hasFile {
		return nil, fmt.Errorf("either 'schema' or 'schema_file' must be specified")
	}

	failOnError := true
	if f, ok := def.Config["fail_on_error"].(bool); ok {
		failOnError = f
	}

	// Pre-compile schema if provided inline
	var schemaLoader gojsonschema.JSONLoader
	if hasSchema {
		schemaLoader = gojsonschema.NewGoLoader(schema)
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			// Load schema from file if needed
			var loader gojsonschema.JSONLoader
			if schemaLoader != nil {
				loader = schemaLoader
			} else {
				// Read schema file
				schemaContent, err := os.ReadFile(schemaFile) // #nosec G304 - Schema files are user-configured
				if err != nil {
					return nil, fmt.Errorf("failed to read schema file: %w", err)
				}
				loader = gojsonschema.NewBytesLoader(schemaContent)
			}

			// Create document loader from input
			documentLoader := gojsonschema.NewGoLoader(input)

			// Validate
			result, err := gojsonschema.Validate(loader, documentLoader)
			if err != nil {
				return nil, fmt.Errorf("validation error: %w", err)
			}

			// Build response
			response := map[string]interface{}{
				schemaValid:  result.Valid(),
				schemaErrors: []interface{}{},
				schemaData:   input,
			}

			// Add validation errors if any
			if !result.Valid() {
				errors := []interface{}{}
				for _, err := range result.Errors() {
					errors = append(errors, map[string]interface{}{
						schemaField:       err.Field(),
						schemaType:        err.Type(),
						schemaDescription: err.Description(),
					})
				}
				response[schemaErrors] = errors

				if b.Verbose {
					log.Printf("[%s] Validation failed with %d errors", def.Name, len(errors))
				}
			} else if b.Verbose {
				log.Printf("[%s] Validation passed", def.Name)
			}

			// Return error if configured to fail on validation error
			if !result.Valid() && failOnError {
				return response, fmt.Errorf("validation failed: %d errors", len(result.Errors()))
			}

			return response, nil
		},
	}), nil
}

// AggregateNodeBuilder builds data aggregation nodes.
type AggregateNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *AggregateNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "aggregate",
		Category:    schemaData,
		Description: "Collects and combines data from multiple inputs",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaMode: map[string]interface{}{
					schemaType:        schemaString,
					schemaEnum:        []string{schemaArray, schemaObject, schemaMerge, "concat"},
					schemaDefault:     schemaArray,
					schemaDescription: "How to aggregate inputs: array (collect all), object (key-value pairs), merge (deep merge objects), concat (concatenate arrays)",
				},
				schemaKey: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Key to use for object mode (supports templates)",
				},
				schemaCount: map[string]interface{}{
					schemaType:        schemaInteger,
					schemaMinimum:     1,
					schemaDescription: "Number of inputs to collect before continuing",
				},
				schemaTimeout: map[string]interface{}{
					schemaType:        schemaString,
					schemaDefault:     defaultTimeoutText,
					schemaDescription: "Maximum time to wait for all inputs",
				},
				"partial": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDefault:     false,
					schemaDescription: "Allow partial results if timeout occurs",
				},
			},
		},
		OutputSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaData: map[string]interface{}{
					schemaDescription: "Aggregated data (array, object, or merged result)",
				},
				schemaCount: map[string]interface{}{
					schemaType:        schemaInteger,
					schemaDescription: "Number of items collected",
				},
				schemaComplete: map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDescription: "Whether all expected inputs were received",
				},
			},
		},
		Examples: []Example{
			{
				Name:        "Collect array of results",
				Description: "Aggregate multiple inputs into an array",
				Config: map[string]interface{}{
					schemaMode:  schemaArray,
					schemaCount: 3,
				},
				Output: map[string]interface{}{
					schemaData:     []interface{}{"input1", "input2", "input3"},
					schemaCount:    3,
					schemaComplete: true,
				},
			},
			{
				Name:        "Build object from inputs",
				Description: "Create object with dynamic keys",
				Config: map[string]interface{}{
					schemaMode: schemaObject,
					schemaKey:  "{{.type}}",
				},
				Output: map[string]interface{}{
					schemaData: map[string]interface{}{
						schemaUser: map[string]interface{}{schemaType: schemaUser, schemaName: exampleUserName},
						"product":  map[string]interface{}{schemaType: "product", schemaName: "Widget"},
					},
					schemaCount:    2,
					schemaComplete: true,
				},
			},
			{
				Name:        "Merge objects deeply",
				Description: "Deep merge multiple objects",
				Config: map[string]interface{}{
					schemaMode: schemaMerge,
				},
				Output: map[string]interface{}{
					schemaData: map[string]interface{}{
						schemaUser: exampleUserName,
						"role":     "admin",
						"settings": map[string]interface{}{"theme": "dark", "lang": "en"},
					},
					schemaCount:    3,
					schemaComplete: true,
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates an aggregate node from a definition.
//
//nolint:gocyclo // Configuration parsing requires handling multiple aggregation strategies
func (b *AggregateNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	mode, _ := def.Config[schemaMode].(string)
	if mode == "" {
		mode = schemaArray
	}

	keyTemplate, _ := def.Config[schemaKey].(string)

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			// For single-pass aggregation, the input should already be
			// an array or a structured object we can aggregate

			var items []interface{}

			// Handle different input types
			switch v := input.(type) {
			case []interface{}:
				items = v
			case map[string]interface{}:
				// If input is a map with a "data" field containing array
				if data, ok := v[schemaData].([]interface{}); ok {
					items = data
				} else {
					// Treat single map as one item
					items = []interface{}{v}
				}
			default:
				// Single item
				items = []interface{}{input}
			}

			if b.Verbose {
				log.Printf("[%s] Aggregating %d items in %s mode", def.Name, len(items), mode)
			}

			// Aggregate based on mode
			var result interface{}
			switch mode {
			case schemaArray:
				result = items

			case schemaObject:
				obj := make(map[string]interface{})
				for i, item := range items {
					key := fmt.Sprintf("item_%d", i)
					if keyTemplate != "" {
						// Execute key template
						tmpl, err := template.New(schemaKey).Parse(keyTemplate)
						if err == nil {
							var buf bytes.Buffer
							if err := tmpl.Execute(&buf, item); err == nil {
								key = buf.String()
							}
						}
					}
					obj[key] = item
				}
				result = obj

			case schemaMerge:
				result = make(map[string]interface{})
				for _, item := range items {
					if m, ok := item.(map[string]interface{}); ok {
						result = deepMerge(result.(map[string]interface{}), m)
					}
				}

			case "concat":
				var concatenated []interface{}
				for _, item := range items {
					if arr, ok := item.([]interface{}); ok {
						concatenated = append(concatenated, arr...)
					} else {
						concatenated = append(concatenated, item)
					}
				}
				result = concatenated

			default:
				return nil, fmt.Errorf("unknown aggregation mode: %s", mode)
			}

			response := map[string]interface{}{
				schemaData:     result,
				schemaCount:    len(items),
				schemaComplete: true,
			}

			return response, nil
		},
	}), nil
}

// deepMerge recursively merges two maps.
func deepMerge(dst, src map[string]interface{}) map[string]interface{} {
	for key, srcVal := range src {
		if dstVal, exists := dst[key]; exists {
			// If both are maps, merge recursively
			if srcMap, srcOk := srcVal.(map[string]interface{}); srcOk {
				if dstMap, dstOk := dstVal.(map[string]interface{}); dstOk {
					dst[key] = deepMerge(dstMap, srcMap)
					continue
				}
			}
		}
		// Otherwise, overwrite with source value
		dst[key] = srcVal
	}
	return dst
}

// FileNodeBuilder builds file I/O nodes with sandboxing.
type FileNodeBuilder struct {
	Verbose bool
}

// Metadata returns the node metadata.
func (b *FileNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        schemaFile,
		Category:    "io",
		Description: "Reads or writes files with path restrictions",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaOperation: map[string]interface{}{
					schemaType:        schemaString,
					schemaEnum:        []string{schemaRead, schemaWrite, "append", schemaExists, schemaList},
					schemaDefault:     schemaRead,
					schemaDescription: "File operation to perform",
				},
				schemaPath: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "File path (relative to working directory or absolute if allowed)",
				},
				schemaContent: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Content to write (for write/append operations)",
				},
				"encoding": map[string]interface{}{
					schemaType:        schemaString,
					schemaDefault:     "utf-8",
					schemaDescription: "File encoding",
				},
				"base_dir": map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Base directory for sandboxing (defaults to current working directory)",
				},
				"allow_absolute": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDefault:     false,
					schemaDescription: "Allow absolute paths outside base directory",
				},
				"create_dirs": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDefault:     false,
					schemaDescription: "Create parent directories if they don't exist",
				},
			},
			schemaRequired: []string{schemaOperation, schemaPath},
		},
		OutputSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaPath: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Resolved file path",
				},
				schemaExists: map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDescription: "Whether the file exists",
				},
				schemaContent: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "File content (for read operations)",
				},
				schemaSize: map[string]interface{}{
					schemaType:        schemaInteger,
					schemaDescription: "File size in bytes",
				},
				schemaModified: map[string]interface{}{
					schemaType:        schemaString,
					schemaFormat:      schemaDateTime,
					schemaDescription: "Last modification time",
				},
				schemaFiles: map[string]interface{}{
					schemaType:        schemaArray,
					schemaDescription: "List of files (for list operation)",
					schemaItems: map[string]interface{}{
						schemaType: schemaObject,
						schemaProperties: map[string]interface{}{
							schemaName:     map[string]interface{}{schemaType: schemaString},
							schemaPath:     map[string]interface{}{schemaType: schemaString},
							schemaSize:     map[string]interface{}{schemaType: schemaInteger},
							schemaModified: map[string]interface{}{schemaType: schemaString, schemaFormat: schemaDateTime},
							schemaIsDir:    map[string]interface{}{schemaType: schemaBoolean},
						},
					},
				},
			},
		},
		Examples: []Example{
			{
				Name:        "Read file",
				Description: "Read contents of a text file",
				Config: map[string]interface{}{
					schemaOperation: schemaRead,
					schemaPath:      "config.json",
				},
				Output: map[string]interface{}{
					schemaPath:     "/app/config.json",
					schemaExists:   true,
					schemaContent:  "{\"version\": \"1.0.0\"}",
					schemaSize:     20,
					schemaModified: "2024-01-15T10:30:00Z",
				},
			},
			{
				Name:        "Write file",
				Description: "Write content to a file",
				Config: map[string]interface{}{
					schemaOperation: schemaWrite,
					schemaPath:      "output/result.txt",
					schemaContent:   schemaProcessingComplete,
					"create_dirs":   true,
				},
				Output: map[string]interface{}{
					schemaPath:     "/app/output/result.txt",
					schemaExists:   true,
					schemaSize:     19,
					schemaModified: "2024-01-15T10:35:00Z",
				},
			},
			{
				Name:        "List directory",
				Description: "List files in a directory",
				Config: map[string]interface{}{
					schemaOperation: schemaList,
					schemaPath:      "data/",
				},
				Output: map[string]interface{}{
					schemaPath:   "/app/data",
					schemaExists: true,
					schemaFiles: []interface{}{
						map[string]interface{}{
							schemaName:     "file1.txt",
							schemaPath:     "/app/data/file1.txt",
							schemaSize:     1024,
							schemaModified: "2024-01-14T09:00:00Z",
							schemaIsDir:    false,
						},
					},
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a file node from a definition.
//
//nolint:gocyclo // Complex due to multiple operations (read/write/append/list) and security validations
func (b *FileNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	operation, _ := def.Config[schemaOperation].(string)
	if operation == "" {
		operation = schemaRead
	}

	pathStr, ok := def.Config[schemaPath].(string)
	if !ok || pathStr == "" {
		return nil, fmt.Errorf("path is required")
	}

	content, _ := def.Config[schemaContent].(string)
	// Note: encoding config is reserved for future UTF-16/32 support

	baseDir, _ := def.Config["base_dir"].(string)
	if baseDir == "" {
		var err error
		baseDir, err = os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get working directory: %w", err)
		}
	}

	allowAbsolute, _ := def.Config["allow_absolute"].(bool)
	createDirs, _ := def.Config["create_dirs"].(bool)

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			// Resolve path with sandboxing
			resolvedPath, err := resolvePath(pathStr, baseDir, allowAbsolute)
			if err != nil {
				return nil, fmt.Errorf("path resolution failed: %w", err)
			}

			if b.Verbose {
				log.Printf("[%s] File operation '%s' on path: %s", def.Name, operation, resolvedPath)
			}

			switch operation {
			case schemaRead:
				data, err := os.ReadFile(resolvedPath) // #nosec G304 - Path is validated and sandboxed
				if err != nil {
					if os.IsNotExist(err) {
						return map[string]interface{}{
							schemaPath:   resolvedPath,
							schemaExists: false,
						}, nil
					}
					return nil, fmt.Errorf("read failed: %w", err)
				}

				info, _ := os.Stat(resolvedPath)
				return map[string]interface{}{
					schemaPath:     resolvedPath,
					schemaExists:   true,
					schemaContent:  string(data),
					schemaSize:     info.Size(),
					schemaModified: info.ModTime().Format(time.RFC3339),
				}, nil

			case schemaWrite:
				// Create directories if needed
				if createDirs {
					dir := filepath.Dir(resolvedPath)
					if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // Standard directory permissions
						return nil, fmt.Errorf("failed to create directories: %w", err)
					}
				}

				// Support template content with input data
				finalContent := content
				if strings.Contains(content, "{{") {
					tmpl, err := template.New(schemaContent).Parse(content)
					if err == nil {
						var buf bytes.Buffer
						if err := tmpl.Execute(&buf, input); err == nil {
							finalContent = buf.String()
						}
					}
				}

				if err := os.WriteFile(resolvedPath, []byte(finalContent), 0o644); err != nil { //nolint:gosec // Standard file permissions
					return nil, fmt.Errorf("write failed: %w", err)
				}

				info, _ := os.Stat(resolvedPath)
				return map[string]interface{}{
					schemaPath:     resolvedPath,
					schemaExists:   true,
					schemaSize:     info.Size(),
					schemaModified: info.ModTime().Format(time.RFC3339),
				}, nil

			case "append":
				// Create directories if needed
				if createDirs {
					dir := filepath.Dir(resolvedPath)
					if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // Standard directory permissions
						return nil, fmt.Errorf("failed to create directories: %w", err)
					}
				}

				// Support template content
				finalContent := content
				if strings.Contains(content, "{{") {
					tmpl, err := template.New(schemaContent).Parse(content)
					if err == nil {
						var buf bytes.Buffer
						if err := tmpl.Execute(&buf, input); err == nil {
							finalContent = buf.String()
						}
					}
				}

				file, err := os.OpenFile(resolvedPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) // #nosec G302,G304 - Path is validated and sandboxed
				if err != nil {
					return nil, fmt.Errorf("append failed: %w", err)
				}
				defer func() {
					// Check for errors during file close
					if cerr := file.Close(); err == nil && cerr != nil {
						err = fmt.Errorf("failed to close file: %w", cerr)
					}
				}()

				if _, err := file.WriteString(finalContent); err != nil {
					return nil, fmt.Errorf("append write failed: %w", err)
				}

				info, _ := os.Stat(resolvedPath)
				return map[string]interface{}{
					schemaPath:     resolvedPath,
					schemaExists:   true,
					schemaSize:     info.Size(),
					schemaModified: info.ModTime().Format(time.RFC3339),
				}, nil

			case schemaExists:
				info, err := os.Stat(resolvedPath)
				if err != nil {
					if os.IsNotExist(err) {
						return map[string]interface{}{
							schemaPath:   resolvedPath,
							schemaExists: false,
						}, nil
					}
					return nil, fmt.Errorf("stat failed: %w", err)
				}

				return map[string]interface{}{
					schemaPath:     resolvedPath,
					schemaExists:   true,
					schemaSize:     info.Size(),
					schemaModified: info.ModTime().Format(time.RFC3339),
					schemaIsDir:    info.IsDir(),
				}, nil

			case schemaList:
				entries, err := os.ReadDir(resolvedPath)
				if err != nil {
					if os.IsNotExist(err) {
						return map[string]interface{}{
							schemaPath:   resolvedPath,
							schemaExists: false,
						}, nil
					}
					return nil, fmt.Errorf("list failed: %w", err)
				}

				files := []interface{}{}
				for _, entry := range entries {
					info, err := entry.Info()
					if err != nil {
						continue
					}

					files = append(files, map[string]interface{}{
						schemaName:     entry.Name(),
						schemaPath:     filepath.Join(resolvedPath, entry.Name()),
						schemaSize:     info.Size(),
						schemaModified: info.ModTime().Format(time.RFC3339),
						schemaIsDir:    entry.IsDir(),
					})
				}

				return map[string]interface{}{
					schemaPath:   resolvedPath,
					schemaExists: true,
					schemaFiles:  files,
				}, nil

			default:
				return nil, fmt.Errorf("unknown operation: %s", operation)
			}
		},
	}), nil
}

// resolvePath resolves a file path with sandboxing.
func resolvePath(path, baseDir string, allowAbsolute bool) (string, error) {
	// Clean the path
	cleanPath := filepath.Clean(path)

	// If absolute paths are allowed and path is absolute, return it
	if allowAbsolute && filepath.IsAbs(cleanPath) {
		return cleanPath, nil
	}

	// Otherwise, resolve relative to base directory
	resolvedPath := filepath.Join(baseDir, cleanPath)
	absPath, err := filepath.Abs(resolvedPath)
	if err != nil {
		return "", err
	}

	// Ensure the resolved path is within the base directory
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}

	// Check if path is within base directory
	relPath, err := filepath.Rel(absBase, absPath)
	if err != nil {
		return "", err
	}

	// Reject paths that go outside base directory
	if strings.HasPrefix(relPath, "..") {
		return "", fmt.Errorf("path '%s' is outside base directory", path)
	}

	return absPath, nil
}

// ExecNodeBuilder builds command execution nodes.
type ExecNodeBuilder struct {
	Verbose bool
}

func (b *ExecNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "exec",
		Category:    "io",
		Description: "Executes shell commands with restrictions",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaCommand: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Command to execute",
				},
				schemaArgs: map[string]interface{}{
					schemaType:        schemaArray,
					schemaDescription: "Command arguments",
					schemaItems: map[string]interface{}{
						schemaType: schemaString,
					},
				},
				schemaTimeout: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Execution timeout",
					schemaDefault:     defaultTimeoutText,
				},
				"allowed_commands": map[string]interface{}{
					schemaType:        schemaArray,
					schemaDescription: "List of allowed commands (whitelist)",
					schemaItems: map[string]interface{}{
						schemaType: schemaString,
					},
				},
				"env": map[string]interface{}{
					schemaType:        schemaObject,
					schemaDescription: "Environment variables to set",
					"additionalProperties": map[string]interface{}{
						schemaType: schemaString,
					},
				},
				"working_dir": map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Working directory for command",
				},
				"capture_output": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDescription: "Whether to capture command output",
					schemaDefault:     true,
				},
			},
			schemaRequired: []string{schemaCommand},
		},
		OutputSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				"stdout": map[string]interface{}{
					schemaType: schemaString,
				},
				"stderr": map[string]interface{}{
					schemaType: schemaString,
				},
				"exit_code": map[string]interface{}{
					schemaType: schemaInteger,
				},
				schemaDuration: map[string]interface{}{
					schemaType: schemaString,
				},
			},
		},
		Examples: []Example{
			{
				Name:        "List files",
				Description: "List files in current directory",
				Config: map[string]interface{}{
					schemaCommand: "ls",
					schemaArgs:    []interface{}{"-la"},
				},
			},
			{
				Name:        "Run with timeout",
				Description: "Execute command with timeout",
				Config: map[string]interface{}{
					schemaCommand: "sleep",
					schemaArgs:    []interface{}{"5"},
					schemaTimeout: "2s",
				},
			},
			{
				Name:        "Restricted commands",
				Description: "Only allow specific commands",
				Config: map[string]interface{}{
					schemaCommand:      schemaEcho,
					schemaArgs:         []interface{}{schemaHelloWorld},
					"allowed_commands": []string{schemaEcho, "ls", "cat"},
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates an exec node from a definition.
//
//nolint:gocyclo // Complex due to security validations, restrictions, and error handling
func (b *ExecNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	// Get command configuration
	command, ok := def.Config[schemaCommand].(string)
	if !ok || command == "" {
		return nil, fmt.Errorf("command is required")
	}

	// Get arguments
	var args []string
	if argsRaw, ok := def.Config[schemaArgs].([]interface{}); ok {
		for i, arg := range argsRaw {
			argStr, ok := arg.(string)
			if !ok {
				return nil, fmt.Errorf("argument %d must be a string", i)
			}
			args = append(args, argStr)
		}
	}

	// Get timeout
	timeoutStr, _ := def.Config[schemaTimeout].(string)
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil || timeout <= 0 {
		timeout = 30 * time.Second
	}

	// Get allowed commands whitelist
	var allowedCommands []string
	if allowed, ok := def.Config["allowed_commands"].([]interface{}); ok {
		for _, cmd := range allowed {
			if cmdStr, ok := cmd.(string); ok {
				allowedCommands = append(allowedCommands, cmdStr)
			}
		}
	}

	// Get environment variables
	env := make(map[string]string)
	if envMap, ok := def.Config["env"].(map[string]interface{}); ok {
		for k, v := range envMap {
			if vStr, ok := v.(string); ok {
				env[k] = vStr
			}
		}
	}

	// Get working directory
	workingDir, _ := def.Config["working_dir"].(string)

	// Get capture output flag
	captureOutput := true
	if capture, ok := def.Config["capture_output"].(bool); ok {
		captureOutput = capture
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {

			// Check if command is in whitelist
			if len(allowedCommands) > 0 {
				allowed := false
				for _, allowedCmd := range allowedCommands {
					if command == allowedCmd {
						allowed = true
						break
					}
				}
				if !allowed {
					return nil, fmt.Errorf("command '%s' is not in allowed list", command)
				}
			}

			// Create command with timeout context
			execCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			// Create command
			cmd := exec.CommandContext(execCtx, command, args...) // #nosec G204 - Command is user-configured with restrictions

			// Set working directory if specified
			if workingDir != "" {
				cmd.Dir = workingDir
			}

			// Set environment variables
			if len(env) > 0 {
				cmd.Env = os.Environ() // Start with current environment
				for k, v := range env {
					cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
				}
			}

			// Setup output capture
			var stdout, stderr bytes.Buffer
			if captureOutput {
				cmd.Stdout = &stdout
				cmd.Stderr = &stderr
			}

			// Record start time
			startTime := time.Now()

			// Run command
			err := cmd.Run()
			duration := time.Since(startTime)

			// Get exit code
			exitCode := 0
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					exitCode = exitErr.ExitCode()
					// Check if it was killed due to timeout
					if execCtx.Err() == context.DeadlineExceeded {
						return nil, fmt.Errorf("command timed out after %v", timeout)
					}
				} else if execCtx.Err() == context.DeadlineExceeded {
					return nil, fmt.Errorf("command timed out after %v", timeout)
				} else {
					return nil, fmt.Errorf("command failed: %w", err)
				}
			}

			if b.Verbose {
				log.Printf("[%s] Command executed: %s %v (exit: %d, duration: %v)",
					def.Name, command, args, exitCode, duration)
			}

			result := map[string]interface{}{
				schemaCommand:  command,
				schemaArgs:     args,
				"exit_code":    exitCode,
				schemaDuration: duration.String(),
			}

			if captureOutput {
				result["stdout"] = stdout.String()
				result["stderr"] = stderr.String()
			}

			return result, nil
		},
	}), nil
}

// ParallelNodeBuilder builds parallel execution nodes.
type ParallelNodeBuilder struct {
	Verbose bool
}

func (b *ParallelNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "parallel",
		Category:    "flow",
		Description: "Executes multiple operations in parallel",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaTasks: map[string]interface{}{
					schemaType:        schemaArray,
					schemaDescription: "List of tasks to execute in parallel",
					schemaItems: map[string]interface{}{
						schemaType: schemaObject,
						schemaProperties: map[string]interface{}{
							schemaName: map[string]interface{}{
								schemaType:        schemaString,
								schemaDescription: "Task name",
							},
							schemaOperation: map[string]interface{}{
								schemaType:        schemaString,
								schemaDescription: "Operation to perform",
							},
							schemaConfig: map[string]interface{}{
								schemaType:        schemaObject,
								schemaDescription: "Task-specific configuration",
							},
						},
						schemaRequired: []string{schemaName, schemaOperation},
					},
				},
				"max_concurrency": map[string]interface{}{
					schemaType:        schemaInteger,
					schemaDescription: "Maximum number of concurrent tasks",
					schemaMinimum:     1,
					schemaDefault:     10,
				},
				"fail_fast": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDescription: "Stop all tasks if one fails",
					schemaDefault:     false,
				},
				schemaTimeout: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Overall timeout for all tasks",
					schemaDefault:     "5m",
				},
			},
			schemaRequired: []string{schemaTasks},
		},
		OutputSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				"results": map[string]interface{}{
					schemaType:        schemaArray,
					schemaDescription: "Results from all tasks",
				},
				schemaErrors: map[string]interface{}{
					schemaType:        schemaArray,
					schemaDescription: "Errors from failed tasks",
				},
				schemaDuration: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Total execution time",
				},
			},
		},
		Examples: []Example{
			{
				Name:        "Parallel API calls",
				Description: "Fetch data from multiple APIs concurrently",
				Config: map[string]interface{}{
					schemaTasks: []interface{}{
						map[string]interface{}{
							schemaName:      "fetch_users",
							schemaOperation: schemaHttpGet,
							schemaConfig: map[string]interface{}{
								schemaUrl: "https://api.example.com/users",
							},
						},
						map[string]interface{}{
							schemaName:      "fetch_posts",
							schemaOperation: schemaHttpGet,
							schemaConfig: map[string]interface{}{
								schemaUrl: "https://api.example.com/posts",
							},
						},
					},
					"max_concurrency": 5,
				},
			},
			{
				Name:        "Parallel processing with fail-fast",
				Description: "Process multiple items, stop on first failure",
				Config: map[string]interface{}{
					schemaTasks: []interface{}{
						map[string]interface{}{
							schemaName:      "process_1",
							schemaOperation: schemaTransform,
						},
						map[string]interface{}{
							schemaName:      "process_2",
							schemaOperation: schemaTransform,
						},
					},
					"fail_fast":   true,
					schemaTimeout: defaultTimeoutText,
				},
			},
		},
		Since: initialNodeVersion,
	}
}

// Build creates a parallel node from a definition.
//
//nolint:gocyclo // Complex due to concurrent execution handling and error aggregation
func (b *ParallelNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	// Get tasks configuration
	tasksRaw, ok := def.Config[schemaTasks].([]interface{})
	if !ok {
		return nil, fmt.Errorf("tasks must be an array")
	}

	// Parse tasks
	type Task struct {
		Name      string
		Operation string
		Config    map[string]interface{}
	}

	tasks := make([]Task, 0, len(tasksRaw))
	for i, taskRaw := range tasksRaw {
		taskMap, ok := taskRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("task %d must be an object", i)
		}

		name, ok := taskMap[schemaName].(string)
		if !ok || name == "" {
			return nil, fmt.Errorf("task %d missing name", i)
		}

		operation, ok := taskMap[schemaOperation].(string)
		if !ok || operation == "" {
			return nil, fmt.Errorf("task %d missing operation", i)
		}

		config, _ := taskMap[schemaConfig].(map[string]interface{})

		tasks = append(tasks, Task{
			Name:      name,
			Operation: operation,
			Config:    config,
		})
	}

	// Get other configuration
	maxConcurrency := 10
	if mc, ok := def.Config["max_concurrency"].(float64); ok {
		maxConcurrency = int(mc)
	}

	failFast := false
	if ff, ok := def.Config["fail_fast"].(bool); ok {
		failFast = ff
	}

	timeoutStr, _ := def.Config[schemaTimeout].(string)
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil || timeout <= 0 {
		timeout = 5 * time.Minute
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			// Create timeout context
			execCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			// Start time tracking
			startTime := time.Now()

			// Create semaphore for concurrency control
			sem := make(chan struct{}, maxConcurrency)

			// Results collection
			type taskResult struct {
				Name   string
				Result interface{}
				Error  error
			}

			resultsChan := make(chan taskResult, len(tasks))

			// Error channel for fail-fast
			var errChan chan error
			if failFast {
				errChan = make(chan error, 1)
			}

			// Launch tasks
			var wg sync.WaitGroup
			for _, task := range tasks {
				wg.Add(1)

				task := task // Capture loop variable
				go func() {
					defer wg.Done()

					// Acquire semaphore
					select {
					case sem <- struct{}{}:
						defer func() { <-sem }()
					case <-execCtx.Done():
						resultsChan <- taskResult{
							Name:  task.Name,
							Error: fmt.Errorf("timeout waiting for concurrency slot"),
						}
						return
					}

					// Check for early termination
					if failFast {
						select {
						case <-execCtx.Done():
							return
						default:
						}
					}

					// Execute task
					result, err := executeTask(execCtx, task, input)

					// Send result
					resultsChan <- taskResult{
						Name:   task.Name,
						Result: result,
						Error:  err,
					}

					// Handle fail-fast
					if failFast && err != nil {
						select {
						case errChan <- err:
							cancel() // Cancel all other tasks
						default:
						}
					}
				}()
			}

			// Wait for all tasks to complete
			go func() {
				wg.Wait()
				close(resultsChan)
			}()

			// Collect results
			var results []interface{}
			var errors []interface{}
			resultMap := make(map[string]interface{})

			for res := range resultsChan {
				if res.Error != nil {
					errors = append(errors, map[string]interface{}{
						schemaTask: res.Name,
						"error":    res.Error.Error(),
					})
					if b.Verbose {
						log.Printf("[%s] Task %s failed: %v", def.Name, res.Name, res.Error)
					}
				} else {
					results = append(results, map[string]interface{}{
						schemaTask: res.Name,
						"result":   res.Result,
					})
					resultMap[res.Name] = res.Result
					if b.Verbose {
						log.Printf("[%s] Task %s completed successfully", def.Name, res.Name)
					}
				}
			}

			duration := time.Since(startTime)

			// Check if we should fail
			if failFast && len(errors) > 0 {
				return nil, fmt.Errorf("parallel execution failed (fail-fast): %d errors", len(errors))
			}

			if b.Verbose {
				log.Printf("[%s] Parallel execution completed: %d successful, %d failed, duration: %v",
					def.Name, len(results), len(errors), duration)
			}

			return map[string]interface{}{
				"results":      results,
				schemaErrors:   errors,
				schemaDuration: duration.String(),
				"summary": map[string]interface{}{
					"total":      len(tasks),
					"successful": len(results),
					"failed":     len(errors),
				},
			}, nil
		},
	}), nil
}

// executeTask simulates task execution - in a real implementation,
// this would delegate to actual node implementations.
func executeTask(_ context.Context, task struct {
	Name      string
	Operation string
	Config    map[string]interface{}
}, input interface{}) (interface{}, error) {
	// Simulate different operations
	switch task.Operation {
	case schemaHttpGet:
		// Simulate HTTP GET
		time.Sleep(100 * time.Millisecond)
		return map[string]interface{}{
			schemaStatus: 200,
			schemaData:   fmt.Sprintf("Data from %s", task.Name),
		}, nil

	case schemaTransform:
		// Simulate data transformation
		time.Sleep(50 * time.Millisecond)
		return map[string]interface{}{
			schemaTransformed: true,
			schemaTask:        task.Name,
			schemaInput:       input,
		}, nil

	case "error":
		// Simulate error for testing
		return nil, fmt.Errorf("simulated error for task %s", task.Name)

	default:
		return map[string]interface{}{
			schemaTask:      task.Name,
			schemaOperation: task.Operation,
			schemaInput:     input,
		}, nil
	}
}

// LuaNodeBuilder builds Lua script nodes.
type LuaNodeBuilder struct {
	Verbose bool
}

// Metadata returns metadata for the Lua node.
func (b *LuaNodeBuilder) Metadata() Metadata {
	return Metadata{
		Type:        "lua",
		Category:    schemaScript,
		Description: "Execute Lua scripts for custom logic",
		ConfigSchema: map[string]interface{}{
			schemaType: schemaObject,
			schemaProperties: map[string]interface{}{
				schemaScript: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Lua script to execute",
				},
				schemaFile: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Path to Lua script file",
				},
				"sandbox": map[string]interface{}{
					schemaType:        schemaBoolean,
					schemaDescription: "Enable sandboxing (removes io, os, debug, etc)",
					schemaDefault:     true,
				},
				schemaTimeout: map[string]interface{}{
					schemaType:        schemaString,
					schemaDescription: "Script execution timeout",
					schemaDefault:     "5s",
				},
			},
			schemaOneOf: []map[string]interface{}{
				{schemaRequired: []string{schemaScript}},
				{schemaRequired: []string{schemaFile}},
			},
		},
		Examples: []Example{
			{
				Name:        "Filter high scores",
				Description: "Filter items based on score threshold",
				Config: map[string]interface{}{
					schemaScript: `
if input.score > 0.8 then
    return {status = "high", data = input}
else
    return {status = "low", data = input}
end`,
				},
			},
			{
				Name:        "Transform data",
				Description: "Transform input data with custom logic",
				Config: map[string]interface{}{
					schemaScript: `
-- Double all numeric values
local result = {}
for k, v in pairs(input) do
    if type(v) == "number" then
        result[k] = v * 2
    else
        result[k] = v
    end
end
return result`,
				},
			},
		},
	}
}

// Build creates a new Lua script node.
func (b *LuaNodeBuilder) Build(def *yaml.NodeDefinition) (pocket.Node, error) {
	script, hasScript := def.Config[schemaScript].(string)
	file, hasFile := def.Config[schemaFile].(string)

	if !hasScript && !hasFile {
		return nil, fmt.Errorf("either 'script' or 'file' must be specified")
	}

	if hasScript && hasFile {
		return nil, fmt.Errorf("only one of 'script' or 'file' can be specified")
	}

	sandbox := true
	if s, ok := def.Config["sandbox"].(bool); ok {
		sandbox = s
	}

	timeoutStr, _ := def.Config[schemaTimeout].(string)
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil || timeout == 0 {
		timeout = 5 * time.Second
	}

	return pocket.NewNode[any, any](def.Name, pocket.Steps{
		Exec: func(ctx context.Context, input any) (any, error) {
			// Create execution context with timeout
			execCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			// Channel for result
			type result struct {
				value any
				err   error
			}
			resultChan := make(chan result, 1)

			// Execute in goroutine to handle timeout
			go func() {
				l := lua.NewState()

				// Setup sandbox
				if sandbox {
					setupSandbox(l)
				} else {
					lua.OpenLibraries(l)
				}

				// Add custom functions
				addCustomFunctions(l)

				// Convert input to Lua
				pushValue(l, input)
				l.SetGlobal(schemaInput)

				// Load and execute script
				var err error
				if hasScript {
					err = lua.DoString(l, script)
				} else {
					scriptContent, readErr := os.ReadFile(file) // #nosec G304 - Script files are user-configured
					if readErr != nil {
						resultChan <- result{nil, fmt.Errorf("failed to read script file: %w", readErr)}
						return
					}
					err = lua.DoString(l, string(scriptContent))
				}

				if err != nil {
					resultChan <- result{nil, fmt.Errorf("lua error: %w", err)}
					return
				}

				// Get return value
				if l.Top() > 0 {
					// Check if the script returned a value
					val := pullValue(l, -1)
					l.Pop(1)
					resultChan <- result{val, nil}
				} else {
					// No return value, return input unchanged
					resultChan <- result{input, nil}
				}
			}()

			// Wait for result or timeout
			select {
			case res := <-resultChan:
				return res.value, res.err
			case <-execCtx.Done():
				return nil, fmt.Errorf("script execution timed out after %v", timeout)
			}
		},
	}, pocket.WithTimeout(timeout+time.Second)), nil
}

// setupSandbox configures a sandboxed Lua environment.
func setupSandbox(l *lua.State) {
	// Load only safe libraries using the proper Require method
	lua.Require(l, "_G", lua.BaseOpen, true)
	l.Pop(1)
	lua.Require(l, schemaString, lua.StringOpen, true)
	l.Pop(1)
	lua.Require(l, "table", lua.TableOpen, true)
	l.Pop(1)
	lua.Require(l, "math", lua.MathOpen, true)
	l.Pop(1)

	// Remove dangerous functions
	l.PushNil()
	l.SetGlobal("dofile")
	l.PushNil()
	l.SetGlobal("loadfile")
	l.PushNil()
	l.SetGlobal("load")
	l.PushNil()
	l.SetGlobal("loadstring")
	l.PushNil()
	l.SetGlobal("require")
}

// addCustomFunctions adds utility functions to the Lua environment.
func addCustomFunctions(l *lua.State) {
	// Add JSON encode function
	l.Register("json_encode", func(l *lua.State) int {
		value := pullValue(l, 1)
		jsonBytes, err := json.Marshal(value)
		if err != nil {
			l.PushNil()
			l.PushString(err.Error())
			return 2
		}
		l.PushString(string(jsonBytes))
		return 1
	})

	// Add JSON decode function
	l.Register("json_decode", func(l *lua.State) int {
		jsonStr, _ := l.ToString(1)
		var value interface{}
		err := json.Unmarshal([]byte(jsonStr), &value)
		if err != nil {
			l.PushNil()
			l.PushString(err.Error())
			return 2
		}
		pushValue(l, value)
		return 1
	})

	// Add type checking function
	l.Register("type_of", func(l *lua.State) int {
		switch {
		case l.IsNil(1):
			l.PushString("nil")
		case l.IsBoolean(1):
			l.PushString(schemaBoolean)
		case l.IsNumber(1):
			l.PushString(schemaNumber)
		case l.IsString(1):
			l.PushString(schemaString)
		case l.IsTable(1):
			l.PushString("table")
		case l.IsFunction(1):
			l.PushString("function")
		default:
			l.PushString("unknown")
		}
		return 1
	})

	// Add string utilities
	l.Register("str_split", func(l *lua.State) int {
		str, _ := l.ToString(1)
		sep, _ := l.ToString(2)
		if sep == "" {
			sep = " "
		}

		parts := strings.Split(str, sep)
		l.NewTable()
		for i, part := range parts {
			l.PushInteger(i + 1)
			l.PushString(part)
			l.SetTable(-3)
		}
		return 1
	})

	l.Register("str_trim", func(l *lua.State) int {
		str, _ := l.ToString(1)
		l.PushString(strings.TrimSpace(str))
		return 1
	})

	l.Register("str_contains", func(l *lua.State) int {
		str, _ := l.ToString(1)
		substr, _ := l.ToString(2)
		l.PushBoolean(strings.Contains(str, substr))
		return 1
	})

	l.Register("str_replace", func(l *lua.State) int {
		str, _ := l.ToString(1)
		old, _ := l.ToString(2)
		newStr, _ := l.ToString(3)
		count := -1
		if l.Top() >= 4 {
			n, _ := l.ToInteger(4)
			count = n
		}
		l.PushString(strings.Replace(str, old, newStr, count))
		return 1
	})
}

// pushValue converts a Go value to a Lua value and pushes it onto the stack.
func pushValue(l *lua.State, v interface{}) {
	switch val := v.(type) {
	case nil:
		l.PushNil()
	case bool:
		l.PushBoolean(val)
	case int:
		l.PushInteger(val)
	case int64:
		l.PushInteger(int(val))
	case float64:
		l.PushNumber(val)
	case string:
		l.PushString(val)
	case map[string]interface{}:
		l.NewTable()
		for k, v := range val {
			l.PushString(k)
			pushValue(l, v)
			l.SetTable(-3)
		}
	case []interface{}:
		l.NewTable()
		for i, v := range val {
			l.PushInteger(i + 1) // Lua arrays are 1-indexed
			pushValue(l, v)
			l.SetTable(-3)
		}
	default:
		// For unknown types, convert to string
		l.PushString(fmt.Sprintf("%v", val))
	}
}

// pullValue converts a Lua value to a Go value.
func pullValue(l *lua.State, idx int) interface{} {
	switch l.TypeOf(idx) {
	case lua.TypeNil:
		return nil
	case lua.TypeBoolean:
		return l.ToBoolean(idx)
	case lua.TypeNumber:
		n, _ := l.ToNumber(idx)
		// Check if it's an integer
		if n == float64(int(n)) {
			return int(n)
		}
		return n
	case lua.TypeString:
		s, _ := l.ToString(idx)
		return s
	case lua.TypeTable:
		// Build a simple map
		m := make(map[string]interface{})

		// Push a copy of the table to avoid modifying the original
		l.PushValue(idx)

		// Push nil to start iteration
		l.PushNil()

		// Iterate through the table (now at -2)
		for l.Next(-2) {
			// Stack now has: -1 = value, -2 = key, -3 = table
			// Copy key since Next will consume it
			l.PushValue(-2)
			// Stack: -1 = key (copy), -2 = value, -3 = key (original), -4 = table

			var key string
			if l.IsNumber(-1) {
				n, _ := l.ToNumber(-1)
				key = fmt.Sprintf("%g", n)
			} else {
				key, _ = l.ToString(-1)
			}
			l.Pop(1) // Pop the key copy
			// Stack: -1 = value, -2 = key (original), -3 = table

			// Get the value recursively
			value := pullValue(l, -1)
			m[key] = value

			// Pop value, keep key for next iteration
			l.Pop(1)
			// Stack: -1 = key, -2 = table
		}

		// Pop the table copy
		l.Pop(1)

		return m
	default:
		return nil
	}
}
