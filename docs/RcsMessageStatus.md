# RcsMessageStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**From** | Pointer to **string** |  | [optional] 
**To** | Pointer to **string** |  | [optional] 
**MessageType** | Pointer to **string** |  | [optional] 
**TrafficType** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**Error** | Pointer to **string** |  | [optional] 
**ErrorCode** | Pointer to **string** |  | [optional] 
**SentAt** | Pointer to **string** |  | [optional] 
**DeliveredAt** | Pointer to **string** | Empty until it is delivered | [optional] 
**ReadAt** | Pointer to **string** | Empty until it is read | [optional] 

## Methods

### NewRcsMessageStatus

`func NewRcsMessageStatus() *RcsMessageStatus`

NewRcsMessageStatus instantiates a new RcsMessageStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRcsMessageStatusWithDefaults

`func NewRcsMessageStatusWithDefaults() *RcsMessageStatus`

NewRcsMessageStatusWithDefaults instantiates a new RcsMessageStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RcsMessageStatus) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RcsMessageStatus) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RcsMessageStatus) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RcsMessageStatus) HasId() bool`

HasId returns a boolean if a field has been set.

### GetFrom

`func (o *RcsMessageStatus) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *RcsMessageStatus) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *RcsMessageStatus) SetFrom(v string)`

SetFrom sets From field to given value.

### HasFrom

`func (o *RcsMessageStatus) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetTo

`func (o *RcsMessageStatus) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *RcsMessageStatus) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *RcsMessageStatus) SetTo(v string)`

SetTo sets To field to given value.

### HasTo

`func (o *RcsMessageStatus) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetMessageType

`func (o *RcsMessageStatus) GetMessageType() string`

GetMessageType returns the MessageType field if non-nil, zero value otherwise.

### GetMessageTypeOk

`func (o *RcsMessageStatus) GetMessageTypeOk() (*string, bool)`

GetMessageTypeOk returns a tuple with the MessageType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageType

`func (o *RcsMessageStatus) SetMessageType(v string)`

SetMessageType sets MessageType field to given value.

### HasMessageType

`func (o *RcsMessageStatus) HasMessageType() bool`

HasMessageType returns a boolean if a field has been set.

### GetTrafficType

`func (o *RcsMessageStatus) GetTrafficType() string`

GetTrafficType returns the TrafficType field if non-nil, zero value otherwise.

### GetTrafficTypeOk

`func (o *RcsMessageStatus) GetTrafficTypeOk() (*string, bool)`

GetTrafficTypeOk returns a tuple with the TrafficType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrafficType

`func (o *RcsMessageStatus) SetTrafficType(v string)`

SetTrafficType sets TrafficType field to given value.

### HasTrafficType

`func (o *RcsMessageStatus) HasTrafficType() bool`

HasTrafficType returns a boolean if a field has been set.

### GetStatus

`func (o *RcsMessageStatus) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RcsMessageStatus) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RcsMessageStatus) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RcsMessageStatus) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetError

`func (o *RcsMessageStatus) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *RcsMessageStatus) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *RcsMessageStatus) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *RcsMessageStatus) HasError() bool`

HasError returns a boolean if a field has been set.

### GetErrorCode

`func (o *RcsMessageStatus) GetErrorCode() string`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *RcsMessageStatus) GetErrorCodeOk() (*string, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *RcsMessageStatus) SetErrorCode(v string)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *RcsMessageStatus) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetSentAt

`func (o *RcsMessageStatus) GetSentAt() string`

GetSentAt returns the SentAt field if non-nil, zero value otherwise.

### GetSentAtOk

`func (o *RcsMessageStatus) GetSentAtOk() (*string, bool)`

GetSentAtOk returns a tuple with the SentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentAt

`func (o *RcsMessageStatus) SetSentAt(v string)`

SetSentAt sets SentAt field to given value.

### HasSentAt

`func (o *RcsMessageStatus) HasSentAt() bool`

HasSentAt returns a boolean if a field has been set.

### GetDeliveredAt

`func (o *RcsMessageStatus) GetDeliveredAt() string`

GetDeliveredAt returns the DeliveredAt field if non-nil, zero value otherwise.

### GetDeliveredAtOk

`func (o *RcsMessageStatus) GetDeliveredAtOk() (*string, bool)`

GetDeliveredAtOk returns a tuple with the DeliveredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveredAt

`func (o *RcsMessageStatus) SetDeliveredAt(v string)`

SetDeliveredAt sets DeliveredAt field to given value.

### HasDeliveredAt

`func (o *RcsMessageStatus) HasDeliveredAt() bool`

HasDeliveredAt returns a boolean if a field has been set.

### GetReadAt

`func (o *RcsMessageStatus) GetReadAt() string`

GetReadAt returns the ReadAt field if non-nil, zero value otherwise.

### GetReadAtOk

`func (o *RcsMessageStatus) GetReadAtOk() (*string, bool)`

GetReadAtOk returns a tuple with the ReadAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadAt

`func (o *RcsMessageStatus) SetReadAt(v string)`

SetReadAt sets ReadAt field to given value.

### HasReadAt

`func (o *RcsMessageStatus) HasReadAt() bool`

HasReadAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


