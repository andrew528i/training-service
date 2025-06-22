# Metric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ActionTimestamp** | Pointer to **string** |  | [optional] 
**AppVersion** | Pointer to **string** |  | [optional] 
**CompletionStatus** | Pointer to **string** | Session metrics | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**DeviceInfo** | Pointer to **string** |  | [optional] 
**ElementId** | Pointer to **string** | Interactive element metrics | [optional] 
**ElementType** | Pointer to **string** |  | [optional] 
**EntryTimestamp** | Pointer to **string** |  | [optional] 
**EventTimestamp** | Pointer to **string** |  | [optional] 
**EventType** | **string** |  | 
**ExitTimestamp** | Pointer to **string** |  | [optional] 
**FromScreenId** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**InteractionResult** | Pointer to **string** |  | [optional] 
**InteractionType** | Pointer to **string** |  | [optional] 
**IsComplete** | Pointer to **bool** |  | [optional] 
**MediaId** | Pointer to **string** | Media metrics | [optional] 
**MediaType** | Pointer to **string** |  | [optional] 
**NavigationTimestamp** | Pointer to **string** |  | [optional] 
**NavigationType** | Pointer to **string** | Navigation metrics | [optional] 
**Platform** | Pointer to **string** |  | [optional] 
**PlaybackCompleted** | Pointer to **string** |  | [optional] 
**PlaybackDuration** | Pointer to **int32** |  | [optional] 
**PlaybackStarted** | Pointer to **string** |  | [optional] 
**ScreenId** | Pointer to **string** | Screen usage metrics | [optional] 
**ScreenType** | Pointer to **string** |  | [optional] 
**SessionId** | Pointer to **string** |  | [optional] 
**TemplateId** | Pointer to **string** |  | [optional] 
**TimeSpent** | Pointer to **int32** |  | [optional] 
**TimeToInteract** | Pointer to **int32** |  | [optional] 
**ToScreenId** | Pointer to **string** |  | [optional] 
**UserId** | **string** |  | 

## Methods

### NewMetric

`func NewMetric(eventType string, userId string, ) *Metric`

NewMetric instantiates a new Metric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricWithDefaults

`func NewMetricWithDefaults() *Metric`

NewMetricWithDefaults instantiates a new Metric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActionTimestamp

`func (o *Metric) GetActionTimestamp() string`

GetActionTimestamp returns the ActionTimestamp field if non-nil, zero value otherwise.

### GetActionTimestampOk

`func (o *Metric) GetActionTimestampOk() (*string, bool)`

GetActionTimestampOk returns a tuple with the ActionTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionTimestamp

`func (o *Metric) SetActionTimestamp(v string)`

SetActionTimestamp sets ActionTimestamp field to given value.

### HasActionTimestamp

`func (o *Metric) HasActionTimestamp() bool`

HasActionTimestamp returns a boolean if a field has been set.

### GetAppVersion

`func (o *Metric) GetAppVersion() string`

GetAppVersion returns the AppVersion field if non-nil, zero value otherwise.

### GetAppVersionOk

`func (o *Metric) GetAppVersionOk() (*string, bool)`

GetAppVersionOk returns a tuple with the AppVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppVersion

`func (o *Metric) SetAppVersion(v string)`

SetAppVersion sets AppVersion field to given value.

### HasAppVersion

`func (o *Metric) HasAppVersion() bool`

HasAppVersion returns a boolean if a field has been set.

### GetCompletionStatus

`func (o *Metric) GetCompletionStatus() string`

GetCompletionStatus returns the CompletionStatus field if non-nil, zero value otherwise.

### GetCompletionStatusOk

`func (o *Metric) GetCompletionStatusOk() (*string, bool)`

GetCompletionStatusOk returns a tuple with the CompletionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletionStatus

`func (o *Metric) SetCompletionStatus(v string)`

SetCompletionStatus sets CompletionStatus field to given value.

### HasCompletionStatus

`func (o *Metric) HasCompletionStatus() bool`

HasCompletionStatus returns a boolean if a field has been set.

### GetCreatedAt

