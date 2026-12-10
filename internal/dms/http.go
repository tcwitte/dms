package dms

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type API struct {
	Service   *Service
	Logger    *slog.Logger
	MaxUpload int64
}

func (a *API) Handler(auth func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("POST /documents", a.create)
	mux.HandleFunc("GET /documents", a.list)
	mux.HandleFunc("GET /documents/{id}", a.get)
	mux.HandleFunc("PUT /documents/{id}/metadata", a.updateMetadata)
	mux.HandleFunc("PUT /documents/{id}/binary", a.updateBinary)
	mux.HandleFunc("GET /documents/{id}/binary", a.getBinary)
	mux.HandleFunc("DELETE /documents/{id}", a.delete)
	mux.HandleFunc("GET /documents/{id}/versions", a.versions)
	mux.HandleFunc("GET /documents/{id}/versions/{version}", a.version)
	mux.HandleFunc("GET /documents/{id}/versions/{version}/binary", a.getBinary)
	var h http.Handler = mux
	if auth != nil {
		h = auth(h)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.Logger != nil {
			a.Logger.Info("request", "method", r.Method, "path", r.URL.Path)
		}
		h.ServeHTTP(w, r)
	})
}

func (a *API) create(w http.ResponseWriter, r *http.Request) {
	max := a.MaxUpload
	if max <= 0 {
		max = 32 << 20
	}
	r.Body = http.MaxBytesReader(w, r.Body, max+(1<<20))
	if err := r.ParseMultipartForm(max); err != nil {
		writeError(w, ErrInvalid)
		return
	}
	f, head, err := r.FormFile("file")
	if err != nil {
		writeError(w, ErrInvalid)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(data)) > max {
		writeError(w, ErrInvalid)
		return
	}
	days, err := strconv.Atoi(r.FormValue("retention_days"))
	if err != nil {
		writeError(w, ErrInvalid)
		return
	}
	d, err := a.Service.Create(r.FormValue("author"), r.FormValue("name"), days, data, head.Header.Get("Content-Type"))
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("ETag", d.ETag())
	w.Header().Set("Location", "/documents/"+d.ID)
	writeJSON(w, http.StatusCreated, d)
}

func (a *API) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := parseBound(q.Get("limit"), 50, 100)
	if err != nil || limit == 0 {
		writeError(w, ErrInvalid)
		return
	}
	offset, err := parseBound(q.Get("offset"), 0, 1<<31)
	if err != nil {
		writeError(w, ErrInvalid)
		return
	}
	f := Filter{Author: q.Get("author"), Name: q.Get("name"), Limit: limit, Offset: offset}
	for key, dst := range map[string]**time.Time{"created_from": &f.CreatedFrom, "created_to": &f.CreatedTo, "updated_from": &f.UpdatedFrom, "updated_to": &f.UpdatedTo} {
		if q.Get(key) != "" {
			t, e := time.Parse(time.RFC3339, q.Get(key))
			if e != nil {
				writeError(w, ErrInvalid)
				return
			}
			*dst = &t
		}
	}
	docs, err := a.Service.List(f)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": docs, "limit": limit, "offset": offset})
}

func (a *API) get(w http.ResponseWriter, r *http.Request) {
	d, err := a.Service.Get(r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("ETag", d.ETag())
	writeJSON(w, http.StatusOK, d)
}

func (a *API) updateMetadata(w http.ResponseWriter, r *http.Request) {
	expected, err := ParseIfMatch(r)
	if err != nil {
		writeError(w, ErrPrecondition)
		return
	}
	var body map[string]json.RawMessage
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err = dec.Decode(&body); err != nil {
		writeError(w, ErrInvalid)
		return
	}
	var trailing any
	if err = dec.Decode(&trailing); err != io.EOF {
		writeError(w, ErrInvalid)
		return
	}
	if len(body) != 1 || (body["author"] == nil && body["name"] == nil) {
		writeError(w, ErrInvalid)
		return
	}
	var key, value string
	if body["author"] != nil {
		key = "author"
		err = json.Unmarshal(body[key], &value)
	} else {
		key = "name"
		err = json.Unmarshal(body[key], &value)
	}
	if err != nil {
		writeError(w, ErrInvalid)
		return
	}
	d, err := a.Service.UpdateMetadata(r.PathValue("id"), expected, key, value)
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("ETag", d.ETag())
	writeJSON(w, http.StatusOK, d)
}

func (a *API) updateBinary(w http.ResponseWriter, r *http.Request) {
	expected, err := ParseIfMatch(r)
	if err != nil {
		writeError(w, ErrPrecondition)
		return
	}
	max := a.MaxUpload
	if max <= 0 {
		max = 32 << 20
	}
	r.Body = http.MaxBytesReader(w, r.Body, max)
	data, err := io.ReadAll(r.Body)
	if err != nil || int64(len(data)) > max {
		writeError(w, ErrInvalid)
		return
	}
	d, err := a.Service.UpdateBinary(r.PathValue("id"), expected, data, r.Header.Get("Content-Type"))
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("ETag", d.ETag())
	writeJSON(w, http.StatusOK, d)
}

func (a *API) getBinary(w http.ResponseWriter, r *http.Request) {
	n := int64(0)
	if s := r.PathValue("version"); s != "" {
		parsed, err := strconv.ParseInt(s, 10, 64)
		if err != nil || parsed < 1 {
			writeError(w, ErrInvalid)
			return
		}
		n = parsed
	}
	data, media, err := a.Service.Binary(r.PathValue("id"), n)
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", media)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (a *API) delete(w http.ResponseWriter, r *http.Request) {
	expected, err := ParseIfMatch(r)
	if err != nil {
		writeError(w, ErrPrecondition)
		return
	}
	if err = a.Service.Delete(r.PathValue("id"), expected); err != nil {
		a.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) versions(w http.ResponseWriter, r *http.Request) {
	d, err := a.Service.Get(r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": d.Versions})
}

func (a *API) version(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.ParseInt(r.PathValue("version"), 10, 64)
	if err != nil || n < 1 {
		writeError(w, ErrInvalid)
		return
	}
	v, err := a.Service.GetVersion(r.PathValue("id"), n)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func parseBound(raw string, fallback, max int64) (int64, error) {
	if raw == "" {
		return fallback, nil
	}
	n, e := strconv.ParseInt(raw, 10, 64)
	if e != nil || n < 0 || n > max {
		return 0, ErrInvalid
	}
	return n, nil
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrPrecondition):
		status = http.StatusPreconditionFailed
	case errors.Is(err, ErrExists):
		status = http.StatusConflict
	}
	message := err.Error()
	if status == http.StatusInternalServerError {
		message = "internal server error"
	}
	writeJSON(w, status, map[string]string{"error": message})
}
func (a *API) fail(w http.ResponseWriter, err error) {
	if a.Logger != nil {
		if errors.Is(err, ErrInvalid) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrPrecondition) || errors.Is(err, ErrExists) {
			a.Logger.Warn("request rejected", "error", err)
		} else {
			a.Logger.Error("request failed", "error", err)
		}
	}
	writeError(w, err)
}
