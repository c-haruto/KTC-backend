package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegisterUser_InvalidInput(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{name: "名前が空", body: `{"name": "", "age": 25}`, want: http.StatusBadRequest},
		{name: "年齢が19", body: `{"name": "taro", "age": 19}`, want: http.StatusBadRequest},
		{name: "年齢が81", body: `{"name": "taro", "age": 81}`, want: http.StatusBadRequest},
		{name: "年齢が負", body: `{"name": "taro", "age": -1}`, want: http.StatusBadRequest},
		{name: "年齢が文字列", body: `{"name": "taro", "age": "20"}`, want: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/user", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			RegisterUser(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
