package yriser

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type HistoryComparison struct {
	HasPrevious        bool
	PreviousAt         time.Time
	PreviousScore      float64
	ScoreDelta         float64
	NewFindings        int
	PersistentFindings int
	ResolvedFindings   int
	Trend              []HistoryTrendPoint
}

type HistoryTrendPoint struct {
	At       time.Time
	Score    float64
	Findings int
}

func DefaultHistoryDatabasePath() (string, error) {
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("could not locate user config directory: %w", err)
	}
	return filepath.Join(configDirectory, "yriser", "history.db"), nil
}

func SaveAssessmentHistory(ctx context.Context, path string, assessment *Assessment, config Config) error {
	if path == "" {
		return errors.New("history database path cannot be empty")
	}
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return fmt.Errorf("could not create history database directory: %w", err)
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("could not open history database: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `PRAGMA busy_timeout = 5000`); err != nil {
		return fmt.Errorf("could not configure history database: %w", err)
	}
	if path != ":memory:" {
		if _, err := db.ExecContext(ctx, `PRAGMA journal_mode = WAL`); err != nil {
			return fmt.Errorf("could not enable SQLite write-ahead logging: %w", err)
		}
	}
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS assessment_runs (
			id INTEGER PRIMARY KEY,
			provider TEXT NOT NULL,
			account_id TEXT NOT NULL,
			region TEXT NOT NULL,
			started_at TEXT NOT NULL,
			score REAL NOT NULL,
			total_resources INTEGER NOT NULL,
			total_checks INTEGER NOT NULL,
			compliant_checks INTEGER NOT NULL,
			value_errors INTEGER NOT NULL,
			missing_tags INTEGER NOT NULL,
			other_tags INTEGER NOT NULL,
			untagged_resources INTEGER NOT NULL,
			config_json TEXT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS assessment_runs_lookup
			ON assessment_runs(provider, account_id, region, id DESC);
		CREATE TABLE IF NOT EXISTS assessment_findings (
			run_id INTEGER NOT NULL REFERENCES assessment_runs(id) ON DELETE CASCADE,
			resource_id TEXT NOT NULL,
			tag_key TEXT NOT NULL,
			tag_value TEXT NOT NULL,
			PRIMARY KEY(run_id, resource_id, tag_key)
		);
	`); err != nil {
		return fmt.Errorf("could not initialize history database: %w", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("could not begin history transaction: %w", err)
	}
	defer tx.Rollback()

	comparison := HistoryComparison{}
	trend, err := loadHistoryTrend(ctx, tx, assessment.Provider, assessment.AccountID, assessment.Region)
	if err != nil {
		return err
	}
	comparison.Trend = trend
	var previousRunID int64
	var previousAt string
	err = tx.QueryRowContext(ctx, `
		SELECT id, started_at, score
		FROM assessment_runs
		WHERE provider = ? AND account_id = ? AND region = ?
		ORDER BY id DESC LIMIT 1`,
		assessment.Provider, assessment.AccountID, assessment.Region,
	).Scan(&previousRunID, &previousAt, &comparison.PreviousScore)
	if err == nil {
		comparison.HasPrevious = true
		comparison.PreviousAt, err = time.Parse(time.RFC3339Nano, previousAt)
		if err != nil {
			return fmt.Errorf("could not parse previous assessment timestamp: %w", err)
		}
		comparison.ScoreDelta = assessment.Score - comparison.PreviousScore
		previousFindings, loadErr := loadHistoryFindings(ctx, tx, previousRunID)
		if loadErr != nil {
			return loadErr
		}
		currentFindings := make(map[string]struct{}, len(assessment.Issues))
		for _, issue := range assessment.Issues {
			key := findingIdentity(issue.ResourceID, issue.TagKey)
			currentFindings[key] = struct{}{}
			if _, found := previousFindings[key]; found {
				comparison.PersistentFindings++
			} else {
				comparison.NewFindings++
			}
		}
		for key := range previousFindings {
			if _, found := currentFindings[key]; !found {
				comparison.ResolvedFindings++
			}
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("could not read previous assessment: %w", err)
	}

	configJSON, err := json.Marshal(struct {
		Rules      []TagRule
		Exceptions []TagException
	}{Rules: config.Rules, Exceptions: config.Exceptions})
	if err != nil {
		return fmt.Errorf("could not encode assessment configuration: %w", err)
	}
	result, err := tx.ExecContext(ctx, `
		INSERT INTO assessment_runs (
			provider, account_id, region, started_at, score, total_resources,
			total_checks, compliant_checks, value_errors, missing_tags,
			other_tags, untagged_resources, config_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		assessment.Provider, assessment.AccountID, assessment.Region,
		assessment.StartedAt.UTC().Format(time.RFC3339Nano), assessment.Score,
		assessment.TotalResources, assessment.TotalTags, assessment.CorrectTags,
		assessment.TagErrors, assessment.MissingTags, assessment.OtherTags,
		assessment.WithoutTags, string(configJSON),
	)
	if err != nil {
		return fmt.Errorf("could not save assessment history: %w", err)
	}
	runID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("could not identify saved assessment: %w", err)
	}
	for _, issue := range assessment.Issues {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO assessment_findings(run_id, resource_id, tag_key, tag_value)
			VALUES (?, ?, ?, ?)`,
			runID, issue.ResourceID, issue.TagKey, issue.TagValue,
		); err != nil {
			return fmt.Errorf("could not save finding for %s: %w", issue.ResourceID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("could not commit assessment history: %w", err)
	}
	comparison.Trend = append(comparison.Trend, HistoryTrendPoint{
		At:       assessment.StartedAt,
		Score:    assessment.Score,
		Findings: len(assessment.Issues),
	})
	if len(comparison.Trend) > 10 {
		comparison.Trend = comparison.Trend[len(comparison.Trend)-10:]
	}
	assessment.History = &comparison
	return nil
}

func loadHistoryTrend(ctx context.Context, queryer historyQueryer, provider, accountID, region string) ([]HistoryTrendPoint, error) {
	rows, err := queryer.QueryContext(ctx, `
		SELECT r.started_at, r.score, COUNT(f.resource_id)
		FROM assessment_runs r
		LEFT JOIN assessment_findings f ON f.run_id = r.id
		WHERE r.provider = ? AND r.account_id = ? AND r.region = ?
		GROUP BY r.id
		ORDER BY r.id DESC
		LIMIT 9`, provider, accountID, region)
	if err != nil {
		return nil, fmt.Errorf("could not read assessment trend: %w", err)
	}
	defer rows.Close()
	points := make([]HistoryTrendPoint, 0, 9)
	for rows.Next() {
		var startedAt string
		var point HistoryTrendPoint
		if err := rows.Scan(&startedAt, &point.Score, &point.Findings); err != nil {
			return nil, fmt.Errorf("could not decode assessment trend: %w", err)
		}
		point.At, err = time.Parse(time.RFC3339Nano, startedAt)
		if err != nil {
			return nil, fmt.Errorf("could not parse assessment trend timestamp: %w", err)
		}
		points = append(points, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("could not read assessment trend: %w", err)
	}
	for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
		points[left], points[right] = points[right], points[left]
	}
	return points, nil
}

type historyQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func loadHistoryFindings(ctx context.Context, queryer historyQueryer, runID int64) (map[string]struct{}, error) {
	rows, err := queryer.QueryContext(ctx, `
		SELECT resource_id, tag_key
		FROM assessment_findings
		WHERE run_id = ?`, runID)
	if err != nil {
		return nil, fmt.Errorf("could not read previous assessment findings: %w", err)
	}
	defer rows.Close()
	findings := make(map[string]struct{})
	for rows.Next() {
		var resourceID, tagKey string
		if err := rows.Scan(&resourceID, &tagKey); err != nil {
			return nil, fmt.Errorf("could not decode previous assessment finding: %w", err)
		}
		findings[findingIdentity(resourceID, tagKey)] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("could not read previous assessment findings: %w", err)
	}
	return findings, nil
}

func findingIdentity(resourceID, tagKey string) string {
	return resourceID + "\x00" + tagKey
}
