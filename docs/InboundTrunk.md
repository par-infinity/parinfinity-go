# InboundTrunk

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TrunkId** | Pointer to **string** |  | [optional] 
**Label** | Pointer to **string** |  | [optional] 
**Destinations** | Pointer to [**[]InboundTrunkDestination**](InboundTrunkDestination.md) |  | [optional] 
**Transport** | Pointer to **string** |  | [optional] 
**Strip** | Pointer to **int32** | Leading digits removed from the called number (0-10). | [optional] 
**Prefix** | Pointer to **string** | Digits added before the called number (up to 10 of 0-9 + | [optional] 
**Suffix** | Pointer to **string** | Digits added after the called number. | [optional] 
**RewriteApplied** | Pointer to **bool** | false while the transport / strip / prefix / suffix are saved but not yet applied by our switch (calls then go over UDP with the number unchanged). | [optional] 
**Numbers** | Pointer to **int32** | Numbers forwarding to this trunk. | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewInboundTrunk

`func NewInboundTrunk() *InboundTrunk`

NewInboundTrunk instantiates a new InboundTrunk object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInboundTrunkWithDefaults

`func NewInboundTrunkWithDefaults() *InboundTrunk`

NewInboundTrunkWithDefaults instantiates a new InboundTrunk object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTrunkId

`func (o *InboundTrunk) GetTrunkId() string`

GetTrunkId returns the TrunkId field if non-nil, zero value otherwise.

### GetTrunkIdOk

`func (o *InboundTrunk) GetTrunkIdOk() (*string, bool)`

GetTrunkIdOk returns a tuple with the TrunkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrunkId

`func (o *InboundTrunk) SetTrunkId(v string)`

SetTrunkId sets TrunkId field to given value.

### HasTrunkId

`func (o *InboundTrunk) HasTrunkId() bool`

HasTrunkId returns a boolean if a field has been set.

### GetLabel

`func (o *InboundTrunk) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *InboundTrunk) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *InboundTrunk) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *InboundTrunk) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetDestinations

`func (o *InboundTrunk) GetDestinations() []InboundTrunkDestination`

GetDestinations returns the Destinations field if non-nil, zero value otherwise.

### GetDestinationsOk

`func (o *InboundTrunk) GetDestinationsOk() (*[]InboundTrunkDestination, bool)`

GetDestinationsOk returns a tuple with the Destinations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinations

`func (o *InboundTrunk) SetDestinations(v []InboundTrunkDestination)`

SetDestinations sets Destinations field to given value.

### HasDestinations

`func (o *InboundTrunk) HasDestinations() bool`

HasDestinations returns a boolean if a field has been set.

### GetTransport

`func (o *InboundTrunk) GetTransport() string`

GetTransport returns the Transport field if non-nil, zero value otherwise.

### GetTransportOk

`func (o *InboundTrunk) GetTransportOk() (*string, bool)`

GetTransportOk returns a tuple with the Transport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransport

`func (o *InboundTrunk) SetTransport(v string)`

SetTransport sets Transport field to given value.

### HasTransport

`func (o *InboundTrunk) HasTransport() bool`

HasTransport returns a boolean if a field has been set.

### GetStrip

`func (o *InboundTrunk) GetStrip() int32`

GetStrip returns the Strip field if non-nil, zero value otherwise.

### GetStripOk

`func (o *InboundTrunk) GetStripOk() (*int32, bool)`

GetStripOk returns a tuple with the Strip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrip

`func (o *InboundTrunk) SetStrip(v int32)`

SetStrip sets Strip field to given value.

### HasStrip

`func (o *InboundTrunk) HasStrip() bool`

HasStrip returns a boolean if a field has been set.

### GetPrefix

`func (o *InboundTrunk) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *InboundTrunk) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *InboundTrunk) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *InboundTrunk) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.

### GetSuffix

`func (o *InboundTrunk) GetSuffix() string`

GetSuffix returns the Suffix field if non-nil, zero value otherwise.

### GetSuffixOk

`func (o *InboundTrunk) GetSuffixOk() (*string, bool)`

GetSuffixOk returns a tuple with the Suffix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuffix

`func (o *InboundTrunk) SetSuffix(v string)`

SetSuffix sets Suffix field to given value.

### HasSuffix

`func (o *InboundTrunk) HasSuffix() bool`

HasSuffix returns a boolean if a field has been set.

### GetRewriteApplied

`func (o *InboundTrunk) GetRewriteApplied() bool`

GetRewriteApplied returns the RewriteApplied field if non-nil, zero value otherwise.

### GetRewriteAppliedOk

`func (o *InboundTrunk) GetRewriteAppliedOk() (*bool, bool)`

GetRewriteAppliedOk returns a tuple with the RewriteApplied field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRewriteApplied

`func (o *InboundTrunk) SetRewriteApplied(v bool)`

SetRewriteApplied sets RewriteApplied field to given value.

### HasRewriteApplied

`func (o *InboundTrunk) HasRewriteApplied() bool`

HasRewriteApplied returns a boolean if a field has been set.

### GetNumbers

`func (o *InboundTrunk) GetNumbers() int32`

GetNumbers returns the Numbers field if non-nil, zero value otherwise.

### GetNumbersOk

`func (o *InboundTrunk) GetNumbersOk() (*int32, bool)`

GetNumbersOk returns a tuple with the Numbers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumbers

`func (o *InboundTrunk) SetNumbers(v int32)`

SetNumbers sets Numbers field to given value.

### HasNumbers

`func (o *InboundTrunk) HasNumbers() bool`

HasNumbers returns a boolean if a field has been set.

### GetCreatedAt

`func (o *InboundTrunk) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *InboundTrunk) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *InboundTrunk) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *InboundTrunk) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *InboundTrunk) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *InboundTrunk) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *InboundTrunk) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *InboundTrunk) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


