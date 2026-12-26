# AIErrorResponseError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | [**AIErrorResponseErrorCode**](AIErrorResponseErrorCode.md) |  | 
**Message** | **string** |  | 
**Reason** | Pointer to **string** | Only for errors of the API key, allowed IPs and rate limit. | [optional] 

## Methods

### NewAIErrorResponseError

`func NewAIErrorResponseError(code AIErrorResponseErrorCode, message string, ) *AIErrorResponseError`

NewAIErrorResponseError instantiates a new AIErrorResponseError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIErrorResponseErrorWithDefaults

`func NewAIErrorResponseErrorWithDefaults() *AIErrorResponseError`

NewAIErrorResponseErrorWithDefaults instantiates a new AIErrorResponseError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *AIErrorResponseError) GetCode() AIErrorResponseErrorCode`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *AIErrorResponseError) GetCodeOk() (*AIErrorResponseErrorCode, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *AIErrorResponseError) SetCode(v AIErrorResponseErrorCode)`

SetCode sets Code field to given value.


### GetMessage

`func (o *AIErrorResponseError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *AIErrorResponseError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *AIErrorResponseError) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetReason

`func (o *AIErrorResponseError) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *AIErrorResponseError) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *AIErrorResponseError) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *AIErrorResponseError) HasReason() bool`

HasReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


