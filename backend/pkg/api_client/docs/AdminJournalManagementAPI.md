# \AdminJournalManagementAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminJournalDownloadGet**](AdminJournalManagementAPI.md#ApiV1AdminJournalDownloadGet) | **Get** /api/v1/admin/journal/download | Download journal entries
[**ApiV1AdminJournalGet**](AdminJournalManagementAPI.md#ApiV1AdminJournalGet) | **Get** /api/v1/admin/journal | Get journal entries



## ApiV1AdminJournalDownloadGet

> *os.File ApiV1AdminJournalDownloadGet(ctx).Format(format).FromDate(fromDate).ToDate(toDate).Action(action).Entity(entity).Execute()

Download journal entries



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
	format := "format_example" // string | Export format (csv or json) (optional) (default to "\"csv\"")
	fromDate := "fromDate_example" // string | Export entries from this date (ISO 8601) (optional)
	toDate := "toDate_example" // string | Export entries to this date (ISO 8601) (optional)
	action := "action_example" // string | Filter by action type (optional)
	entity := "entity_example" // string | Filter by entity type (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminJournalManagementAPI.ApiV1AdminJournalDownloadGet(context.Background()).Format(format).FromDate(fromDate).ToDate(toDate).Action(action).Entity(entity).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminJournalManagementAPI.ApiV1AdminJournalDownloadGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminJournalDownloadGet`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `AdminJournalManagementAPI.ApiV1AdminJournalDownloadGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminJournalDownloadGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **format** | **string** | Export format (csv or json) | [default to &quot;\&quot;csv\&quot;&quot;]
 **fromDate** | **string** | Export entries from this date (ISO 8601) | 
 **toDate** | **string** | Export entries to this date (ISO 8601) | 
 **action** | **string** | Filter by action type | 
 **entity** | **string** | Filter by entity type | 

### Return type

[***os.File**](*os.File.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/octet-stream

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminJournalGet

> JournalEntriesResponse ApiV1AdminJournalGet(ctx).Page(page).Size(size).Action(action).Entity(entity).UserId(userId).FromDate(fromDate).ToDate(toDate).Execute()

Get journal entries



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
	size := int32(56) // int32 | Number of entries per page (optional) (default to 10)
	action := "action_example" // string | Filter by action type (optional)
	entity := "entity_example" // string | Filter by entity type (optional)
	userId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Filter by user ID (optional)
	fromDate := "fromDate_example" // string | Filter entries from this date (ISO 8601) (optional)
	toDate := "toDate_example" // string | Filter entries to this date (ISO 8601) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminJournalManagementAPI.ApiV1AdminJournalGet(context.Background()).Page(page).Size(size).Action(action).Entity(entity).UserId(userId).FromDate(fromDate).ToDate(toDate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminJournalManagementAPI.ApiV1AdminJournalGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminJournalGet`: JournalEntriesResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminJournalManagementAPI.ApiV1AdminJournalGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminJournalGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **int32** | Page number for pagination | [default to 1]
 **size** | **int32** | Number of entries per page | [default to 10]
 **action** | **string** | Filter by action type | 
 **entity** | **string** | Filter by entity type | 
 **userId** | **string** | Filter by user ID | 
 **fromDate** | **string** | Filter entries from this date (ISO 8601) | 
 **toDate** | **string** | Filter entries to this date (ISO 8601) | 

### Return type

[**JournalEntriesResponse**](JournalEntriesResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

