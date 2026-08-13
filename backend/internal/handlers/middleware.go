package handlers

import "net/http"

// CORS mengizinkan frontend React (yang jalan di origin/port berbeda)
// untuk mengakses API ini. Untuk technical test ini cukup allow-all;
// di production sebaiknya dibatasi ke origin frontend yang spesifik.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
