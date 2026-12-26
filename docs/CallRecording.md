# CallRecording

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CallId** | Pointer to **string** |  | [optional] 
**OriginateCallId** | Pointer to **string** |  | [optional] 
**SwitchCallId** | Pointer to **string** |  | [optional] 
**StartTime** | Pointer to **time.Time** |  | [optional] 
**EndTime** | Pointer to **time.Time** |  | [optional] 
**Duration** | Pointer to **float32** |  | [optional] 
**Caller** | Pointer to **string** |  | [optional] 
**Callee** | Pointer to **string** |  | [optional] 
**Extension** | Pointer to **string** |  | [optional] 
**Direction** | Pointer to **string** |  | [optional] 
**RecordingPath** | Pointer to **string** |  | [optional] 

## Methods

### NewCallRecording

`func NewCallRecording() *CallRecording`

NewCallRecording instantiates a new CallRecording object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCallRecordingWithDefaults

`func NewCallRecordingWithDefaults() *CallRecording`

NewCallRecordingWithDefaults instantiates a new CallRecording object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCallId

`func (o *CallRecording) GetCallId() string`

GetCallId returns the CallId field if non-nil, zero value otherwise.

### GetCallIdOk

`func (o *CallRecording) GetCallIdOk() (*string, bool)`

GetCallIdOk returns a tuple with the CallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallId

`func (o *CallRecording) SetCallId(v string)`

SetCallId sets CallId field to given value.

### HasCallId

`func (o *CallRecording) HasCallId() bool`

HasCallId returns a boolean if a field has been set.

### GetOriginateCallId

`func (o *CallRecording) GetOriginateCallId() string`

GetOriginateCallId returns the OriginateCallId field if non-nil, zero value otherwise.

### GetOriginateCallIdOk

`func (o *CallRecording) GetOriginateCallIdOk() (*string, bool)`

GetOriginateCallIdOk returns a tuple with the OriginateCallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginateCallId

`func (o *CallRecording) SetOriginateCallId(v string)`

SetOriginateCallId sets OriginateCallId field to given value.

### HasOriginateCallId

`func (o *CallRecording) HasOriginateCallId() bool`

HasOriginateCallId returns a boolean if a field has been set.

### GetSwitchCallId

`func (o *CallRecording) GetSwitchCallId() string`

GetSwitchCallId returns the SwitchCallId field if non-nil, zero value otherwise.

### GetSwitchCallIdOk

`func (o *CallRecording) GetSwitchCallIdOk() (*string, bool)`

GetSwitchCallIdOk returns a tuple with the SwitchCallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSwitchCallId

`func (o *CallRecording) SetSwitchCallId(v string)`

SetSwitchCallId sets SwitchCallId field to given value.

### HasSwitchCallId

`func (o *CallRecording) HasSwitchCallId() bool`

HasSwitchCallId returns a boolean if a field has been set.

### GetStartTime

`func (o *CallRecording) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *CallRecording) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *CallRecording) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *CallRecording) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetEndTime

`func (o *CallRecording) GetEndTime() time.Time`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *CallRecording) GetEndTimeOk() (*time.Time, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *CallRecording) SetEndTime(v time.Time)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *CallRecording) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetDuration

`func (o *CallRecording) GetDuration() float32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *CallRecording) GetDurationOk() (*float32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *CallRecording) SetDuration(v float32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *CallRecording) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetCaller

`func (o *CallRecording) GetCaller() string`

GetCaller returns the Caller field if non-nil, zero value otherwise.

### GetCallerOk

`func (o *CallRecording) GetCallerOk() (*string, bool)`

GetCallerOk returns a tuple with the Caller field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaller

`func (o *CallRecording) SetCaller(v string)`

SetCaller sets Caller field to given value.

### HasCaller

`func (o *CallRecording) HasCaller() bool`

HasCaller returns a boolean if a field has been set.

### GetCallee

`func (o *CallRecording) GetCallee() string`

GetCallee returns the Callee field if non-nil, zero value otherwise.

### GetCalleeOk

`func (o *CallRecording) GetCalleeOk() (*string, bool)`

GetCalleeOk returns a tuple with the Callee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallee

`func (o *CallRecording) SetCallee(v string)`

SetCallee sets Callee field to given value.

### HasCallee

`func (o *CallRecording) HasCallee() bool`

HasCallee returns a boolean if a field has been set.

### GetExtension

`func (o *CallRecording) GetExtension() string`

GetExtension returns the Extension field if non-nil, zero value otherwise.

### GetExtensionOk

`func (o *CallRecording) GetExtensionOk() (*string, bool)`

GetExtensionOk returns a tuple with the Extension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtension

`func (o *CallRecording) SetExtension(v string)`

SetExtension sets Extension field to given value.

### HasExtension

`func (o *CallRecording) HasExtension() bool`

HasExtension returns a boolean if a field has been set.

### GetDirection

`func (o *CallRecording) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *CallRecording) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *CallRecording) SetDirection(v string)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *CallRecording) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetRecordingPath

`func (o *CallRecording) GetRecordingPath() string`

GetRecordingPath returns the RecordingPath field if non-nil, zero value otherwise.

### GetRecordingPathOk

`func (o *CallRecording) GetRecordingPathOk() (*string, bool)`

GetRecordingPathOk returns a tuple with the RecordingPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordingPath

`func (o *CallRecording) SetRecordingPath(v string)`

SetRecordingPath sets RecordingPath field to given value.

### HasRecordingPath

`func (o *CallRecording) HasRecordingPath() bool`

HasRecordingPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


