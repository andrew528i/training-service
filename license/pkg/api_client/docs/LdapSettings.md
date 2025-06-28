# LdapSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Domain** | **string** | LDAP domain @Description LDAP domain for authentication @Example example.com | 
**Hostname** | **string** | LDAP server hostname @Description LDAP server hostname or IP address @Example ldap.example.com | 
**Password** | **string** | LDAP password @Description Password for LDAP binding @Example qwerty123 | 
**Port** | **int32** | LDAP server port @Description LDAP server port number @Example 389 | 
**Ssl** | **string** | SSL configuration @Description SSL/TLS configuration (none, ssl, tls) @Example tls | 
**Username** | **string** | LDAP username @Description Username for LDAP binding @Example admin@example.com | 

## Methods

### NewLdapSettings

`func NewLdapSettings(domain string, hostname string, password string, port int32, ssl string, username string, ) *LdapSettings`

NewLdapSettings instantiates a new LdapSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLdapSettingsWithDefaults

`func NewLdapSettingsWithDefaults() *LdapSettings`

NewLdapSettingsWithDefaults instantiates a new LdapSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDomain

`func (o *LdapSettings) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *LdapSettings) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *LdapSettings) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetHostname

`func (o *LdapSettings) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *LdapSettings) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *LdapSettings) SetHostname(v string)`

SetHostname sets Hostname field to given value.


### GetPassword

`func (o *LdapSettings) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *LdapSettings) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *LdapSettings) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetPort

`func (o *LdapSettings) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *LdapSettings) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *LdapSettings) SetPort(v int32)`

SetPort sets Port field to given value.


### GetSsl

`func (o *LdapSettings) GetSsl() string`

GetSsl returns the Ssl field if non-nil, zero value otherwise.

### GetSslOk

`func (o *LdapSettings) GetSslOk() (*string, bool)`

GetSslOk returns a tuple with the Ssl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsl

`func (o *LdapSettings) SetSsl(v string)`

SetSsl sets Ssl field to given value.


### GetUsername

`func (o *LdapSettings) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *LdapSettings) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *LdapSettings) SetUsername(v string)`

SetUsername sets Username field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


