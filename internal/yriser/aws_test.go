package yriser

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	smithycbor "github.com/aws/smithy-go/encoding/cbor"
)

func TestAWSProviderAgainstLocalMockServices(t *testing.T) {
	var tagRequestTokens []string
	var s3Objects []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if !strings.Contains(request.Header.Get("Authorization"), "Credential=test-access-key/") {
			t.Errorf("SDK request did not use the test credentials: %q", request.Header.Get("Authorization"))
		}
		contentType := request.Header.Get("Content-Type")
		if strings.Contains(contentType, "application/x-www-form-urlencoded") && request.FormValue("Action") == "GetCallerIdentity" {
			if !strings.Contains(request.Header.Get("Authorization"), "/us-east-1/sts/aws4_request") {
				t.Errorf("STS request was signed for the wrong service or region: %q", request.Header.Get("Authorization"))
			}
			writer.Header().Set("Content-Type", "text/xml")
			_, _ = io.WriteString(writer, `<?xml version="1.0"?><GetCallerIdentityResponse xmlns="https://sts.amazonaws.com/doc/2011-06-15/"><GetCallerIdentityResult><Arn>arn:aws:iam::123456789012:user/mock</Arn><UserId>AIDAMOCK</UserId><Account>123456789012</Account></GetCallerIdentityResult><ResponseMetadata><RequestId>mock-request</RequestId></ResponseMetadata></GetCallerIdentityResponse>`)
			return
		}
		if request.Method == http.MethodPut {
			contents, err := io.ReadAll(request.Body)
			if err != nil {
				t.Error(err)
			}
			s3Objects = append(s3Objects, request.URL.Path+":"+string(contents))
			writer.WriteHeader(http.StatusOK)
			return
		}
		if request.Header.Get("X-Amz-Target") == "StarlingDoveService.SelectAggregateResourceConfig" {
			requestBody, err := io.ReadAll(request.Body)
			if err != nil {
				t.Error(err)
			}
			var requestFields map[string]any
			if err := json.Unmarshal(requestBody, &requestFields); err != nil {
				t.Error(err)
			}
			if requestFields["ConfigurationAggregatorName"] != "organization" {
				t.Errorf("unexpected AWS Config aggregator request: %s", requestBody)
			}
			expression, _ := requestFields["Expression"].(string)
			if !strings.Contains(expression, "awsRegion = 'eu-west-1'") ||
				!strings.Contains(expression, "configuration") || !strings.Contains(expression, "arn") {
				t.Errorf("query did not filter the requested source region: %q", expression)
			}
			writer.Header().Set("Content-Type", "application/x-amz-json-1.1")
			if requestFields["NextToken"] == nil {
				_, _ = io.WriteString(writer, `{"NextToken":"config-page-2","Results":["{\"resourceId\":\"i-1\",\"resourceType\":\"AWS::EC2::Instance\",\"accountId\":\"123456789012\",\"awsRegion\":\"eu-west-1\",\"arn\":\"arn:aws:ec2:eu-west-1:123456789012:instance/i-1\",\"configuration\":{\"tags\":{\"Environment\":\"test\"}}}"]}`)
			} else {
				_, _ = io.WriteString(writer, `{"Results":["{\"resourceId\":\"bucket-1\",\"resourceType\":\"AWS::S3::Bucket\",\"accountId\":\"210987654321\",\"awsRegion\":\"eu-west-1\",\"arn\":\"arn:aws:s3:::bucket-1\",\"configuration\":\"{\\\"tags\\\":[]}\"}"]}`)
			}
			return
		}
		if !strings.Contains(contentType, "application/cbor") {
			t.Errorf("unexpected fake AWS API request: method=%s content-type=%q target=%q", request.Method, contentType, request.Header.Get("X-Amz-Target"))
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		if !strings.Contains(request.Header.Get("Authorization"), "/eu-west-1/tagging/aws4_request") {
			t.Errorf("tagging request was signed for the wrong region or service: %q", request.Header.Get("Authorization"))
		}
		requestBody, err := io.ReadAll(request.Body)
		if err != nil {
			t.Error(err)
		}
		decoded, err := smithycbor.Decode(requestBody)
		if err != nil {
			t.Error(err)
		}
		input, ok := decoded.(smithycbor.Map)
		if !ok {
			t.Fatalf("expected CBOR map request, got %T", decoded)
		}
		tokenValue, _ := input["PaginationToken"].(smithycbor.String)
		token := string(tokenValue)
		tagRequestTokens = append(tagRequestTokens, token)
		writer.Header().Set("Content-Type", "application/cbor")
		writer.Header().Set("Smithy-Protocol", "rpc-v2-cbor")
		if token == "" {
			responseBody := smithycbor.Encode(smithycbor.Map{
				"PaginationToken": smithycbor.String("next-page"),
				"ResourceTagMappingList": smithycbor.List{smithycbor.Map{
					"ResourceARN": smithycbor.String("arn:aws:ec2:eu-west-1:123456789012:instance/i-1"),
					"Tags": smithycbor.List{smithycbor.Map{
						"Key": smithycbor.String("Environment"), "Value": smithycbor.String("test"),
					}},
				}},
			})
			_, _ = writer.Write(responseBody)
			return
		}
		if token != "next-page" {
			t.Errorf("unexpected pagination token %q", token)
		}
		responseBody := smithycbor.Encode(smithycbor.Map{
			"ResourceTagMappingList": smithycbor.List{smithycbor.Map{
				"ResourceARN": smithycbor.String("arn:aws:s3:::mock-resource"),
				"Tags":        smithycbor.List{},
			}},
			"PaginationToken": smithycbor.String(""),
		})
		_, _ = writer.Write(responseBody)
	}))
	defer server.Close()

	provider := &AWSProvider{
		config: aws.Config{
			Region:      "us-east-1",
			Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider("test-access-key", "test-secret-key", "")),
		},
		endpoint: server.URL,
	}

	identity, err := provider.Identity(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if identity.AccountID != "123456789012" || identity.UserID != "AIDAMOCK" || identity.ARN != "arn:aws:iam::123456789012:user/mock" {
		t.Fatalf("unexpected fake AWS identity: %#v", identity)
	}

	resources, err := provider.ListResources(context.Background(), "eu-west-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(resources) != 2 || resources[0].ID != "arn:aws:ec2:eu-west-1:123456789012:instance/i-1" || resources[0].Tags["Environment"] != "test" || resources[1].ID != "arn:aws:s3:::mock-resource" {
		t.Fatalf("unexpected fake AWS inventory: %#v", resources)
	}
	if len(tagRequestTokens) != 2 || tagRequestTokens[0] != "" || tagRequestTokens[1] != "next-page" {
		t.Fatalf("provider did not follow pagination: %#v", tagRequestTokens)
	}
	configProvider := &AWSProvider{
		config: provider.config, endpoint: server.URL, inventorySource: "config-aggregator",
		aggregatorName: "organization", aggregatorRegion: "us-east-1",
	}
	configResources, err := configProvider.ListResources(context.Background(), "eu-west-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(configResources) != 2 ||
		configResources[0].ID != "arn:aws:ec2:eu-west-1:123456789012:instance/i-1" ||
		configResources[0].AccountID != "123456789012" ||
		configResources[0].Service != "ec2" ||
		configResources[0].Tags["Environment"] != "test" ||
		configResources[1].ID != "arn:aws:s3:::bucket-1" ||
		configResources[1].AccountID != "210987654321" ||
		configResources[1].Service != "s3" {
		t.Fatalf("unexpected AWS Config aggregate inventory: %#v", configResources)
	}

	outputDirectory := t.TempDir()
	filePath := filepath.Join(outputDirectory, "csv", "report.csv")
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filePath, []byte("mock report"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := provider.UploadDirectory(context.Background(), "mock-bucket", outputDirectory); err != nil {
		t.Fatal(err)
	}
	if len(s3Objects) != 1 || s3Objects[0] != "/mock-bucket/csv/report.csv:mock report" {
		t.Fatalf("unexpected fake S3 upload: %#v", s3Objects)
	}
}
