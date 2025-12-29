package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type DB struct {
	*sql.DB
}

type Endpoint struct {
	ID        string    `json:"id"`
	EndpointID string   `json:"endpoint_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	IsActive  bool      `json:"is_active"`
}

type Request struct {
	ID          string            `json:"id"`
	EndpointID  string            `json:"endpoint_id"`
	Method      string            `json:"method"`
	Headers     map[string]string `json:"headers"`
	BodyBase64  *string           `json:"body_base64,omitempty"`
	QueryParams map[string]string `json:"query_params,omitempty"`
	RemoteIP    string            `json:"remote_ip"`
	CreatedAt   time.Time         `json:"created_at"`
}

func NewDB(connStr string) (*DB, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{db}, nil
}

func (db *DB) CreateEndpoint(endpointID string, expiresAt *time.Time) (*Endpoint, error) {
	query := `
		INSERT INTO endpoints (endpoint_id, expires_at)
		VALUES ($1, $2)
		RETURNING id, endpoint_id, created_at, expires_at, is_active
	`
	
	var endpoint Endpoint
	err := db.QueryRow(query, endpointID, expiresAt).Scan(
		&endpoint.ID,
		&endpoint.EndpointID,
		&endpoint.CreatedAt,
		&endpoint.ExpiresAt,
		&endpoint.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create endpoint: %w", err)
	}

	return &endpoint, nil
}

func (db *DB) GetEndpoint(endpointID string) (*Endpoint, error) {
	query := `
		SELECT id, endpoint_id, created_at, expires_at, is_active
		FROM endpoints
		WHERE endpoint_id = $1 AND is_active = true
	`
	
	var endpoint Endpoint
	err := db.QueryRow(query, endpointID).Scan(
		&endpoint.ID,
		&endpoint.EndpointID,
		&endpoint.CreatedAt,
		&endpoint.ExpiresAt,
		&endpoint.IsActive,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get endpoint: %w", err)
	}

	// Check expiration
	if endpoint.ExpiresAt != nil && endpoint.ExpiresAt.Before(time.Now()) {
		return nil, nil
	}

	return &endpoint, nil
}

func (db *DB) SaveRequest(req *Request) error {
	query := `
		INSERT INTO requests (endpoint_id, method, headers, body_base64, query_params, remote_ip)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	
	headersJSON, err := jsonifyMap(req.Headers)
	if err != nil {
		return fmt.Errorf("failed to marshal headers: %w", err)
	}

	queryParamsJSON, err := jsonifyMap(req.QueryParams)
	if err != nil {
		return fmt.Errorf("failed to marshal query params: %w", err)
	}

	var bodyBase64 sql.NullString
	if req.BodyBase64 != nil {
		bodyBase64 = sql.NullString{String: *req.BodyBase64, Valid: true}
	}

	err = db.QueryRow(
		query,
		req.EndpointID,
		req.Method,
		headersJSON,
		bodyBase64,
		queryParamsJSON,
		req.RemoteIP,
	).Scan(&req.ID, &req.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to save request: %w", err)
	}

	return nil
}

func (db *DB) GetRequests(endpointID string, limit int) ([]*Request, error) {
	query := `
		SELECT id, endpoint_id, method, headers, body_base64, query_params, remote_ip, created_at
		FROM requests
		WHERE endpoint_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := db.Query(query, endpointID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query requests: %w", err)
	}
	defer rows.Close()

	var requests []*Request
	for rows.Next() {
		var req Request
		var headersJSON, queryParamsJSON string
		var bodyBase64 sql.NullString

		err := rows.Scan(
			&req.ID,
			&req.EndpointID,
			&req.Method,
			&headersJSON,
			&bodyBase64,
			&queryParamsJSON,
			&req.RemoteIP,
			&req.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan request: %w", err)
		}

		req.Headers, err = unjsonifyMap(headersJSON)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal headers: %w", err)
		}

		req.QueryParams, err = unjsonifyMap(queryParamsJSON)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal query params: %w", err)
		}

		if bodyBase64.Valid {
			req.BodyBase64 = &bodyBase64.String
		}

		requests = append(requests, &req)
	}

	return requests, nil
}

func (db *DB) GetRequestByID(requestID string) (*Request, error) {
	query := `
		SELECT id, endpoint_id, method, headers, body_base64, query_params, remote_ip, created_at
		FROM requests
		WHERE id = $1
	`

	var req Request
	var headersJSON, queryParamsJSON string
	var bodyBase64 sql.NullString

	err := db.QueryRow(query, requestID).Scan(
		&req.ID,
		&req.EndpointID,
		&req.Method,
		&headersJSON,
		&bodyBase64,
		&queryParamsJSON,
		&req.RemoteIP,
		&req.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}

	req.Headers, err = unjsonifyMap(headersJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal headers: %w", err)
	}

	req.QueryParams, err = unjsonifyMap(queryParamsJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal query params: %w", err)
	}

	if bodyBase64.Valid {
		req.BodyBase64 = &bodyBase64.String
	}

	return &req, nil
}

