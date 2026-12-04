package yriser

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
		data, readErr := os.ReadFile("config.txt")
		if readErr != nil {
			return fmt.Errorf("lecture de config.txt : %w", readErr)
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
	configFile, err := os.Open("config.txt")
	if err != nil {
		return fmt.Errorf("ouverture de config.txt : %w", err)
	}
	config, parseErr := ParseConfig(configFile)
	closeErr := configFile.Close()
	if parseErr != nil {
		return parseErr
	}
	if closeErr != nil {
		return closeErr
	}
	if options.TestMode {
		if len(options.Regions) == 0 {
			options.Regions = []string{"us-east-1"}
		}
		return Execute(ctx, options, config, newSimulatedAWSProvider(config), "output", stdout, stderr, time.Now)
	}
	provider, err := NewAWSProvider(ctx, options.Profile)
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
	for _, region := range regions {
		if _, err := fmt.Fprintf(stdout, "AWS Account %s [%s] being processed\n", identity.AccountID, region); err != nil {
			return err
		}
		resources, listErr := provider.ListResources(ctx, region)
		if listErr != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur pendant l'inventaire de %s : %v\n", region, listErr)
			scanErrors = append(scanErrors, listErr)
			resources = nil
		}
		assessment := Analyze(config, provider.Name(), identity, region, resources, now())
		printCLIResults(stdout, assessment)
		files, reportErr := WriteReports(outputDirectory, runTimestamp, assessment, config, reportOptions)
		if reportErr != nil {
			return reportErr
		}
		if err := printReportPaths(stdout, files, reportOptions); err != nil {
			return err
		}
		if options.SlackWebhook != "" {
			if err := SendSlack(ctx, options.SlackWebhook, assessment); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur pendant l'envoi Slack pour %s : %v\n", region, err)
				scanErrors = append(scanErrors, err)
			}
		}
	}
	if options.S3Bucket != "" {
		uploader, ok := provider.(directoryUploader)
		if !ok {
			return errors.New("le fournisseur ne prend pas en charge l'envoi de fichiers")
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
	_, _ = fmt.Fprintf(writer, "\n-> Scan completed! %s [%s] analysis: %d resources [100%%]\nYris score: %.2f%%\nCorrectly tagged: %d\nNumber of errors: %d\nResources with other tags: %d\nResources without tag: %d\n\n",
		assessment.AccountID, assessment.Region, assessment.TotalResources, assessment.Score, assessment.CorrectTags, assessment.TagErrors, assessment.OtherTags, assessment.WithoutTags)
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
