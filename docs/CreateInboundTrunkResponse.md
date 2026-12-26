# CreateInboundTrunkResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Data** | Pointer to [**InboundTrunk**](InboundTrunk.md) |  | [optional] 

## Methods

### NewCreateInboundTrunkResponse

`func NewCreateInboundTrunkResponse() *CreateInboundTrunkResponse`

NewCreateInboundTrunkResponse instantiates a new CreateInboundTrunkResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateInboundTrunkResponseWithDefaults

`func NewCreateInboundTrunkResponseWithDefaults() *CreateInboundTrunkResponse`

NewCreateInboundTrunkResponseWithDefaults instantiates a new CreateInboundTrunkResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *CreateInboundTrunkResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CreateInboundTrunkResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CreateInboundTrunkResponse) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CreateInboundTrunkResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetMessage

`func (o *CreateInboundTrunkResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *CreateInboundTrunkResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *CreateInboundTrunkResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *CreateInboundTrunkResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetData

`func (o *CreateInboundTrunkResponse) GetData() InboundTrunk`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CreateInboundTrunkResponse) GetDataOk() (*InboundTrunk, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CreateInboundTrunkResponse) SetData(v InboundTrunk)`

SetData sets Data field to given value.

### HasData

`func (o *CreateInboundTrunkResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


