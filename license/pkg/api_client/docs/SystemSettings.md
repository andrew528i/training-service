# SystemSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ldap** | Pointer to **bool** | LDAP enabled @Description Whether LDAP authentication is enabled @Example true | [optional] 
**StaticBaseUrl** | **string** | Static base URL @Description Base URL for static content delivery @Example https://static.example.com | 
**StaticVolumePath** | **string** | Static volume path @Description File system path for static content storage @Example /var/www/static | 

## Methods

### NewSystemSettings

`func NewSystemSettings(staticBaseUrl string, staticVolumePath string, ) *SystemSettings`

NewSystemSettings instantiates a new SystemSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSystemSettingsWithDefaults

`func NewSystemSettingsWithDefaults() *SystemSettings`

NewSystemSettingsWithDefaults instantiates a new SystemSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLdap

`func (o *SystemSettings) GetLdap() bool`

GetLdap returns the Ldap field if non-nil, zero value otherwise.

### GetLdapOk

`func (o *SystemSettings) GetLdapOk() (*bool, bool)`

GetLdapOk returns a tuple with the Ldap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLdap

`func (o *SystemSettings) SetLdap(v bool)`

SetLdap sets Ldap field to given value.

### HasLdap

`func (o *SystemSettings) HasLdap() bool`

HasLdap returns a boolean if a field has been set.

### GetStaticBaseUrl

`func (o *SystemSettings) GetStaticBaseUrl() string`

GetStaticBaseUrl returns the StaticBaseUrl field if non-nil, zero value otherwise.

### GetStaticBaseUrlOk

`func (o *SystemSettings) GetStaticBaseUrlOk() (*string, bool)`

GetStaticBaseUrlOk returns a tuple with the StaticBaseUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaticBaseUrl

`func (o *SystemSettings) SetStaticBaseUrl(v string)`

SetStaticBaseUrl sets StaticBaseUrl field to given value.


### GetStaticVolumePath

`func (o *SystemSettings) GetStaticVolumePath() string`

GetStaticVolumePath returns the StaticVolumePath field if non-nil, zero value otherwise.

### GetStaticVolumePathOk

`func (o *SystemSettings) GetStaticVolumePathOk() (*string, bool)`

GetStaticVolumePathOk returns a tuple with the StaticVolumePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaticVolumePath

`func (o *SystemSettings) SetStaticVolumePath(v string)`

SetStaticVolumePath sets StaticVolumePath field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


