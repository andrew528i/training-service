# \AdminSettingsManagementAPI

All URIs are relative to *http://localhost:8888*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ApiV1AdminSettingsLdapGet**](AdminSettingsManagementAPI.md#ApiV1AdminSettingsLdapGet) | **Get** /api/v1/admin/settings/ldap | Get LDAP settings
[**ApiV1AdminSettingsLdapPut**](AdminSettingsManagementAPI.md#ApiV1AdminSettingsLdapPut) | **Put** /api/v1/admin/settings/ldap | Update LDAP settings
[**ApiV1AdminSettingsLicenseGet**](AdminSettingsManagementAPI.md#ApiV1AdminSettingsLicenseGet) | **Get** /api/v1/admin/settings/license | Get license settings
[**ApiV1AdminSettingsLicensePut**](AdminSettingsManagementAPI.md#ApiV1AdminSettingsLicensePut) | **Put** /api/v1/admin/settings/license | Update license settings
[**ApiV1AdminSettingsSmtpGet**](AdminSettingsManagementAPI.md#ApiV1AdminSettingsSmtpGet) | **Get** /api/v1/admin/settings/smtp | Get SMTP settings
[**ApiV1AdminSettingsSmtpPut**](AdminSettingsManagementAPI.md#ApiV1AdminSettingsSmtpPut) | **Put** /api/v1/admin/settings/smtp | Update SMTP settings
[**ApiV1AdminSettingsSystemGet**](AdminSettingsManagementAPI.md#ApiV1AdminSettingsSystemGet) | **Get** /api/v1/admin/settings/system | Get system settings
[**ApiV1AdminSettingsSystemPut**](AdminSettingsManagementAPI.md#ApiV1AdminSettingsSystemPut) | **Put** /api/v1/admin/settings/system | Update system settings



## ApiV1AdminSettingsLdapGet

> LdapSettings ApiV1AdminSettingsLdapGet(ctx).Execute()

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
	resp, r, err := apiClient.AdminSettingsManagementAPI.ApiV1AdminSettingsLdapGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.ApiV1AdminSettingsLdapGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminSettingsLdapGet`: LdapSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.ApiV1AdminSettingsLdapGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminSettingsLdapGetRequest struct via the builder pattern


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


## ApiV1AdminSettingsLdapPut

> LdapSettings ApiV1AdminSettingsLdapPut(ctx).Request(request).Execute()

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
	resp, r, err := apiClient.AdminSettingsManagementAPI.ApiV1AdminSettingsLdapPut(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.ApiV1AdminSettingsLdapPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminSettingsLdapPut`: LdapSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.ApiV1AdminSettingsLdapPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminSettingsLdapPutRequest struct via the builder pattern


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


## ApiV1AdminSettingsLicenseGet

> LicenseSettings ApiV1AdminSettingsLicenseGet(ctx).Execute()

Get license settings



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
	resp, r, err := apiClient.AdminSettingsManagementAPI.ApiV1AdminSettingsLicenseGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.ApiV1AdminSettingsLicenseGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminSettingsLicenseGet`: LicenseSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.ApiV1AdminSettingsLicenseGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminSettingsLicenseGetRequest struct via the builder pattern


### Return type

[**LicenseSettings**](LicenseSettings.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminSettingsLicensePut

> LicenseSettings ApiV1AdminSettingsLicensePut(ctx).Request(request).Execute()

Update license settings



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
	request := *openapiclient.NewLicenseSettings() // LicenseSettings | License settings to update

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AdminSettingsManagementAPI.ApiV1AdminSettingsLicensePut(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.ApiV1AdminSettingsLicensePut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminSettingsLicensePut`: LicenseSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.ApiV1AdminSettingsLicensePut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminSettingsLicensePutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **request** | [**LicenseSettings**](LicenseSettings.md) | License settings to update | 

### Return type

[**LicenseSettings**](LicenseSettings.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ApiV1AdminSettingsSmtpGet

> SmtpSettings ApiV1AdminSettingsSmtpGet(ctx).Execute()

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
	resp, r, err := apiClient.AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminSettingsSmtpGet`: SmtpSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminSettingsSmtpGetRequest struct via the builder pattern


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


## ApiV1AdminSettingsSmtpPut

> SmtpSettings ApiV1AdminSettingsSmtpPut(ctx).Request(request).Execute()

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
	resp, r, err := apiClient.AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpPut(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminSettingsSmtpPut`: SmtpSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.ApiV1AdminSettingsSmtpPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminSettingsSmtpPutRequest struct via the builder pattern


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


## ApiV1AdminSettingsSystemGet

> SystemSettings ApiV1AdminSettingsSystemGet(ctx).Execute()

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
	resp, r, err := apiClient.AdminSettingsManagementAPI.ApiV1AdminSettingsSystemGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.ApiV1AdminSettingsSystemGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminSettingsSystemGet`: SystemSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.ApiV1AdminSettingsSystemGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminSettingsSystemGetRequest struct via the builder pattern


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


## ApiV1AdminSettingsSystemPut

> SystemSettings ApiV1AdminSettingsSystemPut(ctx).Request(request).Execute()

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
	resp, r, err := apiClient.AdminSettingsManagementAPI.ApiV1AdminSettingsSystemPut(context.Background()).Request(request).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AdminSettingsManagementAPI.ApiV1AdminSettingsSystemPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ApiV1AdminSettingsSystemPut`: SystemSettings
	fmt.Fprintf(os.Stdout, "Response from `AdminSettingsManagementAPI.ApiV1AdminSettingsSystemPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiApiV1AdminSettingsSystemPutRequest struct via the builder pattern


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

