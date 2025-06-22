# SmtpSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **string** | From email address @Description Default sender email address @Example noreply@example.com | 
**Hostname** | **string** | SMTP server hostname @Description SMTP server hostname or IP address @Example smtp.example.com | 
**Password** | **string** | SMTP password @Description Password for SMTP authentication @Example password123 | 
**Port** | **int32** | SMTP server port @Description SMTP server port number @Example 587 | 
**Ssl** | Pointer to **bool** | SSL/TLS enabled @Description Whether to use SSL/TLS encryption @Example true | [optional] 
**Username** | **string** | SMTP username @Description Username for SMTP authentication @Example user@example.com | 

## Methods

### NewSmtpSettings

`func NewSmtpSettings(from string, hostname string, password string, port int32, username string, ) *SmtpSettings`

NewSmtpSettings instantiates a new SmtpSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSmtpSettingsWithDefaults

`func NewSmtpSettingsWithDefaults() *SmtpSettings`

NewSmtpSettingsWithDefaults instantiates a new SmtpSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *SmtpSettings) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *SmtpSettings) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *SmtpSettings) SetFrom(v string)`

SetFrom sets From field to given value.


### GetHostname

`func (o *SmtpSettings) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *SmtpSettings) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *SmtpSettings) SetHostname(v string)`

SetHostname sets Hostname field to given value.


### GetPassword

`func (o *SmtpSettings) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *SmtpSettings) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *SmtpSettings) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetPort

`func (o *SmtpSettings) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *SmtpSettings) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *SmtpSettings) SetPort(v int32)`

SetPort sets Port field to given value.


### GetSsl

`func (o *SmtpSettings) GetSsl() bool`

GetSsl returns the Ssl field if non-nil, zero value otherwise.

### GetSslOk

`func (o *SmtpSettings) GetSslOk() (*bool, bool)`

GetSslOk returns a tuple with the Ssl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsl

`func (o *SmtpSettings) SetSsl(v bool)`

SetSsl sets Ssl field to given value.

### HasSsl

`func (o *SmtpSettings) HasSsl() bool`

HasSsl returns a boolean if a field has been set.

### GetUsername

`func (o *SmtpSettings) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *SmtpSettings) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *SmtpSettings) SetUsername(v string)`

SetUsername sets Username field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


