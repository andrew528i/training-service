# \ClientTrainingAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**TrainingGet**](ClientTrainingAPI.md#TrainingGet) | **Get** /training | Get training sessions
[**TrainingPost**](ClientTrainingAPI.md#TrainingPost) | **Post** /training | Start new training
[**TrainingTrainingIdPut**](ClientTrainingAPI.md#TrainingTrainingIdPut) | **Put** /training/{training_id} | Update training session



## TrainingGet

> []Training TrainingGet(ctx).Execute()

Get training sessions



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
	resp, r, err := apiClient.ClientTrainingAPI.TrainingGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientTrainingAPI.TrainingGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TrainingGet`: []Training
	fmt.Fprintf(os.Stdout, "Response from `ClientTrainingAPI.TrainingGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiTrainingGetRequest struct via the builder pattern


### Return type

[**[]Training**](Training.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TrainingPost

> Training TrainingPost(ctx).Request(request).Execute()

Start new training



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
	request := *openapiclient.NewStartTrainingRequest("456e7890-e12b-34d5-a678-901234567890") // StartTrainingRequest | Training start request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientTrainingAPI.TrainingPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientTrainingAPI.TrainingPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TrainingPost`: Training
	fmt.Fprintf(os.Stdout, "Response from `ClientTrainingAPI.TrainingPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTrainingPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**StartTrainingRequest**](StartTrainingRequest.md) | Training start request | 

### Return type

[**Training**](Training.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TrainingTrainingIdPut

> Training TrainingTrainingIdPut(ctx, trainingId).Request(request).Execute()

Update training session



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
	trainingId := "trainingId_example" // string | Training ID
	request := *openapiclient.NewUpdateTrainingRequest("completed") // UpdateTrainingRequest | Training update request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientTrainingAPI.TrainingTrainingIdPut(context.Background(), trainingId).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientTrainingAPI.TrainingTrainingIdPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TrainingTrainingIdPut`: Training
	fmt.Fprintf(os.Stdout, "Response from `ClientTrainingAPI.TrainingTrainingIdPut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**trainingId** | **string** | Training ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiTrainingTrainingIdPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **request** | [**UpdateTrainingRequest**](UpdateTrainingRequest.md) | Training update request | 

### Return type

[**Training**](Training.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

