package yriser

import (
	"fmt"
	"strings"
)

type Options struct {
	Help         bool
	AWSHelp      bool
	ShowVersion  bool
	HideBanner   bool
	ShowConfig   bool
	TestMode     bool
	DisableHTML  bool
	DisableCSV   bool
	DisableJSON  bool
	Regions      []string
	Profile      string
	S3Bucket     string
	SlackWebhook string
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
		if len(argument) < 2 || argument[0] != '-' || argument == "--" {
			return Options{}, fmt.Errorf("argument inattendu : %s", argument)
		}
		for position := 1; position < len(argument); position++ {
			option := argument[position]
			switch option {
			case 'r', 'p', 's', 'w':
				value := strings.TrimPrefix(argument[position+1:], "=")
				if value == "" {
					if index+1 >= len(args) {
						return Options{}, fmt.Errorf("l'option -%c nécessite une valeur", option)
					}
					index++
					value = args[index]
				}
				if value == "" {
					return Options{}, fmt.Errorf("l'option -%c nécessite une valeur", option)
				}
				switch option {
				case 'r':
					options.Regions = append(options.Regions, strings.Fields(value)...)
				case 'p':
					options.Profile = value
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
				return Options{}, fmt.Errorf("option invalide : -%c", option)
			}
		}
	}
	if options.DisableCSV && (!options.DisableHTML || !options.DisableJSON) {
		return Options{}, fmt.Errorf("l'option -u doit être combinée avec -o et -j pour désactiver tous les exports")
	}
	if options.TestMode && (options.S3Bucket != "" || options.SlackWebhook != "") {
		return Options{}, fmt.Errorf("les options -s et -w sont désactivées en mode test pour éviter tout envoi externe")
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
    -o,   disable HTML output
    -u,   disable CSV output (combine with -o and -j)
    -j,   disable JSON output
    -w,   send report result to Slack webhook
    -a,   show AWS provider help

Detailed documentation at https://yris-ops.github.io/yriser/`
}

func AWSHelpText() string {
	return `usage: yriser -a

AWS command line options:
    -r,   scan specific AWS region(s), separated by spaces
    -p,   use an AWS profile
    -s,   send report result to an AWS S3 bucket

AWS regions:
` + strings.Join(awsRegions, " ") + `

Detailed documentation at https://yris-ops.github.io/yriser/`
}
