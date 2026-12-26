# SendWhatsappMessageResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | **string** |  | 
**WaId** | **string** | WhatsApp message ID; &#x60;-&#x60; when &#x60;status&#x60; is &#x60;failed&#x60;. | 
**Id** | **string** | Our message ID. | 

## Methods

### NewSendWhatsappMessageResponse

`func NewSendWhatsappMessageResponse(status string, waId string, id string, ) *SendWhatsappMessageResponse`

NewSendWhatsappMessageResponse instantiates a new SendWhatsappMessageResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendWhatsappMessageResponseWithDefaults

`func NewSendWhatsappMessageResponseWithDefaults() *SendWhatsappMessageResponse`

NewSendWhatsappMessageResponseWithDefaults instantiates a new SendWhatsappMessageResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *SendWhatsappMessageResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SendWhatsappMessageResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SendWhatsappMessageResponse) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetWaId

`func (o *SendWhatsappMessageResponse) GetWaId() string`

GetWaId returns the WaId field if non-nil, zero value otherwise.

### GetWaIdOk

`func (o *SendWhatsappMessageResponse) GetWaIdOk() (*string, bool)`

GetWaIdOk returns a tuple with the WaId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaId

`func (o *SendWhatsappMessageResponse) SetWaId(v string)`

SetWaId sets WaId field to given value.


### GetId

`func (o *SendWhatsappMessageResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SendWhatsappMessageResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SendWhatsappMessageResponse) SetId(v string)`

SetId sets Id field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


