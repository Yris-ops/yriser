package yriser

import (
	"fmt"
	"strconv"
	"strings"
)

type Options struct {
	Help              bool
	AWSHelp           bool
	ShowVersion       bool
	HideBanner        bool
	ShowConfig        bool
	TestMode          bool
	DisableHTML       bool
	DisableCSV        bool
	DisableJSON       bool
	Regions           []string
	Profile           string
	HistoryDB         string
	S3Bucket          string
	SlackWebhook      string
	FailOnFindings    bool
	FailOnNewFindings bool
	FailOnSeverity    string
	MinScore          float64
	HasMinScore       bool
	GitHubAnnotations bool
	InventorySource   string
	ConfigAggregator  string
	ConfigRegion      string
}

var awsRegions = []string{
	"us-east-1", "us-east-2", "us-west-1", "us-west-2", "af-south-1", "ap-east-1", "ap-south-2",
	"ap-southeast-3", "ap-southeast-4", "ap-south-1", "ap-northeast-1", "ap-northeast-2", "ap-northeast-3",
	"ap-northeast-4", "ca-central-1", "eu-central-1", "eu-central-2", "eu-west-1", "eu-west-2", "eu-west-3",
	"eu-south-1", "eu-south-2", "eu-north-1", "sa-east-1", "me-central-1", "us-gov-east-1", "us-gov-west-1",
}

func AWSRegions() []string {
	return append([]string(nil), awsRegions...)
}

func ParseOptions(args []string) (Options, error) {
	options := Options{}
	for index := 0; index < len(args); index++ {
		argument := args[index]
		if strings.HasPrefix(argument, "--") {
			name, value, hasValue := strings.Cut(strings.TrimPrefix(argument, "--"), "=")
			switch name {
			case "fail-on-findings":
				if hasValue {
					return Options{}, fmt.Errorf("option --%s does not take a value", name)
				}
				options.FailOnFindings = true
			case "fail-on-new-findings":
				if hasValue {
					return Options{}, fmt.Errorf("option --%s does not take a value", name)
				}
				options.FailOnNewFindings = true
			case "fail-on-severity":
				if !hasValue {
					if index+1 >= len(args) {
						return Options{}, fmt.Errorf("option --%s requires a value", name)
					}
					index++
					value = args[index]
				}
				value = strings.ToLower(strings.TrimSpace(value))
				if value != "critical" && value != "high" && value != "medium" && value != "low" {
					return Options{}, fmt.Errorf("option --fail-on-severity must be critical, high, medium or low")
				}
				options.FailOnSeverity = value
			case "min-score":
				if !hasValue {
					if index+1 >= len(args) {
						return Options{}, fmt.Errorf("option --min-score requires a value")
					}
					index++
					value = args[index]
				}
				score, err := strconv.ParseFloat(value, 64)
				if err != nil || score < 0 || score > 100 {
					return Options{}, fmt.Errorf("option --min-score must be a number between 0 and 100")
				}
				options.MinScore = score
				options.HasMinScore = true
			case "github-annotations":
				if hasValue {
					return Options{}, fmt.Errorf("option --%s does not take a value", name)
				}
				options.GitHubAnnotations = true
			case "inventory-source":
				if !hasValue {
					if index+1 >= len(args) {
						return Options{}, fmt.Errorf("option --%s requires a value", name)
					}
					index++
					value = args[index]
				}
				if value != "tagging-api" && value != "config-aggregator" {
					return Options{}, fmt.Errorf("option --inventory-source must be tagging-api or config-aggregator")
				}
				options.InventorySource = value
			case "config-aggregator":
				if !hasValue {
					if index+1 >= len(args) {
						return Options{}, fmt.Errorf("option --%s requires a value", name)
					}
					index++
					value = args[index]
				}
				value = strings.TrimSpace(value)
				if value == "" {
					return Options{}, fmt.Errorf("option --config-aggregator requires a non-empty name")
				}
				options.ConfigAggregator = value
			case "config-region":
				if !hasValue {
					if index+1 >= len(args) {
						return Options{}, fmt.Errorf("option --%s requires a value", name)
					}
					index++
					value = args[index]
				}
				value = strings.TrimSpace(value)
				if value == "" {
					return Options{}, fmt.Errorf("option --config-region requires a non-empty region")
				}
				options.ConfigRegion = value
			default:
				return Options{}, fmt.Errorf("invalid option: --%s", name)
			}
			continue
		}
		if len(argument) < 2 || argument[0] != '-' || argument == "--" {
			return Options{}, fmt.Errorf("unexpected argument: %s", argument)
		}
		for position := 1; position < len(argument); position++ {
			option := argument[position]
			switch option {
			case 'r', 'p', 's', 'w', 'd':
				value := strings.TrimPrefix(argument[position+1:], "=")
				if value == "" {
					if index+1 >= len(args) {
						return Options{}, fmt.Errorf("option -%c requires a value", option)
					}
					index++
					value = args[index]
				}
				if value == "" {
					return Options{}, fmt.Errorf("option -%c requires a value", option)
				}
				switch option {
				case 'r':
					options.Regions = append(options.Regions, strings.Fields(value)...)
				case 'p':
					options.Profile = value
				case 'd':
					options.HistoryDB = value
				case 's':
					options.S3Bucket = value
				case 'w':
					options.SlackWebhook = value
				}
				position = len(argument)
			case 'h':
				options.Help = true
			case 'a':
				options.AWSHelp = true
			case 'v':
				options.ShowVersion = true
			case 'b':
				options.HideBanner = true
			case 'c':
				options.ShowConfig = true
			case 't':
				options.TestMode = true
			case 'o':
				options.DisableHTML = true
			case 'u':
				options.DisableCSV = true
			case 'j':
				options.DisableJSON = true
			case 'y':
			default:
				return Options{}, fmt.Errorf("invalid option: -%c", option)
			}
		}
	}
	if options.DisableCSV && (!options.DisableHTML || !options.DisableJSON) {
		return Options{}, fmt.Errorf("option -u must be combined with -o and -j to disable all exports")
	}
	if options.TestMode && (options.S3Bucket != "" || options.SlackWebhook != "") {
		return Options{}, fmt.Errorf("options -s and -w are disabled in test mode to prevent external requests")
	}
	if options.ConfigAggregator != "" {
		if options.InventorySource != "" && options.InventorySource != "config-aggregator" {
			return Options{}, fmt.Errorf("--config-aggregator requires --inventory-source config-aggregator")
		}
		options.InventorySource = "config-aggregator"
	}
	if options.InventorySource == "config-aggregator" && options.ConfigAggregator == "" {
		return Options{}, fmt.Errorf("--inventory-source config-aggregator requires --config-aggregator")
	}
	if options.ConfigRegion != "" && options.InventorySource != "config-aggregator" {
		return Options{}, fmt.Errorf("--config-region requires the config-aggregator inventory source")
	}
	if options.TestMode && options.InventorySource == "config-aggregator" {
		return Options{}, fmt.Errorf("AWS Config inventory cannot be used in test mode")
	}
	return options, nil
}

