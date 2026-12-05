package yriser

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type directoryUploader interface {
	UploadDirectory(context.Context, string, string) error
}

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	options, err := ParseOptions(args)
	if err != nil {
		return err
	}
	switch {
	case options.Help:
		_, err = fmt.Fprintln(stdout, HelpText())
		return err
	case options.AWSHelp:
		_, err = fmt.Fprintln(stdout, AWSHelpText())
		return err
	case options.ShowVersion:
		_, err = fmt.Fprintf(stdout, "Yriser %s\n", Version)
		return err
	case options.ShowConfig:
		configPath, pathErr := ResolveConfigPath(".")
		if pathErr != nil {
			return pathErr
		}
		data, readErr := os.ReadFile(configPath)
		if readErr != nil {
			return fmt.Errorf("could not read %s: %w", configPath, readErr)
		}
		_, err = stdout.Write(data)
		return err
	}

	if !options.HideBanner {
		if banner, readErr := os.ReadFile(filepath.Join("file", "logo.txt")); readErr == nil {
			_, _ = stdout.Write(banner)
		} else {
			_, _ = fmt.Fprintln(stdout, "Yriser - FinOps tag assessment")
		}
	}
	configPath, err := ResolveConfigPath(".")
	if err != nil {
		return err
	}
	configFile, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("could not open %s: %w", configPath, err)
	}
	config, parseErr := ParseConfigFile(configPath, configFile)
	closeErr := configFile.Close()
	if parseErr != nil {
		return parseErr
	}
	if closeErr != nil {
		return closeErr
	}
	if options.HistoryDB == "" {
		options.HistoryDB, err = DefaultHistoryDatabasePath()
		if err != nil {
			return err
		}
	}
	if options.TestMode {
		if len(options.Regions) == 0 {
			options.Regions = []string{"us-east-1"}
		}
		return Execute(ctx, options, config, newSimulatedAWSProvider(config), "output", stdout, stderr, time.Now)
	}
	provider, err := NewAWSProviderWithInventory(ctx, options.Profile, options.InventorySource, options.ConfigAggregator, options.ConfigRegion)
	if err != nil {
		return err
	}
	return Execute(ctx, options, config, provider, "output", stdout, stderr, time.Now)
}

