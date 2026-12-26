# UpdateInboundTrunkRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Label** | Pointer to **string** | 2 to 40 letters, numbers, spaces, _ . or -; unique in your account. | [optional] 
**Destinations** | Pointer to **[]string** | 1 to 5 IPv4 addresses, each as \&quot;ip\&quot; or \&quot;ip:port\&quot; (5060 when no port is given). Calls are shared equally. Also accepted: one comma separated text, or objects with &#x60;ip&#x60; and &#x60;port&#x60;. | [optional] 
**Transport** | Pointer to **string** |  | [optional] 
**Strip** | Pointer to **int32** |  | [optional] 
**Prefix** | Pointer to **string** |  | [optional] 
**Suffix** | Pointer to **string** |  | [optional] 

## Methods

### NewUpdateInboundTrunkRequest

`func NewUpdateInboundTrunkRequest() *UpdateInboundTrunkRequest`

NewUpdateInboundTrunkRequest instantiates a new UpdateInboundTrunkRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateInboundTrunkRequestWithDefaults

`func NewUpdateInboundTrunkRequestWithDefaults() *UpdateInboundTrunkRequest`

NewUpdateInboundTrunkRequestWithDefaults instantiates a new UpdateInboundTrunkRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabel

`func (o *UpdateInboundTrunkRequest) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *UpdateInboundTrunkRequest) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *UpdateInboundTrunkRequest) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *UpdateInboundTrunkRequest) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetDestinations

`func (o *UpdateInboundTrunkRequest) GetDestinations() []string`

GetDestinations returns the Destinations field if non-nil, zero value otherwise.

### GetDestinationsOk

`func (o *UpdateInboundTrunkRequest) GetDestinationsOk() (*[]string, bool)`

GetDestinationsOk returns a tuple with the Destinations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinations

`func (o *UpdateInboundTrunkRequest) SetDestinations(v []string)`

SetDestinations sets Destinations field to given value.

### HasDestinations

`func (o *UpdateInboundTrunkRequest) HasDestinations() bool`

HasDestinations returns a boolean if a field has been set.

### GetTransport

`func (o *UpdateInboundTrunkRequest) GetTransport() string`

GetTransport returns the Transport field if non-nil, zero value otherwise.

### GetTransportOk

`func (o *UpdateInboundTrunkRequest) GetTransportOk() (*string, bool)`

GetTransportOk returns a tuple with the Transport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransport

`func (o *UpdateInboundTrunkRequest) SetTransport(v string)`

SetTransport sets Transport field to given value.

### HasTransport

`func (o *UpdateInboundTrunkRequest) HasTransport() bool`

HasTransport returns a boolean if a field has been set.

### GetStrip

`func (o *UpdateInboundTrunkRequest) GetStrip() int32`

GetStrip returns the Strip field if non-nil, zero value otherwise.

### GetStripOk

`func (o *UpdateInboundTrunkRequest) GetStripOk() (*int32, bool)`

GetStripOk returns a tuple with the Strip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrip

`func (o *UpdateInboundTrunkRequest) SetStrip(v int32)`

SetStrip sets Strip field to given value.

### HasStrip

`func (o *UpdateInboundTrunkRequest) HasStrip() bool`

HasStrip returns a boolean if a field has been set.

### GetPrefix

`func (o *UpdateInboundTrunkRequest) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *UpdateInboundTrunkRequest) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *UpdateInboundTrunkRequest) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *UpdateInboundTrunkRequest) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.

### GetSuffix

`func (o *UpdateInboundTrunkRequest) GetSuffix() string`

GetSuffix returns the Suffix field if non-nil, zero value otherwise.

### GetSuffixOk

`func (o *UpdateInboundTrunkRequest) GetSuffixOk() (*string, bool)`

GetSuffixOk returns a tuple with the Suffix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuffix

`func (o *UpdateInboundTrunkRequest) SetSuffix(v string)`

SetSuffix sets Suffix field to given value.

### HasSuffix

`func (o *UpdateInboundTrunkRequest) HasSuffix() bool`

HasSuffix returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


