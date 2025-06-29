# \AdminLicenseManagementAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminLicenseDownloadLicenseIdGet**](AdminLicenseManagementAPI.md#ApiV1AdminLicenseDownloadLicenseIdGet) | **Get** /api/v1/admin/license/download/{license_id} | Get licenses list
[**ApiV1AdminLicenseGet**](AdminLicenseManagementAPI.md#ApiV1AdminLicenseGet) | **Get** /api/v1/admin/license | Get licenses list
[**ApiV1AdminLicenseModuleGet**](AdminLicenseManagementAPI.md#ApiV1AdminLicenseModuleGet) | **Get** /api/v1/admin/license/module | Get modules list
[**ApiV1AdminLicensePost**](AdminLicenseManagementAPI.md#ApiV1AdminLicensePost) | **Post** /api/v1/admin/license | Upload license file



## ApiV1AdminLicenseDownloadLicenseIdGet

> *os.File ApiV1AdminLicenseDownloadLicenseIdGet(ctx, licenseId).Execute()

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
	licenseId := "licenseId_example" // string | License ID (UUID)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminLicenseManagementAPI.ApiV1AdminLicenseDownloadLicenseIdGet(context.Background(), licenseId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminLicenseManagementAPI.ApiV1AdminLicenseDownloadLicenseIdGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminLicenseDownloadLicenseIdGet`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `AdminLicenseManagementAPI.ApiV1AdminLicenseDownloadLicenseIdGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**licenseId** | **string** | License ID (UUID) | 

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminLicenseDownloadLicenseIdGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[***os.File**](*os.File.md)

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


## ApiV1AdminLicenseModuleGet

> LicenseModulesResponse ApiV1AdminLicenseModuleGet(ctx).Execute()

Get modules list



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminLicenseManagementAPI.ApiV1AdminLicenseModuleGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminLicenseManagementAPI.ApiV1AdminLicenseModuleGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminLicenseModuleGet`: LicenseModulesResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminLicenseManagementAPI.ApiV1AdminLicenseModuleGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminLicenseModuleGetRequest struct via the builder pattern


### Return type

[**LicenseModulesResponse**](LicenseModulesResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminLicensePost

> License ApiV1AdminLicensePost(ctx).Capacity(capacity).Comment(comment).Contract(contract).CreatedAt(createdAt).ExpiresAt(expiresAt).GracePeriod(gracePeriod).Id(id).Modules(modules).Signature(signature).StartsAt(startsAt).Type_(type_).Execute()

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
	capacity := int32(56) // int32 |  (optional)
	comment := "comment_example" // string |  (optional)
	contract := "contract_example" // string |  (optional)
	createdAt := "createdAt_example" // string |  (optional)
	expiresAt := "expiresAt_example" // string |  (optional)
	gracePeriod := "gracePeriod_example" // string |  (optional)
	id := "id_example" // string |  (optional)
	modules := []openapiclient.LicenseModule{*openapiclient.NewLicenseModule()} // []LicenseModule |  (optional)
	signature := "signature_example" // string |  (optional)
	startsAt := "startsAt_example" // string |  (optional)
	type_ := "type__example" // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminLicenseManagementAPI.ApiV1AdminLicensePost(context.Background()).Capacity(capacity).Comment(comment).Contract(contract).CreatedAt(createdAt).ExpiresAt(expiresAt).GracePeriod(gracePeriod).Id(id).Modules(modules).Signature(signature).StartsAt(startsAt).Type_(type_).Execute()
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
 **capacity** | **int32** |  | 
 **comment** | **string** |  | 
 **contract** | **string** |  | 
 **createdAt** | **string** |  | 
 **expiresAt** | **string** |  | 
 **gracePeriod** | **string** |  | 
 **id** | **string** |  | 
 **modules** | [**[]LicenseModule**](LicenseModule.md) |  | 
 **signature** | **string** |  | 
 **startsAt** | **string** |  | 
 **type_** | **string** |  | 

### Return type

[**License**](License.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

