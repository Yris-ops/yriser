package yriser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendSlackPostsAssessmentSummary(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected Slack request: %s %s", request.Method, request.Header.Get("Content-Type"))
		}
		var payload map[string]any
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		data, _ := json.Marshal(payload)
		if !strings.Contains(string(data), "123456789012") || !strings.Contains(string(data), "Total Tags") {
			t.Errorf("Slack payload is missing assessment details: %s", data)
		}
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	err := SendSlack(context.Background(), server.URL, Assessment{
		Provider: "AWS", AccountID: "123456789012", Region: "us-east-1", TotalResources: 4,
		TotalTags: 5, CorrectTags: 3, TagErrors: 1, OtherTags: 0, WithoutTags: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSendSlackRejectsNonSuccessStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	if err := SendSlack(context.Background(), server.URL, Assessment{}); err == nil {
		t.Fatal("expected an error for a rejected Slack webhook request")
	}
}
