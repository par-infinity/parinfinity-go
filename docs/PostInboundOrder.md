# PostInboundOrder

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OrderId** | **string** |  | 
**Status** | **string** |  | 
**TotalAmount** | **float32** |  | 

## Methods

### NewPostInboundOrder

`func NewPostInboundOrder(orderId string, status string, totalAmount float32, ) *PostInboundOrder`

NewPostInboundOrder instantiates a new PostInboundOrder object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostInboundOrderWithDefaults

`func NewPostInboundOrderWithDefaults() *PostInboundOrder`

NewPostInboundOrderWithDefaults instantiates a new PostInboundOrder object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrderId

`func (o *PostInboundOrder) GetOrderId() string`

GetOrderId returns the OrderId field if non-nil, zero value otherwise.

### GetOrderIdOk

`func (o *PostInboundOrder) GetOrderIdOk() (*string, bool)`

GetOrderIdOk returns a tuple with the OrderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderId

`func (o *PostInboundOrder) SetOrderId(v string)`

SetOrderId sets OrderId field to given value.


### GetStatus

`func (o *PostInboundOrder) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PostInboundOrder) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PostInboundOrder) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetTotalAmount

`func (o *PostInboundOrder) GetTotalAmount() float32`

GetTotalAmount returns the TotalAmount field if non-nil, zero value otherwise.

### GetTotalAmountOk

`func (o *PostInboundOrder) GetTotalAmountOk() (*float32, bool)`

GetTotalAmountOk returns a tuple with the TotalAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAmount

`func (o *PostInboundOrder) SetTotalAmount(v float32)`

SetTotalAmount sets TotalAmount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


