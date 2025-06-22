# \ClientAuthenticationAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1ClientSignInPost**](ClientAuthenticationAPI.md#ApiV1ClientSignInPost) | **Post** /api/v1/client/sign-in | Client sign-in



## ApiV1ClientSignInPost

> ClientSession ApiV1ClientSignInPost(ctx).Request(request).Execute()

Client sign-in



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
	request := *openapiclient.NewClientSignInRequest("client-123") // ClientSignInRequest | Client sign-in credentials

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAuthenticationAPI.ApiV1ClientSignInPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAuthenticationAPI.ApiV1ClientSignInPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1ClientSignInPost`: ClientSession
	fmt.Fprintf(os.Stdout, "Response from `ClientAuthenticationAPI.ApiV1ClientSignInPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1ClientSignInPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**ClientSignInRequest**](ClientSignInRequest.md) | Client sign-in credentials | 

### Return type

[**ClientSession**](ClientSession.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

