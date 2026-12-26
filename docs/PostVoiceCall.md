# PostVoiceCall

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | **string** |  | 
**Message** | **string** |  | 
**OriginateCallId** | **string** | ID of this call request. The same value is sent as &#x60;originate_call_id&#x60; in the call&#39;s &#x60;call_notification&#x60; webhooks, and it can be used to download the call&#39;s recording with &#x60;GET /call/recording/{call_id}&#x60;.  | 

## Methods

### NewPostVoiceCall

`func NewPostVoiceCall(status string, message string, originateCallId string, ) *PostVoiceCall`

NewPostVoiceCall instantiates a new PostVoiceCall object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostVoiceCallWithDefaults

`func NewPostVoiceCallWithDefaults() *PostVoiceCall`

NewPostVoiceCallWithDefaults instantiates a new PostVoiceCall object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *PostVoiceCall) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PostVoiceCall) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PostVoiceCall) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetMessage

`func (o *PostVoiceCall) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *PostVoiceCall) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *PostVoiceCall) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetOriginateCallId

`func (o *PostVoiceCall) GetOriginateCallId() string`

GetOriginateCallId returns the OriginateCallId field if non-nil, zero value otherwise.

### GetOriginateCallIdOk

`func (o *PostVoiceCall) GetOriginateCallIdOk() (*string, bool)`

GetOriginateCallIdOk returns a tuple with the OriginateCallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginateCallId

`func (o *PostVoiceCall) SetOriginateCallId(v string)`

SetOriginateCallId sets OriginateCallId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


