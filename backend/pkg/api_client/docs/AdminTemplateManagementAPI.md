# \AdminTemplateManagementAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminTemplateGet**](AdminTemplateManagementAPI.md#ApiV1AdminTemplateGet) | **Get** /api/v1/admin/template | Get templates list
[**ApiV1AdminTemplateIdArchivePost**](AdminTemplateManagementAPI.md#ApiV1AdminTemplateIdArchivePost) | **Post** /api/v1/admin/template/{id}/archive | Archive a template
[**ApiV1AdminTemplateIdPut**](AdminTemplateManagementAPI.md#ApiV1AdminTemplateIdPut) | **Put** /api/v1/admin/template/{id} | Update a template
[**ApiV1AdminTemplateUploadPost**](AdminTemplateManagementAPI.md#ApiV1AdminTemplateUploadPost) | **Post** /api/v1/admin/template/upload | Upload template bundles



## ApiV1AdminTemplateGet

> TemplatesResponse ApiV1AdminTemplateGet(ctx).Archived(archived).Execute()

Get templates list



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
	archived := true // bool | Filter by archived status (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminTemplateManagementAPI.ApiV1AdminTemplateGet(context.Background()).Archived(archived).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminTemplateManagementAPI.ApiV1AdminTemplateGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminTemplateGet`: TemplatesResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminTemplateManagementAPI.ApiV1AdminTemplateGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminTemplateGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **archived** | **bool** | Filter by archived status | [default to false]

### Return type

[**TemplatesResponse**](TemplatesResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminTemplateIdArchivePost

> Template ApiV1AdminTemplateIdArchivePost(ctx, id).Execute()

Archive a template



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
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Template UUID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminTemplateManagementAPI.ApiV1AdminTemplateIdArchivePost(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminTemplateManagementAPI.ApiV1AdminTemplateIdArchivePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminTemplateIdArchivePost`: Template
	fmt.Fprintf(os.Stdout, "Response from `AdminTemplateManagementAPI.ApiV1AdminTemplateIdArchivePost`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Template UUID | 

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminTemplateIdArchivePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Template**](Template.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminTemplateIdPut

> Template ApiV1AdminTemplateIdPut(ctx, id).Request(request).Execute()

Update a template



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
	id := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Template UUID
	request := *openapiclient.NewUpdateTemplateRequest() // UpdateTemplateRequest | Template update data

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut(context.Background(), id).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminTemplateIdPut`: Template
	fmt.Fprintf(os.Stdout, "Response from `AdminTemplateManagementAPI.ApiV1AdminTemplateIdPut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Template UUID | 

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminTemplateIdPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **request** | [**UpdateTemplateRequest**](UpdateTemplateRequest.md) | Template update data | 

### Return type

[**Template**](Template.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminTemplateUploadPost

> TemplatesResponse ApiV1AdminTemplateUploadPost(ctx).Files(files).Execute()

Upload template bundles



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
	files := []*os.File{"TODO"} // []*os.File | Array of zip files containing template bundles

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminTemplateManagementAPI.ApiV1AdminTemplateUploadPost(context.Background()).Files(files).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminTemplateManagementAPI.ApiV1AdminTemplateUploadPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminTemplateUploadPost`: TemplatesResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminTemplateManagementAPI.ApiV1AdminTemplateUploadPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminTemplateUploadPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **files** | **[]*os.File** | Array of zip files containing template bundles | 

### Return type

[**TemplatesResponse**](TemplatesResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

