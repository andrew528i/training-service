# \AdminUserAuthenticationAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminUserPasswordConfirmPost**](AdminUserAuthenticationAPI.md#ApiV1AdminUserPasswordConfirmPost) | **Post** /api/v1/admin/user/password/confirm | Confirm password reset
[**ApiV1AdminUserPasswordResetPost**](AdminUserAuthenticationAPI.md#ApiV1AdminUserPasswordResetPost) | **Post** /api/v1/admin/user/password/reset | Request password reset
[**ApiV1AdminUserRefreshPost**](AdminUserAuthenticationAPI.md#ApiV1AdminUserRefreshPost) | **Post** /api/v1/admin/user/refresh | Refresh JWT token
[**ApiV1AdminUserSignInPost**](AdminUserAuthenticationAPI.md#ApiV1AdminUserSignInPost) | **Post** /api/v1/admin/user/sign-in | User sign-in
[**ApiV1AdminUserVerifyGet**](AdminUserAuthenticationAPI.md#ApiV1AdminUserVerifyGet) | **Get** /api/v1/admin/user/verify | Verify JWT token



## ApiV1AdminUserPasswordConfirmPost

> ApiV1AdminUserPasswordConfirmPost(ctx).Request(request).Execute()

Confirm password reset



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
	request := *openapiclient.NewConfirmUserPasswordRequest("newSecurePassword123", "abc123def456ghi789") // ConfirmUserPasswordRequest | One-time token and new password

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordConfirmPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserAuthenticationAPI.ApiV1AdminUserPasswordConfirmPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserPasswordConfirmPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**ConfirmUserPasswordRequest**](ConfirmUserPasswordRequest.md) | One-time token and new password | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminUserPasswordResetPost

> ApiV1AdminUserPasswordResetPost(ctx).Request(request).Execute()

Request password reset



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
	request := *openapiclient.NewResetUserPasswordRequest("john.doe@example.com") // ResetUserPasswordRequest | Email address for password reset

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AdminUserAuthenticationAPI.ApiV1AdminUserPasswordResetPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserAuthenticationAPI.ApiV1AdminUserPasswordResetPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserPasswordResetPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**ResetUserPasswordRequest**](ResetUserPasswordRequest.md) | Email address for password reset | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminUserRefreshPost

> UserSession ApiV1AdminUserRefreshPost(ctx).Request(request).Execute()

Refresh JWT token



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
	request := *openapiclient.NewUserRefreshTokenRequest("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...") // UserRefreshTokenRequest | Valid refresh token to generate new tokens

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminUserAuthenticationAPI.ApiV1AdminUserRefreshPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserAuthenticationAPI.ApiV1AdminUserRefreshPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminUserRefreshPost`: UserSession
	fmt.Fprintf(os.Stdout, "Response from `AdminUserAuthenticationAPI.ApiV1AdminUserRefreshPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserRefreshPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**UserRefreshTokenRequest**](UserRefreshTokenRequest.md) | Valid refresh token to generate new tokens | 

### Return type

[**UserSession**](UserSession.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminUserSignInPost

> UserSession ApiV1AdminUserSignInPost(ctx).Request(request).Execute()

User sign-in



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
	request := *openapiclient.NewUserSignInRequest("john_doe", "password123") // UserSignInRequest | Client credentials for authentication

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminUserSignInPost`: UserSession
	fmt.Fprintf(os.Stdout, "Response from `AdminUserAuthenticationAPI.ApiV1AdminUserSignInPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserSignInPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**UserSignInRequest**](UserSignInRequest.md) | Client credentials for authentication | 

### Return type

[**UserSession**](UserSession.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminUserVerifyGet

> User ApiV1AdminUserVerifyGet(ctx).Execute()

Verify JWT token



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
	resp, r, err := apiClient.AdminUserAuthenticationAPI.ApiV1AdminUserVerifyGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserAuthenticationAPI.ApiV1AdminUserVerifyGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminUserVerifyGet`: User
	fmt.Fprintf(os.Stdout, "Response from `AdminUserAuthenticationAPI.ApiV1AdminUserVerifyGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserVerifyGetRequest struct via the builder pattern


### Return type

[**User**](User.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

