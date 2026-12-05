package yriser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func SendSlack(ctx context.Context, webhook string, assessment Assessment) error {
	statistics := fmt.Sprintf("🏷️ %d Total Tags\n✅ %d Correctly tagged (%.2f%%)\n📊 %d Errors (%.2f%%)\n⚠️ %d Missing required tags (%.2f%%)\n🛑 %d Resources with other tags (%.2f%%)\n❌ %d Without tag (%.2f%%)",
		assessment.TotalTags, assessment.CorrectTags, percentage(assessment.CorrectTags, assessment.TotalTags),
		assessment.TagErrors, percentage(assessment.TagErrors, assessment.TotalTags),
		assessment.MissingTags, percentage(assessment.MissingTags, assessment.TotalTags),
		assessment.OtherTags, percentage(assessment.OtherTags, assessment.TotalTags),
		assessment.WithoutTags, percentage(assessment.WithoutTags, assessment.TotalTags))
	intro := fmt.Sprintf("Hi there 👋\n\n*Yriser*, FinOps tool to perform AWS tagging best practices.\n\nI have just finished the scan on account *%s* (%s) with a total of *%d resources scanned*.", assessment.AccountID, assessment.Region, assessment.TotalResources)
	payload := map[string]any{
		"blocks": []any{
			map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": intro}},
			map[string]any{"type": "divider"},
			map[string]any{"type": "section", "text": map[string]any{"type": "plain_text", "text": statistics, "emoji": true}},
			map[string]any{"type": "divider"},
			map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": fmt.Sprintf("Used parameters `-%s -%s -%s`", assessment.Region, assessment.AccountID, assessment.Provider)}},
			map[string]any{"type": "divider"},
			map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": "Version " + Version + " | <https://join.slack.com/t/yrisgroupe/shared_invite/zt-1q51z8dmv-GC0XzUSclzBnUQ0tpKhznw|Join us>"}},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("could not prepare Slack notification: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("could not prepare Slack request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("could not send Slack notification: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("Slack returned HTTP status %d", response.StatusCode)
	}
	return nil
}

func percentage(value, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(value) * 100 / float64(total)
}
