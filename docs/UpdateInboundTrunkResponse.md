# UpdateInboundTrunkResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**NumbersUpdated** | Pointer to **int32** |  | [optional] 
**Data** | Pointer to [**InboundTrunk**](InboundTrunk.md) |  | [optional] 

## Methods

### NewUpdateInboundTrunkResponse

`func NewUpdateInboundTrunkResponse() *UpdateInboundTrunkResponse`

NewUpdateInboundTrunkResponse instantiates a new UpdateInboundTrunkResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateInboundTrunkResponseWithDefaults

`func NewUpdateInboundTrunkResponseWithDefaults() *UpdateInboundTrunkResponse`

NewUpdateInboundTrunkResponseWithDefaults instantiates a new UpdateInboundTrunkResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *UpdateInboundTrunkResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *UpdateInboundTrunkResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *UpdateInboundTrunkResponse) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *UpdateInboundTrunkResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessage

`func (o *UpdateInboundTrunkResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *UpdateInboundTrunkResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *UpdateInboundTrunkResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *UpdateInboundTrunkResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetNumbersUpdated

`func (o *UpdateInboundTrunkResponse) GetNumbersUpdated() int32`

GetNumbersUpdated returns the NumbersUpdated field if non-nil, zero value otherwise.

### GetNumbersUpdatedOk

`func (o *UpdateInboundTrunkResponse) GetNumbersUpdatedOk() (*int32, bool)`

GetNumbersUpdatedOk returns a tuple with the NumbersUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumbersUpdated

`func (o *UpdateInboundTrunkResponse) SetNumbersUpdated(v int32)`

SetNumbersUpdated sets NumbersUpdated field to given value.

### HasNumbersUpdated

`func (o *UpdateInboundTrunkResponse) HasNumbersUpdated() bool`

HasNumbersUpdated returns a boolean if a field has been set.

### GetData

`func (o *UpdateInboundTrunkResponse) GetData() InboundTrunk`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UpdateInboundTrunkResponse) GetDataOk() (*InboundTrunk, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UpdateInboundTrunkResponse) SetData(v InboundTrunk)`

SetData sets Data field to given value.

### HasData

`func (o *UpdateInboundTrunkResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


