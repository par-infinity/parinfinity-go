# ListInboundTrunksResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TotalCount** | Pointer to **int32** |  | [optional] 
**Data** | Pointer to [**[]InboundTrunk**](InboundTrunk.md) |  | [optional] 

## Methods

### NewListInboundTrunksResponse

`func NewListInboundTrunksResponse() *ListInboundTrunksResponse`

NewListInboundTrunksResponse instantiates a new ListInboundTrunksResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListInboundTrunksResponseWithDefaults

`func NewListInboundTrunksResponseWithDefaults() *ListInboundTrunksResponse`

NewListInboundTrunksResponseWithDefaults instantiates a new ListInboundTrunksResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotalCount

`func (o *ListInboundTrunksResponse) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ListInboundTrunksResponse) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ListInboundTrunksResponse) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *ListInboundTrunksResponse) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.

### GetData

`func (o *ListInboundTrunksResponse) GetData() []InboundTrunk`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListInboundTrunksResponse) GetDataOk() (*[]InboundTrunk, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListInboundTrunksResponse) SetData(v []InboundTrunk)`

SetData sets Data field to given value.

### HasData

`func (o *ListInboundTrunksResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


