# \AdminSettingsManagementAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AdminSettingsLdapGet**](AdminSettingsManagementAPI.md#AdminSettingsLdapGet) | **Get** /admin/settings/ldap | Get LDAP settings
[**AdminSettingsLdapPut**](AdminSettingsManagementAPI.md#AdminSettingsLdapPut) | **Put** /admin/settings/ldap | Update LDAP settings
[**AdminSettingsSmtpGet**](AdminSettingsManagementAPI.md#AdminSettingsSmtpGet) | **Get** /admin/settings/smtp | Get SMTP settings
[**AdminSettingsSmtpPut**](AdminSettingsManagementAPI.md#AdminSettingsSmtpPut) | **Put** /admin/settings/smtp | Update SMTP settings
[**AdminSettingsSystemGet**](AdminSettingsManagementAPI.md#AdminSettingsSystemGet) | **Get** /admin/settings/system | Get system settings
[**AdminSettingsSystemPut**](AdminSettingsManagementAPI.md#AdminSettingsSystemPut) | **Put** /admin/settings/system | Update system settings



## AdminSettingsLdapGet

> LdapSettings AdminSettingsLdapGet(ctx).Execute()

Get LDAP settings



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
	resp, r, err := apiClient.AdminSettingsManagementAPI.AdminSettingsLdapGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.AdminSettingsLdapGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AdminSettingsLdapGet`: LdapSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.AdminSettingsLdapGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiAdminSettingsLdapGetRequest struct via the builder pattern


### Return type

[**LdapSettings**](LdapSettings.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AdminSettingsLdapPut

> LdapSettings AdminSettingsLdapPut(ctx).Request(request).Execute()

Update LDAP settings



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
	request := *openapiclient.NewLdapSettings("example.com", "ldap.example.com", "qwerty123", int32(389), "tls", "admin@example.com") // LdapSettings | LDAP settings to update

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminSettingsManagementAPI.AdminSettingsLdapPut(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.AdminSettingsLdapPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AdminSettingsLdapPut`: LdapSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.AdminSettingsLdapPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAdminSettingsLdapPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**LdapSettings**](LdapSettings.md) | LDAP settings to update | 

### Return type

[**LdapSettings**](LdapSettings.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AdminSettingsSmtpGet

> SmtpSettings AdminSettingsSmtpGet(ctx).Execute()

Get SMTP settings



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
	resp, r, err := apiClient.AdminSettingsManagementAPI.AdminSettingsSmtpGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.AdminSettingsSmtpGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AdminSettingsSmtpGet`: SmtpSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.AdminSettingsSmtpGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiAdminSettingsSmtpGetRequest struct via the builder pattern


### Return type

[**SmtpSettings**](SmtpSettings.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AdminSettingsSmtpPut

> SmtpSettings AdminSettingsSmtpPut(ctx).Request(request).Execute()

Update SMTP settings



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
	request := *openapiclient.NewSmtpSettings("noreply@example.com", "smtp.example.com", "password123", int32(587), "user@example.com") // SmtpSettings | SMTP settings to update

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminSettingsManagementAPI.AdminSettingsSmtpPut(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.AdminSettingsSmtpPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AdminSettingsSmtpPut`: SmtpSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.AdminSettingsSmtpPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAdminSettingsSmtpPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**SmtpSettings**](SmtpSettings.md) | SMTP settings to update | 

### Return type

[**SmtpSettings**](SmtpSettings.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AdminSettingsSystemGet

> SystemSettings AdminSettingsSystemGet(ctx).Execute()

Get system settings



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
	resp, r, err := apiClient.AdminSettingsManagementAPI.AdminSettingsSystemGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.AdminSettingsSystemGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AdminSettingsSystemGet`: SystemSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.AdminSettingsSystemGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiAdminSettingsSystemGetRequest struct via the builder pattern


### Return type

[**SystemSettings**](SystemSettings.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AdminSettingsSystemPut

> SystemSettings AdminSettingsSystemPut(ctx).Request(request).Execute()

Update system settings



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
	request := *openapiclient.NewSystemSettings("https://static.example.com", "/var/www/static") // SystemSettings | System settings to update

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminSettingsManagementAPI.AdminSettingsSystemPut(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.AdminSettingsSystemPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AdminSettingsSystemPut`: SystemSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.AdminSettingsSystemPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAdminSettingsSystemPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**SystemSettings**](SystemSettings.md) | System settings to update | 

### Return type

[**SystemSettings**](SystemSettings.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

