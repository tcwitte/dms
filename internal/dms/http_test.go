package dms

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIfMatchRequiresSingleStrongVersionETag(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  int64
		ok    bool
	}{
		{`"12"`, 12, true},
		{"", 0, false},
		{"12", 0, false},
		{`W/"12"`, 0, false},
		{`"12", "13"`, 0, false},
		{`"*"`, 0, false},
	} {
		r := httptest.NewRequest(http.MethodPut, "/", nil)
		r.Header.Set("If-Match", tc.value)
		got, err := ParseIfMatch(r)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("ParseIfMatch(%q) = %d, %v; want %d, ok=%t", tc.value, got, err, tc.want, tc.ok)
		}
	}
}

func TestMetadataUpdateRejectsMultipleFieldsAndTrailingJSON(t *testing.T) {
	s := &Service{Repo: newMemoryRepo(), Blobs: newMemoryBlobs()}
	d, err := s.Create("author", "name", 10, []byte("binary"), "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	api := (&API{Service: s}).Handler(nil)
	for _, body := range []string{
		`{"author":"other","name":"other"}`,
		`{"author":"other"} {"name":"trailing"}`,
	} {
		r := httptest.NewRequest(http.MethodPut, "/documents/"+d.ID+"/metadata", strings.NewReader(body))
		r.Header.Set("If-Match", d.ETag())
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body %s returned %d, want 400", body, w.Code)
		}
	}
}

func TestListRejectsUnlimitedZeroLimit(t *testing.T) {
	api := (&API{Service: &Service{Repo: newMemoryRepo(), Blobs: newMemoryBlobs()}}).Handler(nil)
	r := httptest.NewRequest(http.MethodGet, "/documents?limit=0", nil)
	w := httptest.NewRecorder()
	api.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("limit=0 returned %d, want 400", w.Code)
	}
}
