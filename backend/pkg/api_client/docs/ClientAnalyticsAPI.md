# \ClientAnalyticsAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AnalyticsMetricsPost**](ClientAnalyticsAPI.md#ApiV1AnalyticsMetricsPost) | **Post** /api/v1/analytics/metrics | Save analytics metrics



## ApiV1AnalyticsMetricsPost

> SaveMetricsResponse ApiV1AnalyticsMetricsPost(ctx).Request(request).Execute()

Save analytics metrics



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
	request := *openapiclient.NewCreateMetricsRequest([]openapiclient.Metric{*openapiclient.NewMetric("SCREEN_VIEW", "user_789")}) // CreateMetricsRequest | Array of analytics metrics to record

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AnalyticsMetricsPost`: SaveMetricsResponse
	fmt.Fprintf(os.Stdout, "Response from `ClientAnalyticsAPI.ApiV1AnalyticsMetricsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AnalyticsMetricsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**CreateMetricsRequest**](CreateMetricsRequest.md) | Array of analytics metrics to record | 

### Return type

[**SaveMetricsResponse**](SaveMetricsResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

