package system

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// Every auto-code route must be registered on the group that carries the auth middleware.
func TestAutoCodeRoutesUseAuthenticatedGroup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	private := r.Group("", func(c *gin.Context) { c.AbortWithStatus(http.StatusUnauthorized) })
	new(AutoCodeRouter).InitAutoCodeRouter(private)

	want := map[string]bool{"/autoCode/llmAuto": false, "/autoCode/initMenu": false, "/autoCode/initAPI": false, "/autoCode/initDictionary": false}
	for _, route := range r.Routes() {
		if _, ok := want[route.Path]; ok {
			want[route.Path] = true
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(route.Method, route.Path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: got %d, want 401", route.Method, route.Path, w.Code)
		}
	}
	for path, seen := range want {
		if !seen {
			t.Errorf("%s is not registered", path)
		}
	}
}
