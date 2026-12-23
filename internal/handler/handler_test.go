package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandlersRejectInvalidRequests(t *testing.T) {
	h := New(nil, time.Hour)

	tests := []struct {
		name    string
		method  string
		target  string
		body    string
		handler http.HandlerFunc
	}{
		{
			name:    "list without user_id",
			method:  http.MethodGet,
			target:  "/schedules",
			handler: h.ListSchedules,
		},
		{
			name:    "get without user_id",
			method:  http.MethodGet,
			target:  "/schedule?schedule_id=1",
			handler: h.GetSchedule,
		},
		{
			name:    "get with invalid schedule_id",
			method:  http.MethodGet,
			target:  "/schedule?user_id=001234&schedule_id=abc",
			handler: h.GetSchedule,
		},
		{
			name:    "next takings without user_id",
			method:  http.MethodGet,
			target:  "/next_takings",
			handler: h.NextTakings,
		},
		{
			name:    "create with invalid JSON",
			method:  http.MethodPost,
			target:  "/schedule",
			body:    `{`,
			handler: h.CreateSchedule,
		},
		{
			name:    "create without drug_name",
			method:  http.MethodPost,
			target:  "/schedule",
			body:    `{"user_id":"001234","period_minutes":60}`,
			handler: h.CreateSchedule,
		},
		{
			name:    "create with invalid interval",
			method:  http.MethodPost,
			target:  "/schedule",
			body:    `{"user_id":"001234","drug_name":"Test","period_minutes":0}`,
			handler: h.CreateSchedule,
		},
		{
			name:    "create with invalid duration",
			method:  http.MethodPost,
			target:  "/schedule",
			body:    `{"user_id":"001234","drug_name":"Test","period_minutes":60,"period_days":0}`,
			handler: h.CreateSchedule,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(
				tt.method,
				tt.target,
				strings.NewReader(tt.body),
			)
			response := httptest.NewRecorder()

			tt.handler.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf(
					"expected status %d, got %d: %s",
					http.StatusBadRequest,
					response.Code,
					response.Body.String(),
				)
			}
		})
	}
}
