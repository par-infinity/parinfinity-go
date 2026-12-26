# SmsSendResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**OriginationMessageId** | Pointer to [**SmsSendResponseOriginationMessageId**](SmsSendResponseOriginationMessageId.md) |  | [optional] 
**Otp** | Pointer to **string** | Only when the message had &#x60;#OTP4#&#x60; or &#x60;#OTP6#&#x60;: the code that was sent. | [optional] 

## Methods

### NewSmsSendResponse

`func NewSmsSendResponse() *SmsSendResponse`

NewSmsSendResponse instantiates a new SmsSendResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSmsSendResponseWithDefaults

`func NewSmsSendResponseWithDefaults() *SmsSendResponse`

NewSmsSendResponseWithDefaults instantiates a new SmsSendResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *SmsSendResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SmsSendResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SmsSendResponse) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SmsSendResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessage

`func (o *SmsSendResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SmsSendResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SmsSendResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SmsSendResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetOriginationMessageId

`func (o *SmsSendResponse) GetOriginationMessageId() SmsSendResponseOriginationMessageId`

GetOriginationMessageId returns the OriginationMessageId field if non-nil, zero value otherwise.

### GetOriginationMessageIdOk

`func (o *SmsSendResponse) GetOriginationMessageIdOk() (*SmsSendResponseOriginationMessageId, bool)`

GetOriginationMessageIdOk returns a tuple with the OriginationMessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginationMessageId

`func (o *SmsSendResponse) SetOriginationMessageId(v SmsSendResponseOriginationMessageId)`

SetOriginationMessageId sets OriginationMessageId field to given value.

### HasOriginationMessageId

`func (o *SmsSendResponse) HasOriginationMessageId() bool`

HasOriginationMessageId returns a boolean if a field has been set.

### GetOtp

`func (o *SmsSendResponse) GetOtp() string`

GetOtp returns the Otp field if non-nil, zero value otherwise.

### GetOtpOk

`func (o *SmsSendResponse) GetOtpOk() (*string, bool)`

GetOtpOk returns a tuple with the Otp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtp

`func (o *SmsSendResponse) SetOtp(v string)`

SetOtp sets Otp field to given value.

### HasOtp

`func (o *SmsSendResponse) HasOtp() bool`

HasOtp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


