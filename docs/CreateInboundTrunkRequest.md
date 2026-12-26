# CreateInboundTrunkRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Label** | **string** | 2 to 40 letters, numbers, spaces, _ . or -; unique in your account. | 
**Destinations** | **[]string** | 1 to 5 IPv4 addresses, each as \&quot;ip\&quot; or \&quot;ip:port\&quot; (5060 when no port is given). Calls are shared equally. Also accepted: one comma separated text, or objects with &#x60;ip&#x60; and &#x60;port&#x60;. | 
**Transport** | Pointer to **string** |  | [optional] [default to "udp"]
**Strip** | Pointer to **int32** |  | [optional] [default to 0]
**Prefix** | Pointer to **string** |  | [optional] [default to ""]
**Suffix** | Pointer to **string** |  | [optional] [default to ""]

## Methods

### NewCreateInboundTrunkRequest

`func NewCreateInboundTrunkRequest(label string, destinations []string, ) *CreateInboundTrunkRequest`

NewCreateInboundTrunkRequest instantiates a new CreateInboundTrunkRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateInboundTrunkRequestWithDefaults

`func NewCreateInboundTrunkRequestWithDefaults() *CreateInboundTrunkRequest`

NewCreateInboundTrunkRequestWithDefaults instantiates a new CreateInboundTrunkRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabel

`func (o *CreateInboundTrunkRequest) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *CreateInboundTrunkRequest) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *CreateInboundTrunkRequest) SetLabel(v string)`

SetLabel sets Label field to given value.


### GetDestinations

`func (o *CreateInboundTrunkRequest) GetDestinations() []string`

GetDestinations returns the Destinations field if non-nil, zero value otherwise.

### GetDestinationsOk

`func (o *CreateInboundTrunkRequest) GetDestinationsOk() (*[]string, bool)`

GetDestinationsOk returns a tuple with the Destinations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinations

`func (o *CreateInboundTrunkRequest) SetDestinations(v []string)`

SetDestinations sets Destinations field to given value.


### GetTransport

`func (o *CreateInboundTrunkRequest) GetTransport() string`

GetTransport returns the Transport field if non-nil, zero value otherwise.

### GetTransportOk

`func (o *CreateInboundTrunkRequest) GetTransportOk() (*string, bool)`

GetTransportOk returns a tuple with the Transport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransport

`func (o *CreateInboundTrunkRequest) SetTransport(v string)`

SetTransport sets Transport field to given value.

### HasTransport

`func (o *CreateInboundTrunkRequest) HasTransport() bool`

HasTransport returns a boolean if a field has been set.

### GetStrip

`func (o *CreateInboundTrunkRequest) GetStrip() int32`

GetStrip returns the Strip field if non-nil, zero value otherwise.

### GetStripOk

`func (o *CreateInboundTrunkRequest) GetStripOk() (*int32, bool)`

GetStripOk returns a tuple with the Strip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrip

`func (o *CreateInboundTrunkRequest) SetStrip(v int32)`

SetStrip sets Strip field to given value.

### HasStrip

`func (o *CreateInboundTrunkRequest) HasStrip() bool`

HasStrip returns a boolean if a field has been set.

### GetPrefix

`func (o *CreateInboundTrunkRequest) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *CreateInboundTrunkRequest) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *CreateInboundTrunkRequest) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *CreateInboundTrunkRequest) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.

### GetSuffix

`func (o *CreateInboundTrunkRequest) GetSuffix() string`

GetSuffix returns the Suffix field if non-nil, zero value otherwise.

### GetSuffixOk

`func (o *CreateInboundTrunkRequest) GetSuffixOk() (*string, bool)`

GetSuffixOk returns a tuple with the Suffix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuffix

`func (o *CreateInboundTrunkRequest) SetSuffix(v string)`

SetSuffix sets Suffix field to given value.

### HasSuffix

`func (o *CreateInboundTrunkRequest) HasSuffix() bool`

HasSuffix returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


