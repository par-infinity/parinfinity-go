# SmsSendResponseBatch

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**BatchId** | Pointer to **string** | Identifies this batch in its delivery reports (sms_status events) | [optional] 

## Methods

### NewSmsSendResponseBatch

`func NewSmsSendResponseBatch() *SmsSendResponseBatch`

NewSmsSendResponseBatch instantiates a new SmsSendResponseBatch object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSmsSendResponseBatchWithDefaults

`func NewSmsSendResponseBatchWithDefaults() *SmsSendResponseBatch`

NewSmsSendResponseBatchWithDefaults instantiates a new SmsSendResponseBatch object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *SmsSendResponseBatch) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SmsSendResponseBatch) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SmsSendResponseBatch) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SmsSendResponseBatch) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessage

`func (o *SmsSendResponseBatch) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SmsSendResponseBatch) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SmsSendResponseBatch) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SmsSendResponseBatch) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetBatchId

`func (o *SmsSendResponseBatch) GetBatchId() string`

GetBatchId returns the BatchId field if non-nil, zero value otherwise.

### GetBatchIdOk

`func (o *SmsSendResponseBatch) GetBatchIdOk() (*string, bool)`

GetBatchIdOk returns a tuple with the BatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchId

`func (o *SmsSendResponseBatch) SetBatchId(v string)`

SetBatchId sets BatchId field to given value.

### HasBatchId

`func (o *SmsSendResponseBatch) HasBatchId() bool`

HasBatchId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


