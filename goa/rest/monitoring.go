package rest

import (
	"net/http"

	"github.com/evstrART/go_kit/logger"
)

func (s *server) InitMonitoringRoutes(pathPrefix string) {
	s.Router().GoaMuxer().Handle("GET", pathPrefix+"/ping", s.ping())
	s.Router().GoaMuxer().Handle("GET", pathPrefix+"/liveliness", s.liveliness())
	s.Router().GoaMuxer().Handle("GET", pathPrefix+"/readiness", s.readiness())
}

func (s *server) ping() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)

		_, err := w.Write([]byte("Pong"))
		if err != nil {
			logger.Error(r.Context(), logger.P0, "error with response on 'ping': "+err.Error())
		}
	})
}

func (s *server) liveliness() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)

		_, err := w.Write([]byte(`{"status":"ok"}`))
		if err != nil {
			logger.Error(r.Context(), logger.P0, "error with sending response: "+err.Error())

			return
		}
	})
}

func (s *server) readiness() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)

		_, err := w.Write([]byte(`{"status":"ok"}`))
		if err != nil {
			logger.Error(r.Context(), logger.P0, "error with sending response: "+err.Error())

			return
		}
	})
}
