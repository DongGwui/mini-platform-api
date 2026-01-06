package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/mini-platform/api/internal/interface/http/response"
)

// Recovery middleware recovers from panics and returns a 500 error
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v\n%s", err, debug.Stack())
				response.InternalError(w, "internal server error")
			}
		}()

		next.ServeHTTP(w, r)
	})
}
