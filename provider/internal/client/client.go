// Package client talks HTTP to the Drift world API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Object is a station object as the world API returns it.
type Object struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Origin     string `json:"origin"`
	Health     int64  `json:"health"`
	Status     string `json:"status"`
	ModuleKind string `json:"module_kind,omitempty"`
	ParentID   string `json:"parent_id,omitempty"`
	Port       string `json:"port,omitempty"`
	ModuleID   string `json:"module_id,omitempty"`
	Capacity   int64  `json:"capacity,omitempty"`
	Strength   int64  `json:"strength,omitempty"`
	Model      string `json:"model,omitempty"`
	Occupant   string `json:"occupant,omitempty"`
	Occupied   bool   `json:"occupied,omitempty"`
}

// Manifest is the passenger list from the ferry's on-board system.
type Manifest struct {
	Passengers []string `json:"passengers"`
	Cargo      []string `json:"cargo"`
	Docked     bool     `json:"docked"`
}

// Input holds the attributes a client may set.
type Input struct {
	Name       string `json:"name,omitempty"`
	ModuleKind string `json:"module_kind,omitempty"`
	ParentID   string `json:"parent_id,omitempty"`
	Port       string `json:"port,omitempty"`
	ModuleID   string `json:"module_id,omitempty"`
	Capacity   int64  `json:"capacity,omitempty"`
	Strength   int64  `json:"strength,omitempty"`
	Model      string `json:"model,omitempty"`
	Occupant   string `json:"occupant,omitempty"`
}

// APIError is a rule violation reported by the world, e.g. an exceeded energy budget.
type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Summary string `json:"summary"`
	Detail  string `json:"detail"`
	Field   string `json:"field"`
}

func (e *APIError) Error() string { return e.Summary + ": " + e.Detail }

// IsNotFound reports whether err means the object does not exist (any more).
func IsNotFound(err error) bool {
	var e *APIError
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}

// Client is a world API client.
type Client struct {
	Endpoint string
	HTTP     *http.Client
}

// New creates a client for the given base URL, e.g. http://world-api:8080.
func New(endpoint string) *Client {
	return &Client{Endpoint: endpoint, HTTP: &http.Client{Timeout: 15 * time.Second}}
}

// Create adds an object to a collection (modules, solar-arrays, shields).
func (c *Client) Create(ctx context.Context, collection string, in Input) (*Object, error) {
	var o Object
	return &o, c.do(ctx, http.MethodPost, "/v1/"+collection, in, &o)
}

// Get reads an object.
func (c *Client) Get(ctx context.Context, collection, id string) (*Object, error) {
	var o Object
	return &o, c.do(ctx, http.MethodGet, "/v1/"+collection+"/"+id, nil, &o)
}

// Update changes an object in place.
func (c *Client) Update(ctx context.Context, collection, id string, in Input) (*Object, error) {
	var o Object
	return &o, c.do(ctx, http.MethodPut, "/v1/"+collection+"/"+id, in, &o)
}

// Delete removes an object.
func (c *Client) Delete(ctx context.Context, collection, id string) error {
	return c.do(ctx, http.MethodDelete, "/v1/"+collection+"/"+id, nil, nil)
}

// Manifest reads the passenger list. Only the ferry's endpoint has one.
func (c *Client) Manifest(ctx context.Context) (*Manifest, error) {
	var m Manifest
	return &m, c.do(ctx, http.MethodGet, "/v1/manifest", nil, &m)
}

// Adopt marks an object as managed in code.
func (c *Client) Adopt(ctx context.Context, id string) (*Object, error) {
	var o Object
	return &o, c.do(ctx, http.MethodPost, "/v1/objects/"+id+"/adopt", nil, &o)
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Endpoint+path, r)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "drift-station-provider")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("Welt-API unter %s nicht erreichbar: %w", c.Endpoint, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var wrapper struct {
			Error *APIError `json:"error"`
		}
		if json.Unmarshal(data, &wrapper) != nil || wrapper.Error == nil {
			return &APIError{Status: resp.StatusCode, Code: "http", Summary: "Unerwartete Antwort der Welt-API",
				Detail: fmt.Sprintf("%s %s: %s %s", method, path, resp.Status, bytes.TrimSpace(data))}
		}
		wrapper.Error.Status = resp.StatusCode
		return wrapper.Error
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}
