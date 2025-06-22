# \AdminUserManagementAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminUserGet**](AdminUserManagementAPI.md#ApiV1AdminUserGet) | **Get** /api/v1/admin/user | Get users list
[**ApiV1AdminUserLdapPost**](AdminUserManagementAPI.md#ApiV1AdminUserLdapPost) | **Post** /api/v1/admin/user/ldap | Search LDAP users
[**ApiV1AdminUserPost**](AdminUserManagementAPI.md#ApiV1AdminUserPost) | **Post** /api/v1/admin/user | Create new user
[**ApiV1AdminUserUserIdGet**](AdminUserManagementAPI.md#ApiV1AdminUserUserIdGet) | **Get** /api/v1/admin/user/{user_id} | Get user by ID
[**ApiV1AdminUserUserIdPut**](AdminUserManagementAPI.md#ApiV1AdminUserUserIdPut) | **Put** /api/v1/admin/user/{user_id} | Update user



## ApiV1AdminUserGet

> UsersResponse ApiV1AdminUserGet(ctx).Page(page).Size(size).Execute()

Get users list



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
	size := int32(56) // int32 | Number of items per page (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminUserManagementAPI.ApiV1AdminUserGet(context.Background()).Page(page).Size(size).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserManagementAPI.ApiV1AdminUserGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminUserGet`: UsersResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminUserManagementAPI.ApiV1AdminUserGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **int32** | Page number for pagination | [default to 1]
 **size** | **int32** | Number of items per page | [default to 10]

### Return type

[**UsersResponse**](UsersResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminUserLdapPost

> SearchLdapUsersResponse ApiV1AdminUserLdapPost(ctx).Request(request).Execute()

Search LDAP users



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
	request := *openapiclient.NewSearchLdapUsersRequest("john") // SearchLdapUsersRequest | Search criteria for finding LDAP users

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminUserManagementAPI.ApiV1AdminUserLdapPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserManagementAPI.ApiV1AdminUserLdapPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminUserLdapPost`: SearchLdapUsersResponse
	fmt.Fprintf(os.Stdout, "Response from `AdminUserManagementAPI.ApiV1AdminUserLdapPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserLdapPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**SearchLdapUsersRequest**](SearchLdapUsersRequest.md) | Search criteria for finding LDAP users | 

### Return type

[**SearchLdapUsersResponse**](SearchLdapUsersResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminUserPost

> User ApiV1AdminUserPost(ctx).Request(request).Execute()

Create new user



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
	request := *openapiclient.NewCreateUserRequest("jane.doe@example.com", "password123", "jane_doe") // CreateUserRequest | New user information (username, email, password required)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminUserManagementAPI.ApiV1AdminUserPost(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserManagementAPI.ApiV1AdminUserPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminUserPost`: User
	fmt.Fprintf(os.Stdout, "Response from `AdminUserManagementAPI.ApiV1AdminUserPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**CreateUserRequest**](CreateUserRequest.md) | New user information (username, email, password required) | 

### Return type

[**User**](User.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminUserUserIdGet

> User ApiV1AdminUserUserIdGet(ctx, userId).Execute()

Get user by ID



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
	userId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Client unique identifier

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminUserManagementAPI.ApiV1AdminUserUserIdGet(context.Background(), userId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserManagementAPI.ApiV1AdminUserUserIdGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminUserUserIdGet`: User
	fmt.Fprintf(os.Stdout, "Response from `AdminUserManagementAPI.ApiV1AdminUserUserIdGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**userId** | **string** | Client unique identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserUserIdGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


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


## ApiV1AdminUserUserIdPut

> User ApiV1AdminUserUserIdPut(ctx, userId).Request(request).Execute()

Update user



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
	userId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Client unique identifier
	request := *openapiclient.NewUpdateUserRequest() // UpdateUserRequest | Client fields to update (all fields optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminUserManagementAPI.ApiV1AdminUserUserIdPut(context.Background(), userId).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminUserManagementAPI.ApiV1AdminUserUserIdPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminUserUserIdPut`: User
	fmt.Fprintf(os.Stdout, "Response from `AdminUserManagementAPI.ApiV1AdminUserUserIdPut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**userId** | **string** | Client unique identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminUserUserIdPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **request** | [**UpdateUserRequest**](UpdateUserRequest.md) | Client fields to update (all fields optional) | 

### Return type

[**User**](User.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

