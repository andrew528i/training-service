# ConfirmUserPasswordRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NewPassword** | **string** |  | 
**OneTimeToken** | **string** |  | 

## Methods

### NewConfirmUserPasswordRequest

`func NewConfirmUserPasswordRequest(newPassword string, oneTimeToken string, ) *ConfirmUserPasswordRequest`

NewConfirmUserPasswordRequest instantiates a new ConfirmUserPasswordRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfirmUserPasswordRequestWithDefaults

`func NewConfirmUserPasswordRequestWithDefaults() *ConfirmUserPasswordRequest`

NewConfirmUserPasswordRequestWithDefaults instantiates a new ConfirmUserPasswordRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNewPassword

`func (o *ConfirmUserPasswordRequest) GetNewPassword() string`

GetNewPassword returns the NewPassword field if non-nil, zero value otherwise.

### GetNewPasswordOk

`func (o *ConfirmUserPasswordRequest) GetNewPasswordOk() (*string, bool)`

GetNewPasswordOk returns a tuple with the NewPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewPassword

`func (o *ConfirmUserPasswordRequest) SetNewPassword(v string)`

SetNewPassword sets NewPassword field to given value.


### GetOneTimeToken

`func (o *ConfirmUserPasswordRequest) GetOneTimeToken() string`

GetOneTimeToken returns the OneTimeToken field if non-nil, zero value otherwise.

### GetOneTimeTokenOk

`func (o *ConfirmUserPasswordRequest) GetOneTimeTokenOk() (*string, bool)`

GetOneTimeTokenOk returns a tuple with the OneTimeToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOneTimeToken

`func (o *ConfirmUserPasswordRequest) SetOneTimeToken(v string)`

SetOneTimeToken sets OneTimeToken field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


