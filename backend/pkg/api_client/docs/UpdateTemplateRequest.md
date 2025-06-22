# UpdateTemplateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Active** | Pointer to **bool** |  | [optional] 
**Content** | Pointer to [**TemplateContent**](TemplateContent.md) |  | [optional] 
**Metadata** | Pointer to [**TemplateMetadata**](TemplateMetadata.md) |  | [optional] 

## Methods

### NewUpdateTemplateRequest

`func NewUpdateTemplateRequest() *UpdateTemplateRequest`

NewUpdateTemplateRequest instantiates a new UpdateTemplateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateTemplateRequestWithDefaults

`func NewUpdateTemplateRequestWithDefaults() *UpdateTemplateRequest`

NewUpdateTemplateRequestWithDefaults instantiates a new UpdateTemplateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActive

`func (o *UpdateTemplateRequest) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *UpdateTemplateRequest) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *UpdateTemplateRequest) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *UpdateTemplateRequest) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetContent

`func (o *UpdateTemplateRequest) GetContent() TemplateContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *UpdateTemplateRequest) GetContentOk() (*TemplateContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *UpdateTemplateRequest) SetContent(v TemplateContent)`

SetContent sets Content field to given value.

### HasContent

`func (o *UpdateTemplateRequest) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetMetadata

`func (o *UpdateTemplateRequest) GetMetadata() TemplateMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *UpdateTemplateRequest) GetMetadataOk() (*TemplateMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *UpdateTemplateRequest) SetMetadata(v TemplateMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *UpdateTemplateRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


