package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const agentBase = "/api/v1/agents"

type agentRoutes struct {
	db     *pgxpool.Pool
	secret string
}

type agentRow struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Hostname   *string    `json:"hostname,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
}

func WithAgentRoutes(db *pgxpool.Pool, secret string, next http.Handler) http.Handler {
	a := agentRoutes{db, secret}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == agentBase || p == agentBase+"/register" || p == agentBase+"/me" {
			switch p {
			case agentBase:
				if r.Method != http.MethodGet {
					writeAgentErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
					return
				}
				a.list(w, r)
			case agentBase + "/register":
				if r.Method != http.MethodPost {
					writeAgentErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
					return
				}
				a.register(w, r)
			case agentBase + "/me":
				if r.Method != http.MethodGet {
					writeAgentErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
					return
				}
				a.me(w, r)
			}
			return
		}

		if strings.HasPrefix(p, agentBase+"/") {
			id := strings.TrimPrefix(p, agentBase+"/")
			if !validUUID(id) {
				writeAgentErr(w, http.StatusNotFound, "not_found", "Agent not found")
				return
			}
			switch r.Method {
			case http.MethodPatch:
				a.rename(w, r, id)
			case http.MethodDelete:
				a.revoke(w, r, id)
			default:
				writeAgentErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
			}
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a agentRoutes) registration(w http.ResponseWriter, r *http.Request) bool {
	if !credentialMatches(r.Context(), a.db, credentialAgentRegistration, r.Header.Get("X-Registration-Secret"), a.secret) {
		writeAgentErr(w, http.StatusUnauthorized, "unauthorized", "Invalid registration secret")
		return false
	}
	return true
}

func (a agentRoutes) register(w http.ResponseWriter, r *http.Request) {
	if !a.registration(w, r) {
		return
	}
	var in struct {
		Name     string `json:"name"`
		Hostname string `json:"hostname"`
	}
	if !decodeAgent(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Hostname = strings.TrimSpace(in.Hostname)
	if in.Name == "" || len(in.Name) > 120 || len(in.Hostname) > 255 {
		writeAgentErr(w, http.StatusBadRequest, "validation_error", "Invalid agent name or hostname")
		return
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "internal_error", "Could not generate token")
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])

	var id, name string
	var host pgtype.Text
	var created time.Time
	err := a.db.QueryRow(r.Context(), `INSERT INTO agents(name,hostname,token_hash) VALUES($1,NULLIF($2,''),$3) RETURNING id::text,name,hostname,created_at`, in.Name, in.Hostname, hash).Scan(&id, &name, &host, &created)
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not register agent")
		return
	}
	var hostname *string
	if host.Valid {
		hostname = &host.String
	}
	writeAgentJSON(w, http.StatusCreated, map[string]any{"id": id, "name": name, "hostname": hostname, "token": token, "created_at": created})
}

func (a agentRoutes) list(w http.ResponseWriter, r *http.Request) {
	if !a.admin(w, r) {
		return
	}
	rows, err := a.db.Query(r.Context(), `SELECT id::text,name,hostname,status,created_at,last_seen_at,revoked_at FROM agents ORDER BY created_at DESC`)
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not list agents")
		return
	}
	defer rows.Close()
	items := make([]agentRow, 0)
	for rows.Next() {
		var x agentRow
		var host, status pgtype.Text
		var seen, revoked pgtype.Timestamptz
		if err := rows.Scan(&x.ID, &x.Name, &host, &status, &x.CreatedAt, &seen, &revoked); err != nil {
			writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not read agents")
			return
		}
		x.Status = status.String
		if host.Valid {
			x.Hostname = &host.String
		}
		if seen.Valid {
			x.LastSeenAt = &seen.Time
		}
		if revoked.Valid {
			x.RevokedAt = &revoked.Time
		}
		items = append(items, x)
	}
	if err := rows.Err(); err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not read agents")
		return
	}
	writeAgentJSON(w, http.StatusOK, map[string]any{"agents": items, "count": len(items)})
}

func (a agentRoutes) rename(w http.ResponseWriter, r *http.Request, id string) {
	if !a.admin(w, r) {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !decodeAgent(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 120 {
		writeAgentErr(w, http.StatusBadRequest, "validation_error", "Agent name must be between 1 and 120 characters")
		return
	}

	var x agentRow
	var host, status pgtype.Text
	var seen, revoked pgtype.Timestamptz
	err := a.db.QueryRow(r.Context(), `UPDATE agents SET name=$1 WHERE id=$2::uuid RETURNING id::text,name,hostname,status,created_at,last_seen_at,revoked_at`, in.Name, id).Scan(&x.ID, &x.Name, &host, &status, &x.CreatedAt, &seen, &revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		writeAgentErr(w, http.StatusNotFound, "not_found", "Agent not found")
		return
	}
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not rename agent")
		return
	}
	x.Status = status.String
	if host.Valid {
		x.Hostname = &host.String
	}
	if seen.Valid {
		x.LastSeenAt = &seen.Time
	}
	if revoked.Valid {
		x.RevokedAt = &revoked.Time
	}
	writeAgentJSON(w, http.StatusOK, x)
}

func (a agentRoutes) revoke(w http.ResponseWriter, r *http.Request, id string) {
	if !a.admin(w, r) {
		return
	}
	var item agentRow
	var revoked time.Time
	err := a.db.QueryRow(r.Context(), `UPDATE agents SET status='revoked',revoked_at=NOW() WHERE id=$1::uuid AND status='active' RETURNING id::text,name,status,created_at,revoked_at`, id).Scan(&item.ID, &item.Name, &item.Status, &item.CreatedAt, &revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		writeAgentErr(w, http.StatusNotFound, "not_found", "Agent not found or already revoked")
		return
	}
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not revoke agent")
		return
	}
	item.RevokedAt = &revoked
	writeAgentJSON(w, http.StatusOK, item)
}

func (a agentRoutes) me(w http.ResponseWriter, r *http.Request) {
	token := readBearerToken(r)
	if token == "" {
		writeAgentErr(w, http.StatusUnauthorized, "unauthorized", "Bearer token required")
		return
	}
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])
	var x agentRow
	var host pgtype.Text
	var seen pgtype.Timestamptz
	err := a.db.QueryRow(r.Context(), `UPDATE agents SET last_seen_at=NOW() WHERE token_hash=$1 AND status='active' RETURNING id::text,name,hostname,status,created_at,last_seen_at`, hash).Scan(&x.ID, &x.Name, &host, &x.Status, &x.CreatedAt, &seen)
	if errors.Is(err, pgx.ErrNoRows) {
		writeAgentErr(w, http.StatusUnauthorized, "invalid_agent_token", "Invalid or revoked agent token")
		return
	}
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not authenticate agent")
		return
	}
	if host.Valid {
		x.Hostname = &host.String
	}
	if seen.Valid {
		x.LastSeenAt = &seen.Time
	}
	writeAgentJSON(w, http.StatusOK, x)
}

func decodeAgent(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		writeAgentErr(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
		return false
	}
	var extra any
	if d.Decode(&extra) == nil {
		writeAgentErr(w, http.StatusBadRequest, "invalid_json", "Only one JSON object is allowed")
		return false
	}
	return true
}

func writeAgentJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAgentErr(w http.ResponseWriter, status int, code, msg string) {
	writeAgentJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": msg}})
}
