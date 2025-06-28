# \AdminLicenseManagementAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminLicenseDownloadLicenseIdGet**](AdminLicenseManagementAPI.md#ApiV1AdminLicenseDownloadLicenseIdGet) | **Get** /api/v1/admin/license/download/{license_id} | Get licenses list
[**ApiV1AdminLicenseGet**](AdminLicenseManagementAPI.md#ApiV1AdminLicenseGet) | **Get** /api/v1/admin/license | Get licenses list
[**ApiV1AdminLicensePost**](AdminLicenseManagementAPI.md#ApiV1AdminLicensePost) | **Post** /api/v1/admin/license | Create a new license



## ApiV1AdminLicenseDownloadLicenseIdGet

> LicensesResponse ApiV1AdminLicenseDownloadLicenseIdGet(ctx).Ids(ids).Execute()

Get licenses list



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
	ids := []string{"Inner_example"} // []string | License IDs to filter by (comma-separated UUIDs) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminLicenseManagementAPI.ApiV1AdminLicenseDownloadLicenseIdGet(context.Background()).Ids(ids).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminLicenseManagementAPI.ApiV1AdminLicenseDownloadLicenseIdGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminLicenseDownloadLicenseIdGet`: LicensesResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminLicenseManagementAPI.ApiV1AdminLicenseDownloadLicenseIdGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminLicenseDownloadLicenseIdGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ids** | **[]string** | License IDs to filter by (comma-separated UUIDs) | 

### Return type

[**LicensesResponse**](LicensesResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminLicenseGet

> LicensesResponse ApiV1AdminLicenseGet(ctx).Ids(ids).Execute()

Get licenses list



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
	ids := []string{"Inner_example"} // []string | License IDs to filter by (comma-separated UUIDs) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminLicenseManagementAPI.ApiV1AdminLicenseGet(context.Background()).Ids(ids).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminLicenseManagementAPI.ApiV1AdminLicenseGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminLicenseGet`: LicensesResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminLicenseManagementAPI.ApiV1AdminLicenseGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminLicenseGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ids** | **[]string** | License IDs to filter by (comma-separated UUIDs) | 

### Return type

[**LicensesResponse**](LicensesResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminLicensePost

> LicensesResponse ApiV1AdminLicensePost(ctx).Request(request).Execute()

Create a new license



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
	request := *openapiclient.NewLicense() // License | License body

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminLicenseManagementAPI.ApiV1AdminLicensePost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminLicenseManagementAPI.ApiV1AdminLicensePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminLicensePost`: LicensesResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminLicenseManagementAPI.ApiV1AdminLicensePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminLicensePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**License**](License.md) | License body | 

### Return type

[**LicensesResponse**](LicensesResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

