# Training

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Training ID @Description Unique identifier for the training session @Example 123e4567-e89b-12d3-a456-426614174000 | 
**Status** | **string** | Training status @Description Current status of the training (new, pending, completed) @Example pending | 
**Template** | [**Template**](Template.md) | Training template @Description Template used for this training session | 

## Methods

### NewTraining

`func NewTraining(id string, status string, template Template, ) *Training`

NewTraining instantiates a new Training object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTrainingWithDefaults

`func NewTrainingWithDefaults() *Training`

NewTrainingWithDefaults instantiates a new Training object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Training) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Training) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Training) SetId(v string)`

SetId sets Id field to given value.


### GetStatus

`func (o *Training) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Training) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Training) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetTemplate

`func (o *Training) GetTemplate() Template`

GetTemplate returns the Template field if non-nil, zero value otherwise.

### GetTemplateOk

`func (o *Training) GetTemplateOk() (*Template, bool)`

GetTemplateOk returns a tuple with the Template field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplate

`func (o *Training) SetTemplate(v Template)`

SetTemplate sets Template field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


