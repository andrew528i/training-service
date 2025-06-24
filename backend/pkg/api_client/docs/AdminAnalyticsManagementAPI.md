# \AdminAnalyticsManagementAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminAnalyticsMetricsGet**](AdminAnalyticsManagementAPI.md#ApiV1AdminAnalyticsMetricsGet) | **Get** /api/v1/admin/analytics/metrics | Get analytics metrics



## ApiV1AdminAnalyticsMetricsGet

> MetricsResponse ApiV1AdminAnalyticsMetricsGet(ctx).Page(page).Size(size).UserId(userId).SessionId(sessionId).TemplateId(templateId).EventType(eventType).Platform(platform).FromDate(fromDate).ToDate(toDate).Execute()

Get analytics metrics



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	page := int32(56) // int32 | Page number for pagination (optional) (default to 1)
	size := int32(56) // int32 | Number of metrics per page (optional) (default to 10)
	userId := []string{"Inner_example"} // []string | Filter by specific user IDs (optional)
	sessionId := []string{"Inner_example"} // []string | Filter by session IDs (optional)
	templateId := []string{"Inner_example"} // []string | Filter by template IDs (optional)
	eventType := []string{"Inner_example"} // []string | Filter by event types (optional)
	platform := []string{"Inner_example"} // []string | Filter by platforms (optional)
	fromDate := "fromDate_example" // string | Filter metrics from this date (ISO 8601) (optional)
	toDate := "toDate_example" // string | Filter metrics to this date (ISO 8601) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet(context.Background()).Page(page).Size(size).UserId(userId).SessionId(sessionId).TemplateId(templateId).EventType(eventType).Platform(platform).FromDate(fromDate).ToDate(toDate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminAnalyticsMetricsGet`: MetricsResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminAnalyticsManagementAPI.ApiV1AdminAnalyticsMetricsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminAnalyticsMetricsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **int32** | Page number for pagination | [default to 1]
 **size** | **int32** | Number of metrics per page | [default to 10]
 **userId** | **[]string** | Filter by specific user IDs | 
 **sessionId** | **[]string** | Filter by session IDs | 
 **templateId** | **[]string** | Filter by template IDs | 
 **eventType** | **[]string** | Filter by event types | 
 **platform** | **[]string** | Filter by platforms | 
 **fromDate** | **string** | Filter metrics from this date (ISO 8601) | 
 **toDate** | **string** | Filter metrics to this date (ISO 8601) | 

### Return type

[**MetricsResponse**](MetricsResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

