package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type testHandler struct{}

func (testHandler) Test(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "success"})
}

func TestSwaggerDocsAPIRedirect(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	SetUpRouter(r, testHandler{})

	req := httptest.NewRequest(http.MethodGet, "/docs/api", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("GET /docs/api status = %d, want %d", rec.Code, http.StatusMovedPermanently)
	}
	if location := rec.Header().Get("Location"); location != "/docs/api/index.html" {
		t.Fatalf("GET /docs/api Location = %q, want %q", location, "/docs/api/index.html")
	}
}

func TestSwaggerSpecRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	SetUpRouter(r, testHandler{})

	req := httptest.NewRequest(http.MethodGet, "/docs/api/doc.json", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /docs/api/doc.json status = %d, want %d", rec.Code, http.StatusOK)
	}
}
