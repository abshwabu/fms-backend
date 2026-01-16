package infrastructure

import (
	"log"
	"net/http"
	"os"
	"time"
)

var logFile *os.File

// InitLogger initializes the global log file.
func InitLogger(filePath string) error {
	var err error
	logFile, err = os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	return nil
}

// CloseLogger closes the log file if it is open.
func CloseLogger() {
	if logFile != nil {
		logFile.Close()
	}
}

// LoggingMiddleware logs the details of each request to the file specified in InitLogger.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &responseWriter{w, http.StatusOK}
		next.ServeHTTP(rw, r)

		duration := time.Since(start)

		if logFile != nil {
			logger := log.New(logFile, "", 0)
			logger.Printf("%s | %s | %s | %d | %s", start.Format(time.RFC3339), r.Method, r.RequestURI, rw.statusCode, duration)
		} else {
			// Fallback or additional logging to stdout
			log.Printf("%s | %s | %s | %d | %s", start.Format(time.RFC3339), r.Method, r.RequestURI, rw.statusCode, duration)
		}
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
