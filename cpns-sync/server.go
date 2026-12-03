package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Server exposes the same paths the TELISIK backend used, so the web and CMS
// only change their base URL.
type Server struct {
	Service *Service
	Store   interface{ Ping(context.Context) error }
	Config  Config
}

func (srv *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", srv.health)
	mux.HandleFunc("GET /v1/api/public/cpns-2026/meta", srv.meta)
	mux.HandleFunc("GET /v1/api/public/cpns-2026/summary", srv.summary)
	mux.HandleFunc("GET /v1/api/public/cpns-2026/data", srv.data)
	mux.HandleFunc("GET /v1/api/public/cpns-2026/formasi/{index}", srv.detail)
	mux.HandleFunc("GET /v1/api/admin/cpns-2026/status", srv.admin(srv.status))
	mux.HandleFunc("POST /v1/api/admin/cpns-2026/refresh", srv.admin(srv.refresh))
	return srv.cors(logRequests(mux))
}

// ---------- responses (same envelope as the TELISIK backend) ----------

func writeJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	message := "Success"
	if code >= 400 {
		message = fmt.Sprint(payload)
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"code": code, "message": message, "payload": payload})
}

func writeRaw(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write([]byte(`{"code":200,"message":"Success","payload":`))
	w.Write(body)
	w.Write([]byte(`}`))
}

func writeError(w http.ResponseWriter, err error) {
	var httpErr HTTPError
	if errors.As(err, &httpErr) {
		writeJSON(w, httpErr.Code, httpErr.Message)
		return
	}
	log.Printf("error: %v", err)
	writeJSON(w, http.StatusInternalServerError, err.Error())
}

// ---------- middleware ----------

func (srv *Server) originAllowed(origin string) bool {
	for _, allowed := range srv.Config.AllowedOrigins {
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

func (srv *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && srv.originAllowed(origin) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, If-None-Match")
			h.Set("Access-Control-Expose-Headers", "ETag")
			h.Set("Access-Control-Max-Age", "3600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path != "/healthz" {
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.code, time.Since(start).Round(time.Millisecond))
		}
	})
}

// admin accepts a TELISIK login token of an admin (same JWT secret).
func (srv *Server) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if srv.Config.JWTSecret == "" {
			writeJSON(w, http.StatusServiceUnavailable, "JWT_SECRET_KEY belum diatur")
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if raw == "" {
			writeJSON(w, http.StatusUnauthorized, "Missing or malformed JWT")
			return
		}
		token, err := jwt.Parse(raw, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(srv.Config.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			writeJSON(w, http.StatusUnauthorized, "Invalid or expired JWT")
			return
		}
		claims, _ := token.Claims.(jwt.MapClaims)
		if role, _ := claims["roles"].(string); role != "admin" {
			writeJSON(w, http.StatusForbidden, "Invalid Role")
			return
		}
		next(w, r)
	}
}

// ---------- handlers ----------

func (srv *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := srv.Store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, "database tidak terhubung")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true, "ready": srv.Service.Status().Ready})
}

func (srv *Server) meta(w http.ResponseWriter, r *http.Request) {
	meta, err := srv.Service.Meta()
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	writeJSON(w, http.StatusOK, meta)
}

func (srv *Server) summary(w http.ResponseWriter, r *http.Request) {
	body, err := srv.Service.Summary()
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeRaw(w, body)
}

// data is every formation in compact form, gzip-compressed, with the version
// as ETag so an unchanged copy costs a 304.
func (srv *Server) data(w http.ResponseWriter, r *http.Request) {
	plain, gz, version, err := srv.Service.Data()
	if err != nil {
		writeError(w, err)
		return
	}
	h := w.Header()
	h.Set("ETag", `"`+version+`"`)
	h.Set("Cache-Control", "no-cache")
	h.Add("Vary", "Accept-Encoding")
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, version) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", "application/json; charset=utf-8")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		h.Set("Content-Length", strconv.Itoa(len(gz)))
		w.Write(gz)
		return
	}
	h.Set("Content-Length", strconv.Itoa(len(plain)))
	w.Write(plain)
}

func (srv *Server) detail(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, "formasi tidak ditemukan")
		return
	}
	detail, err := srv.Service.Detail(index, r.URL.Query().Get("v"))
	if errors.Is(err, ErrVersion) {
		writeJSON(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, http.StatusOK, detail)
}

func (srv *Server) status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, srv.Service.Status())
}

func (srv *Server) refresh(w http.ResponseWriter, r *http.Request) {
	status, err := srv.Service.Refresh(r.Context())
	if err != nil {
		writeJSON(w, http.StatusBadGateway, "gagal memperbarui: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, status)
}
