# LicensesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Active** | Pointer to [**License**](License.md) |  | [optional] 
**Licenses** | Pointer to [**[]License**](License.md) |  | [optional] 

## Methods

### NewLicensesResponse

`func NewLicensesResponse() *LicensesResponse`

NewLicensesResponse instantiates a new LicensesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLicensesResponseWithDefaults

`func NewLicensesResponseWithDefaults() *LicensesResponse`

NewLicensesResponseWithDefaults instantiates a new LicensesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActive

`func (o *LicensesResponse) GetActive() License`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *LicensesResponse) GetActiveOk() (*License, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *LicensesResponse) SetActive(v License)`

SetActive sets Active field to given value.

### HasActive

`func (o *LicensesResponse) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetLicenses

`func (o *LicensesResponse) GetLicenses() []License`

GetLicenses returns the Licenses field if non-nil, zero value otherwise.

### GetLicensesOk

`func (o *LicensesResponse) GetLicensesOk() (*[]License, bool)`

GetLicensesOk returns a tuple with the Licenses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenses

`func (o *LicensesResponse) SetLicenses(v []License)`

SetLicenses sets Licenses field to given value.

### HasLicenses

`func (o *LicensesResponse) HasLicenses() bool`

HasLicenses returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