`func (o *Metric) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *Metric) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *Metric) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *Metric) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDeviceInfo

`func (o *Metric) GetDeviceInfo() string`

GetDeviceInfo returns the DeviceInfo field if non-nil, zero value otherwise.

### GetDeviceInfoOk

`func (o *Metric) GetDeviceInfoOk() (*string, bool)`

GetDeviceInfoOk returns a tuple with the DeviceInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceInfo

`func (o *Metric) SetDeviceInfo(v string)`

SetDeviceInfo sets DeviceInfo field to given value.

### HasDeviceInfo

`func (o *Metric) HasDeviceInfo() bool`

HasDeviceInfo returns a boolean if a field has been set.

### GetElementId

`func (o *Metric) GetElementId() string`

GetElementId returns the ElementId field if non-nil, zero value otherwise.

### GetElementIdOk

`func (o *Metric) GetElementIdOk() (*string, bool)`

GetElementIdOk returns a tuple with the ElementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElementId

`func (o *Metric) SetElementId(v string)`

SetElementId sets ElementId field to given value.

### HasElementId

`func (o *Metric) HasElementId() bool`

HasElementId returns a boolean if a field has been set.

### GetElementType

`func (o *Metric) GetElementType() string`

GetElementType returns the ElementType field if non-nil, zero value otherwise.

### GetElementTypeOk

`func (o *Metric) GetElementTypeOk() (*string, bool)`

GetElementTypeOk returns a tuple with the ElementType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElementType

`func (o *Metric) SetElementType(v string)`

SetElementType sets ElementType field to given value.

### HasElementType

`func (o *Metric) HasElementType() bool`

HasElementType returns a boolean if a field has been set.

### GetEntryTimestamp

`func (o *Metric) GetEntryTimestamp() string`

GetEntryTimestamp returns the EntryTimestamp field if non-nil, zero value otherwise.

### GetEntryTimestampOk

`func (o *Metric) GetEntryTimestampOk() (*string, bool)`

GetEntryTimestampOk returns a tuple with the EntryTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntryTimestamp

`func (o *Metric) SetEntryTimestamp(v string)`

SetEntryTimestamp sets EntryTimestamp field to given value.

### HasEntryTimestamp

`func (o *Metric) HasEntryTimestamp() bool`

HasEntryTimestamp returns a boolean if a field has been set.

### GetEventTimestamp

`func (o *Metric) GetEventTimestamp() string`

GetEventTimestamp returns the EventTimestamp field if non-nil, zero value otherwise.

### GetEventTimestampOk

`func (o *Metric) GetEventTimestampOk() (*string, bool)`

GetEventTimestampOk returns a tuple with the EventTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventTimestamp

`func (o *Metric) SetEventTimestamp(v string)`

SetEventTimestamp sets EventTimestamp field to given value.

### HasEventTimestamp

`func (o *Metric) HasEventTimestamp() bool`

HasEventTimestamp returns a boolean if a field has been set.

### GetEventType

`func (o *Metric) GetEventType() string`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *Metric) GetEventTypeOk() (*string, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *Metric) SetEventType(v string)`

SetEventType sets EventType field to given value.


### GetExitTimestamp

`func (o *Metric) GetExitTimestamp() string`

GetExitTimestamp returns the ExitTimestamp field if non-nil, zero value otherwise.

### GetExitTimestampOk

`func (o *Metric) GetExitTimestampOk() (*string, bool)`

GetExitTimestampOk returns a tuple with the ExitTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExitTimestamp

`func (o *Metric) SetExitTimestamp(v string)`

SetExitTimestamp sets ExitTimestamp field to given value.

### HasExitTimestamp

`func (o *Metric) HasExitTimestamp() bool`

HasExitTimestamp returns a boolean if a field has been set.

### GetFromScreenId

`func (o *Metric) GetFromScreenId() string`

GetFromScreenId returns the FromScreenId field if non-nil, zero value otherwise.

### GetFromScreenIdOk

`func (o *Metric) GetFromScreenIdOk() (*string, bool)`

GetFromScreenIdOk returns a tuple with the FromScreenId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromScreenId

`func (o *Metric) SetFromScreenId(v string)`

SetFromScreenId sets FromScreenId field to given value.

### HasFromScreenId

`func (o *Metric) HasFromScreenId() bool`

HasFromScreenId returns a boolean if a field has been set.

### GetId