func Execute(ctx context.Context, options Options, config Config, provider Provider, outputDirectory string, stdout, stderr io.Writer, now func() time.Time) error {
	identity, err := provider.Identity(ctx)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(outputDirectory, "csv"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(outputDirectory, "html"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(outputDirectory, "json"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(outputDirectory, "txt"), 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(filepath.Join(outputDirectory, "txt"))

	regions := options.Regions
	if len(regions) == 0 {
		regions = AWSRegions()
	}
	sessionStatus := "AWS Session still valid"
	sourceLabel := "AWS profile"
	source := options.Profile
	if provider.Name() == "AWS (simulation)" {
		sessionStatus = "TEST MODE: simulated AWS data; no AWS calls"
		sourceLabel = "Data source"
		source = "simulated AWS account"
	}
	if _, err := fmt.Fprintf(stdout, "Date: %s\n%s\n\n", now().Format("2006-01-02 15:04:05"), sessionStatus); err != nil {
		return err
	}
	if source == "" {
		source = "default"
	}
	if _, err := fmt.Fprintf(stdout, "This report is being generated using the identity below:\n%s: [%s]\nAWS Filter region: %s\nAWS Account: [%s]\nUser Id: [%s]\nCaller Identity ARN: [%s]\n\n",
		sourceLabel, source, regionDescription(options.Regions), identity.AccountID, identity.UserID, identity.ARN); err != nil {
		return err
	}
	runTimestamp := now().Format("20060102150405")
	reportOptions := ReportOptions{CSV: !options.DisableCSV, HTML: !options.DisableHTML, JSON: !options.DisableJSON}
	var scanErrors []error
	assessments := make([]Assessment, 0)
	for _, region := range regions {
		if _, err := fmt.Fprintf(stdout, "AWS Account %s [%s] being processed\n", identity.AccountID, region); err != nil {
			return err
		}
		resources, listErr := provider.ListResources(ctx, region)
		if listErr != nil {
			_, _ = fmt.Fprintf(stderr, "Error while inventorying %s: %v\n", region, listErr)
			scanErrors = append(scanErrors, listErr)
			resources = nil
		}
		groups := groupInventoryResources(resources, identity, region)
		groupKeys := make([]string, 0, len(groups))
		for key := range groups {
			groupKeys = append(groupKeys, key)
		}
		sort.Strings(groupKeys)
		for _, key := range groupKeys {
			group := groups[key]
			assessment := Analyze(config, provider.Name(), group.identity, group.region, group.resources, now())
			if inventoryProvider, ok := provider.(InventoryMetadataProvider); ok {
				metadata := inventoryProvider.InventoryMetadata()
				assessment.Coverage.Source = metadata.Source
				assessment.Coverage.Status = metadata.Status
				assessment.Coverage.Limitations = append(assessment.Coverage.Limitations, metadata.Limitations...)
				if strings.HasPrefix(metadata.Source, "AWS Config Aggregator ") {
					for index := range assessment.Exceptions {
						if assessment.Exceptions[index].Status == "resource not discovered" {
							assessment.Exceptions[index].Status = "not verifiable"
						}
					}
				}
			} else {
				assessment.Coverage.Source = provider.Name()
			}
			if listErr != nil {
				assessment.Coverage.InventorySucceeded = false
				assessment.Coverage.Status = "failed"
				assessment.Coverage.Failure = listErr.Error()
				for index := range assessment.Exceptions {
					assessment.Exceptions[index].Status = "not evaluated"
				}
			}
			if options.HistoryDB != "" && listErr == nil {
				if err := SaveAssessmentHistory(ctx, options.HistoryDB, &assessment, config); err != nil {
					return err
				}
			}
			printCLIResults(stdout, assessment)
			files, reportErr := WriteReports(outputDirectory, runTimestamp, assessment, config, reportOptions)
			if reportErr != nil {
				return reportErr
			}
			if err := printReportPaths(stdout, files, reportOptions); err != nil {
				return err
			}
			if listErr == nil {
				if options.FailOnFindings && len(assessment.Issues) > 0 {
					scanErrors = append(scanErrors, fmt.Errorf("CI threshold failed for %s/%s: found %d tagging findings", assessment.AccountID, group.region, len(assessment.Issues)))
				}
				if options.HasMinScore && assessment.Score < options.MinScore {
					scanErrors = append(scanErrors, fmt.Errorf("CI threshold failed for %s/%s: score %.2f is below minimum %.2f", assessment.AccountID, group.region, assessment.Score, options.MinScore))
				}
				if options.FailOnNewFindings {
					newCount := len(assessment.Issues)
					if assessment.History != nil && assessment.History.HasPrevious {
						newCount = assessment.History.NewFindings
					}
					if newCount > 0 {
						scanErrors = append(scanErrors, fmt.Errorf("CI threshold failed for %s/%s: found %d new tagging findings", assessment.AccountID, group.region, newCount))
					}
				}
				if options.FailOnSeverity != "" {
					matches := findingsAtOrAboveSeverity(assessment.Issues, config.Rules, options.FailOnSeverity)
					if matches > 0 {
						scanErrors = append(scanErrors, fmt.Errorf("CI threshold failed for %s/%s: found %d findings at or above %s severity", assessment.AccountID, group.region, matches, options.FailOnSeverity))
					}
				}
			}
			if options.GitHubAnnotations {
				if err := writeGitHubAnnotations(stderr, assessment, config.Rules); err != nil {
					return err
				}
			}
			if options.SlackWebhook != "" {
				if err := SendSlack(ctx, options.SlackWebhook, assessment); err != nil {
					_, _ = fmt.Fprintf(stderr, "Error while sending Slack report for %s: %v\n", group.region, err)
					scanErrors = append(scanErrors, err)
				}
			}
			assessments = append(assessments, assessment)
		}
	}
	if len(assessments) > 1 {
		files, err := WriteConsolidatedReports(outputDirectory, runTimestamp, assessments, reportOptions)
		if err != nil {
			return err
		}
		for _, path := range files {
			if _, err := fmt.Fprintf(stdout, "Consolidated report: %s\n", path); err != nil {
				return err
			}
		}
	}
	if options.S3Bucket != "" {
		uploader, ok := provider.(directoryUploader)
		if !ok {
			return errors.New("provider does not support directory uploads")
		}
		if _, err := fmt.Fprintf(stdout, "\nUpload into the bucket: %s, please wait\n", options.S3Bucket); err != nil {
			return err
		}
		if err := uploader.UploadDirectory(ctx, options.S3Bucket, outputDirectory); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(stdout, "Upload into the bucket: %s, done\n", options.S3Bucket); err != nil {
			return err
		}
	}
	return errors.Join(scanErrors...)
}

func regionDescription(regions []string) string {
	if len(regions) == 0 {
		return "[all AWS regions]"
	}
	return "[regions: " + strings.Join(regions, " ") + "]"
}

func printCLIResults(writer io.Writer, assessment Assessment) {
	for _, check := range assessment.TagChecks {
		if check.Valid {
			_, _ = fmt.Fprintf(writer, "OK    | TAG  %s %s\n", check.Key, check.Value)
		} else {
			_, _ = fmt.Fprintf(writer, "ERROR | TAG  %s %s\n", check.Key, check.Value)
		}
	}
	for _, issue := range assessment.Issues {
		if issue.TagKey == "without tag" {
			_, _ = fmt.Fprintf(writer, "    > Warning : %s -> Without tag\n", issue.ResourceID)
		}
	}
	_, _ = fmt.Fprintf(writer, "\n-----------------------\nTags Value Error Report\n-----------------------\n")
	errorCounts := make(map[string]int)
	for _, issue := range assessment.Issues {
		if issue.TagKey != "without tag" {
			errorCounts[issue.TagKey]++
		}
	}
	for _, key := range assessment.FixedTagKeys {
		_, _ = fmt.Fprintf(writer, "%s -> %d\n", key, errorCounts[key])
	}
	_, _ = fmt.Fprintf(writer, "-----------------------\nList Value Error Report\n-----------------------\n")
	for _, key := range assessment.FlexibleTagKeys {
		_, _ = fmt.Fprintf(writer, "%s:\n", key)
		for _, value := range assessment.MultiValueCounts {
			if value.Section == key+"_list:" {
				_, _ = fmt.Fprintf(writer, "  %s (%d)\n", value.Value, value.Count)
			}
		}
	}
	if !assessment.Coverage.InventorySucceeded {
		_, _ = fmt.Fprintf(writer, "\n-> Scan failed! %s [%s] inventory could not be completed; score unavailable\n\n", assessment.AccountID, assessment.Region)
		return
	}
	_, _ = fmt.Fprintf(writer, "\n-> Scan completed! %s [%s] analysis: %d resources [100%%]\nYris score: %.2f%%\nCorrectly tagged: %d\nNumber of errors: %d\nMissing required tags: %d\nResources with other tags: %d\nResources without tag: %d\n\n",
		assessment.AccountID, assessment.Region, assessment.TotalResources, assessment.Score, assessment.CorrectTags, assessment.TagErrors, assessment.MissingTags, assessment.OtherTags, assessment.WithoutTags)
}

func printReportPaths(writer io.Writer, files ReportFiles, options ReportOptions) error {
	if options.HTML {
		if err := printAbsolutePath(writer, "HTML", files.HTML); err != nil {
			return err
		}
	}
	if options.CSV {
		if err := printAbsolutePath(writer, "CSV", files.CSV); err != nil {
			return err
		}
		if err := printAbsolutePath(writer, "CSV", files.MultiCSV); err != nil {
			return err
		}
	}
	if options.JSON {
		if err := printAbsolutePath(writer, "JSON", files.JSON); err != nil {
			return err
		}
		if err := printAbsolutePath(writer, "JSON", files.MultiJSON); err != nil {
			return err
		}
		if err := printAbsolutePath(writer, "JSON summary", files.SummaryJSON); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(writer)
	return err
}

func printAbsolutePath(writer io.Writer, format, path string) error {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(writer, "  - %s: %s\n", format, absolutePath)
	return err
}
