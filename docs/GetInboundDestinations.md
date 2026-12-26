# GetInboundDestinations

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]InboundDestination**](InboundDestination.md) |  | 
**TotalCount** | **int32** |  | 
**Paging** | Pointer to [**Paging**](Paging.md) |  | [optional] 

## Methods

### NewGetInboundDestinations

`func NewGetInboundDestinations(data []InboundDestination, totalCount int32, ) *GetInboundDestinations`

NewGetInboundDestinations instantiates a new GetInboundDestinations object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetInboundDestinationsWithDefaults

`func NewGetInboundDestinationsWithDefaults() *GetInboundDestinations`

NewGetInboundDestinationsWithDefaults instantiates a new GetInboundDestinations object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *GetInboundDestinations) GetData() []InboundDestination`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GetInboundDestinations) GetDataOk() (*[]InboundDestination, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GetInboundDestinations) SetData(v []InboundDestination)`

SetData sets Data field to given value.


### GetTotalCount

`func (o *GetInboundDestinations) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *GetInboundDestinations) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *GetInboundDestinations) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.


### GetPaging

`func (o *GetInboundDestinations) GetPaging() Paging`

GetPaging returns the Paging field if non-nil, zero value otherwise.

### GetPagingOk

`func (o *GetInboundDestinations) GetPagingOk() (*Paging, bool)`

GetPagingOk returns a tuple with the Paging field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaging

`func (o *GetInboundDestinations) SetPaging(v Paging)`

SetPaging sets Paging field to given value.

### HasPaging

`func (o *GetInboundDestinations) HasPaging() bool`

HasPaging returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