func HelpText() string {
	return `usage: yriser [options]

Command line options:
    -h,   show general help
    -v,   show Yriser version
    -b,   hide Yriser banner
    -c,   show config file
    -t,   generate reports from simulated AWS data without AWS calls
    -d,   SQLite history database path (default: user config directory)
    -o,   disable HTML output
    -u,   disable CSV output (combine with -o and -j)
    -j,   disable JSON output
    -w,   send report result to Slack webhook
    -a,   show AWS provider help
    --fail-on-findings, fail with a non-zero exit status if findings are detected
    --fail-on-new-findings, fail when new findings appear compared with saved history
    --fail-on-severity <level>, fail when findings meet or exceed critical/high/medium/low
    --min-score <score>, fail with a non-zero exit status if the score is below 0-100 threshold
    --github-annotations, emit findings as GitHub Actions workflow annotations
    --inventory-source <source>, use tagging-api or config-aggregator
    --config-aggregator <name>, AWS Config aggregator name for aggregate inventory
    --config-region <region>, AWS Config aggregator's home region (defaults to AWS region)

Detailed documentation at https://yris-ops.github.io/yriser/`
}

func AWSHelpText() string {
	return `usage: yriser -a

AWS command line options:
    -r,   scan specific AWS region(s), separated by spaces
    -p,   use an AWS profile
    -s,   send report result to an AWS S3 bucket
    --config-aggregator, query an AWS Config aggregator for multi-account inventory
    --config-region, set the AWS Config aggregator's home region

AWS regions:
` + strings.Join(awsRegions, " ") + `

Detailed documentation at https://yris-ops.github.io/yriser/`
}
