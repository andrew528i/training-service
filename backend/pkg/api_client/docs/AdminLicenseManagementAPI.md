# \AdminLicenseManagementAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminLicenseActivatePost**](AdminLicenseManagementAPI.md#ApiV1AdminLicenseActivatePost) | **Post** /api/v1/admin/license/activate | Activate license
[**ApiV1AdminLicenseGet**](AdminLicenseManagementAPI.md#ApiV1AdminLicenseGet) | **Get** /api/v1/admin/license | Get licenses list
[**ApiV1AdminLicensePost**](AdminLicenseManagementAPI.md#ApiV1AdminLicensePost) | **Post** /api/v1/admin/license | Upload license file



## ApiV1AdminLicenseActivatePost

> License ApiV1AdminLicenseActivatePost(ctx).Request(request).Execute()

Activate license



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
	request := *openapiclient.NewActivateLicenseRequest() // ActivateLicenseRequest | License to issue params, signature not needed here

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminLicenseManagementAPI.ApiV1AdminLicenseActivatePost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminLicenseManagementAPI.ApiV1AdminLicenseActivatePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminLicenseActivatePost`: License
	fmt.Fprintf(os.Stdout, "Response from `AdminLicenseManagementAPI.ApiV1AdminLicenseActivatePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminLicenseActivatePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**ActivateLicenseRequest**](ActivateLicenseRequest.md) | License to issue params, signature not needed here | 

### Return type

[**License**](License.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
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

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminLicensePost

> License ApiV1AdminLicensePost(ctx).File(file).Execute()

Upload license file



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
	file := os.NewFile(1234, "some_file") // *os.File | JSON file containing license data

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminLicenseManagementAPI.ApiV1AdminLicensePost(context.Background()).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminLicenseManagementAPI.ApiV1AdminLicensePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminLicensePost`: License
	fmt.Fprintf(os.Stdout, "Response from `AdminLicenseManagementAPI.ApiV1AdminLicensePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminLicensePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **file** | ***os.File** | JSON file containing license data | 

### Return type

[**License**](License.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

