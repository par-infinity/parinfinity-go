# GetInboundOrders

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]NumberOrder**](NumberOrder.md) |  | 
**TotalCount** | **int32** |  | 
**Paging** | Pointer to [**Paging**](Paging.md) |  | [optional] 

## Methods

### NewGetInboundOrders

`func NewGetInboundOrders(data []NumberOrder, totalCount int32, ) *GetInboundOrders`

NewGetInboundOrders instantiates a new GetInboundOrders object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetInboundOrdersWithDefaults

`func NewGetInboundOrdersWithDefaults() *GetInboundOrders`

NewGetInboundOrdersWithDefaults instantiates a new GetInboundOrders object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *GetInboundOrders) GetData() []NumberOrder`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GetInboundOrders) GetDataOk() (*[]NumberOrder, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GetInboundOrders) SetData(v []NumberOrder)`

SetData sets Data field to given value.


### GetTotalCount

`func (o *GetInboundOrders) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *GetInboundOrders) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *GetInboundOrders) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.


### GetPaging

`func (o *GetInboundOrders) GetPaging() Paging`

GetPaging returns the Paging field if non-nil, zero value otherwise.

### GetPagingOk

`func (o *GetInboundOrders) GetPagingOk() (*Paging, bool)`

GetPagingOk returns a tuple with the Paging field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaging

`func (o *GetInboundOrders) SetPaging(v Paging)`

SetPaging sets Paging field to given value.

### HasPaging

`func (o *GetInboundOrders) HasPaging() bool`

HasPaging returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