`func (o *Metric) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Metric) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Metric) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Metric) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInteractionResult

`func (o *Metric) GetInteractionResult() string`

GetInteractionResult returns the InteractionResult field if non-nil, zero value otherwise.

### GetInteractionResultOk

`func (o *Metric) GetInteractionResultOk() (*string, bool)`

GetInteractionResultOk returns a tuple with the InteractionResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInteractionResult

`func (o *Metric) SetInteractionResult(v string)`

SetInteractionResult sets InteractionResult field to given value.

### HasInteractionResult

`func (o *Metric) HasInteractionResult() bool`

HasInteractionResult returns a boolean if a field has been set.

### GetInteractionType

`func (o *Metric) GetInteractionType() string`

GetInteractionType returns the InteractionType field if non-nil, zero value otherwise.

### GetInteractionTypeOk

`func (o *Metric) GetInteractionTypeOk() (*string, bool)`

GetInteractionTypeOk returns a tuple with the InteractionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInteractionType

`func (o *Metric) SetInteractionType(v string)`

SetInteractionType sets InteractionType field to given value.

### HasInteractionType

`func (o *Metric) HasInteractionType() bool`

HasInteractionType returns a boolean if a field has been set.

### GetIsComplete

`func (o *Metric) GetIsComplete() bool`

GetIsComplete returns the IsComplete field if non-nil, zero value otherwise.

### GetIsCompleteOk

`func (o *Metric) GetIsCompleteOk() (*bool, bool)`

GetIsCompleteOk returns a tuple with the IsComplete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsComplete

`func (o *Metric) SetIsComplete(v bool)`

SetIsComplete sets IsComplete field to given value.

### HasIsComplete

`func (o *Metric) HasIsComplete() bool`

HasIsComplete returns a boolean if a field has been set.

### GetMediaId

`func (o *Metric) GetMediaId() string`

GetMediaId returns the MediaId field if non-nil, zero value otherwise.

### GetMediaIdOk

`func (o *Metric) GetMediaIdOk() (*string, bool)`

GetMediaIdOk returns a tuple with the MediaId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaId

`func (o *Metric) SetMediaId(v string)`

SetMediaId sets MediaId field to given value.

### HasMediaId

`func (o *Metric) HasMediaId() bool`

HasMediaId returns a boolean if a field has been set.

### GetMediaType

`func (o *Metric) GetMediaType() string`

GetMediaType returns the MediaType field if non-nil, zero value otherwise.

### GetMediaTypeOk

`func (o *Metric) GetMediaTypeOk() (*string, bool)`

GetMediaTypeOk returns a tuple with the MediaType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaType

`func (o *Metric) SetMediaType(v string)`

SetMediaType sets MediaType field to given value.

### HasMediaType

`func (o *Metric) HasMediaType() bool`

HasMediaType returns a boolean if a field has been set.

### GetNavigationTimestamp

`func (o *Metric) GetNavigationTimestamp() string`

GetNavigationTimestamp returns the NavigationTimestamp field if non-nil, zero value otherwise.

### GetNavigationTimestampOk

`func (o *Metric) GetNavigationTimestampOk() (*string, bool)`

GetNavigationTimestampOk returns a tuple with the NavigationTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNavigationTimestamp

`func (o *Metric) SetNavigationTimestamp(v string)`

SetNavigationTimestamp sets NavigationTimestamp field to given value.

### HasNavigationTimestamp

`func (o *Metric) HasNavigationTimestamp() bool`

HasNavigationTimestamp returns a boolean if a field has been set.

### GetNavigationType

`func (o *Metric) GetNavigationType() string`

GetNavigationType returns the NavigationType field if non-nil, zero value otherwise.

### GetNavigationTypeOk

`func (o *Metric) GetNavigationTypeOk() (*string, bool)`

GetNavigationTypeOk returns a tuple with the NavigationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNavigationType

`func (o *Metric) SetNavigationType(v string)`

SetNavigationType sets NavigationType field to given value.

### HasNavigationType

`func (o *Metric) HasNavigationType() bool`

HasNavigationType returns a boolean if a field has been set.

### GetPlatform

`func (o *Metric) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *Metric) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *Metric) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *Metric) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetPlaybackCompleted

`func (o *Metric) GetPlaybackCompleted() string`

GetPlaybackCompleted returns the PlaybackCompleted field if non-nil, zero value otherwise.

### GetPlaybackCompletedOk

`func (o *Metric) GetPlaybackCompletedOk() (*string, bool)`

GetPlaybackCompletedOk returns a tuple with the PlaybackCompleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaybackCompleted

`func (o *Metric) SetPlaybackCompleted(v string)`

SetPlaybackCompleted sets PlaybackCompleted field to given value.

### HasPlaybackCompleted

`func (o *Metric) HasPlaybackCompleted() bool`

HasPlaybackCompleted returns a boolean if a field has been set.

### GetPlaybackDuration

`func (o *Metric) GetPlaybackDuration() int32`

GetPlaybackDuration returns the PlaybackDuration field if non-nil, zero value otherwise.

### GetPlaybackDurationOk

`func (o *Metric) GetPlaybackDurationOk() (*int32, bool)`

GetPlaybackDurationOk returns a tuple with the PlaybackDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaybackDuration

`func (o *Metric) SetPlaybackDuration(v int32)`

SetPlaybackDuration sets PlaybackDuration field to given value.

### HasPlaybackDuration

`func (o *Metric) HasPlaybackDuration() bool`

HasPlaybackDuration returns a boolean if a field has been set.

### GetPlaybackStarted

`func (o *Metric) GetPlaybackStarted() string`

