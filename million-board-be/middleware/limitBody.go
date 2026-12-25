package middleware

import "net/http"

// every request is a small json object
const maxBodyBytes = 4 << 10

func LimitBodyMiddleware(next http.Handler) http.Handler {
	return http.MaxBytesHandler(next, maxBodyBytes)
}