GetPlaybackStarted returns the PlaybackStarted field if non-nil, zero value otherwise.

### GetPlaybackStartedOk

`func (o *Metric) GetPlaybackStartedOk() (*string, bool)`

GetPlaybackStartedOk returns a tuple with the PlaybackStarted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlaybackStarted

`func (o *Metric) SetPlaybackStarted(v string)`

SetPlaybackStarted sets PlaybackStarted field to given value.

### HasPlaybackStarted

`func (o *Metric) HasPlaybackStarted() bool`

HasPlaybackStarted returns a boolean if a field has been set.

### GetScreenId

`func (o *Metric) GetScreenId() string`

GetScreenId returns the ScreenId field if non-nil, zero value otherwise.

### GetScreenIdOk

`func (o *Metric) GetScreenIdOk() (*string, bool)`

GetScreenIdOk returns a tuple with the ScreenId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScreenId

`func (o *Metric) SetScreenId(v string)`

SetScreenId sets ScreenId field to given value.

### HasScreenId

`func (o *Metric) HasScreenId() bool`

HasScreenId returns a boolean if a field has been set.

### GetScreenType

`func (o *Metric) GetScreenType() string`

GetScreenType returns the ScreenType field if non-nil, zero value otherwise.

### GetScreenTypeOk

`func (o *Metric) GetScreenTypeOk() (*string, bool)`

GetScreenTypeOk returns a tuple with the ScreenType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScreenType

`func (o *Metric) SetScreenType(v string)`

SetScreenType sets ScreenType field to given value.

### HasScreenType

`func (o *Metric) HasScreenType() bool`

HasScreenType returns a boolean if a field has been set.

### GetSessionId

`func (o *Metric) GetSessionId() string`

GetSessionId returns the SessionId field if non-nil, zero value otherwise.

### GetSessionIdOk

`func (o *Metric) GetSessionIdOk() (*string, bool)`

GetSessionIdOk returns a tuple with the SessionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionId

`func (o *Metric) SetSessionId(v string)`

SetSessionId sets SessionId field to given value.

### HasSessionId

`func (o *Metric) HasSessionId() bool`

HasSessionId returns a boolean if a field has been set.

### GetTemplateId

`func (o *Metric) GetTemplateId() string`

GetTemplateId returns the TemplateId field if non-nil, zero value otherwise.

### GetTemplateIdOk

`func (o *Metric) GetTemplateIdOk() (*string, bool)`

GetTemplateIdOk returns a tuple with the TemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateId

`func (o *Metric) SetTemplateId(v string)`

SetTemplateId sets TemplateId field to given value.

### HasTemplateId

`func (o *Metric) HasTemplateId() bool`

HasTemplateId returns a boolean if a field has been set.

### GetTimeSpent

`func (o *Metric) GetTimeSpent() int32`

GetTimeSpent returns the TimeSpent field if non-nil, zero value otherwise.

### GetTimeSpentOk

`func (o *Metric) GetTimeSpentOk() (*int32, bool)`

GetTimeSpentOk returns a tuple with the TimeSpent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeSpent

`func (o *Metric) SetTimeSpent(v int32)`

SetTimeSpent sets TimeSpent field to given value.

### HasTimeSpent

`func (o *Metric) HasTimeSpent() bool`

HasTimeSpent returns a boolean if a field has been set.

### GetTimeToInteract

`func (o *Metric) GetTimeToInteract() int32`

GetTimeToInteract returns the TimeToInteract field if non-nil, zero value otherwise.

### GetTimeToInteractOk

`func (o *Metric) GetTimeToInteractOk() (*int32, bool)`

GetTimeToInteractOk returns a tuple with the TimeToInteract field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeToInteract

`func (o *Metric) SetTimeToInteract(v int32)`

SetTimeToInteract sets TimeToInteract field to given value.

### HasTimeToInteract

`func (o *Metric) HasTimeToInteract() bool`

HasTimeToInteract returns a boolean if a field has been set.

### GetToScreenId

`func (o *Metric) GetToScreenId() string`

GetToScreenId returns the ToScreenId field if non-nil, zero value otherwise.

### GetToScreenIdOk

`func (o *Metric) GetToScreenIdOk() (*string, bool)`

GetToScreenIdOk returns a tuple with the ToScreenId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToScreenId

`func (o *Metric) SetToScreenId(v string)`

SetToScreenId sets ToScreenId field to given value.

### HasToScreenId

`func (o *Metric) HasToScreenId() bool`

HasToScreenId returns a boolean if a field has been set.

### GetUserId

`func (o *Metric) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *Metric) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *Metric) SetUserId(v string)`

SetUserId sets UserId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


