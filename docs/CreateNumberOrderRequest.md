# CreateNumberOrderRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PackageId** | **string** |  | 
**CategoryId** | **string** | The &#x60;category_id&#x60; of the package from &#x60;GET /inbound/packages/&#x60;, for a bundle \&quot;&lt;category id&gt;__&lt;plan&gt;\&quot;. | 
**Quantity** | Pointer to **float32** |  | [optional] 
**Channels** | Pointer to **float32** | Channels per number, at most the included plus the extra channels of the package (&#x60;max_channels&#x60; of a bundle). Leave it out or send &#x60;0&#x60; for the included channels; fewer than included also gives the included channels. More answers &#x60;403&#x60; with the allowed maximum.  | [optional] 
**KycId** | **string** |  | 
**VoiceForwardType** | Pointer to **string** | &#x60;inbound_trunk&#x60;: voice_forward_destination is the trunk_id of one of your inbound trunks (&#x60;ip&#x60; also accepts a trunk_id, or an IPv4 address). | [optional] 
**VoiceForwardDestination** | Pointer to **string** |  | [optional] 

## Methods

### NewCreateNumberOrderRequest

`func NewCreateNumberOrderRequest(packageId string, categoryId string, kycId string, ) *CreateNumberOrderRequest`

NewCreateNumberOrderRequest instantiates a new CreateNumberOrderRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateNumberOrderRequestWithDefaults

`func NewCreateNumberOrderRequestWithDefaults() *CreateNumberOrderRequest`

NewCreateNumberOrderRequestWithDefaults instantiates a new CreateNumberOrderRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPackageId

`func (o *CreateNumberOrderRequest) GetPackageId() string`

GetPackageId returns the PackageId field if non-nil, zero value otherwise.

### GetPackageIdOk

`func (o *CreateNumberOrderRequest) GetPackageIdOk() (*string, bool)`

GetPackageIdOk returns a tuple with the PackageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackageId

`func (o *CreateNumberOrderRequest) SetPackageId(v string)`

SetPackageId sets PackageId field to given value.


### GetCategoryId

`func (o *CreateNumberOrderRequest) GetCategoryId() string`

GetCategoryId returns the CategoryId field if non-nil, zero value otherwise.

### GetCategoryIdOk

`func (o *CreateNumberOrderRequest) GetCategoryIdOk() (*string, bool)`

GetCategoryIdOk returns a tuple with the CategoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategoryId

`func (o *CreateNumberOrderRequest) SetCategoryId(v string)`

SetCategoryId sets CategoryId field to given value.


### GetQuantity

`func (o *CreateNumberOrderRequest) GetQuantity() float32`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *CreateNumberOrderRequest) GetQuantityOk() (*float32, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *CreateNumberOrderRequest) SetQuantity(v float32)`

SetQuantity sets Quantity field to given value.

### HasQuantity

`func (o *CreateNumberOrderRequest) HasQuantity() bool`

HasQuantity returns a boolean if a field has been set.

### GetChannels

`func (o *CreateNumberOrderRequest) GetChannels() float32`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *CreateNumberOrderRequest) GetChannelsOk() (*float32, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *CreateNumberOrderRequest) SetChannels(v float32)`

SetChannels sets Channels field to given value.

### HasChannels

`func (o *CreateNumberOrderRequest) HasChannels() bool`

HasChannels returns a boolean if a field has been set.

### GetKycId

`func (o *CreateNumberOrderRequest) GetKycId() string`

GetKycId returns the KycId field if non-nil, zero value otherwise.

### GetKycIdOk

`func (o *CreateNumberOrderRequest) GetKycIdOk() (*string, bool)`

GetKycIdOk returns a tuple with the KycId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKycId

`func (o *CreateNumberOrderRequest) SetKycId(v string)`

SetKycId sets KycId field to given value.


### GetVoiceForwardType

`func (o *CreateNumberOrderRequest) GetVoiceForwardType() string`

GetVoiceForwardType returns the VoiceForwardType field if non-nil, zero value otherwise.

### GetVoiceForwardTypeOk

`func (o *CreateNumberOrderRequest) GetVoiceForwardTypeOk() (*string, bool)`

GetVoiceForwardTypeOk returns a tuple with the VoiceForwardType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceForwardType

`func (o *CreateNumberOrderRequest) SetVoiceForwardType(v string)`

SetVoiceForwardType sets VoiceForwardType field to given value.

### HasVoiceForwardType

`func (o *CreateNumberOrderRequest) HasVoiceForwardType() bool`

HasVoiceForwardType returns a boolean if a field has been set.

### GetVoiceForwardDestination

`func (o *CreateNumberOrderRequest) GetVoiceForwardDestination() string`

GetVoiceForwardDestination returns the VoiceForwardDestination field if non-nil, zero value otherwise.

### GetVoiceForwardDestinationOk

`func (o *CreateNumberOrderRequest) GetVoiceForwardDestinationOk() (*string, bool)`

GetVoiceForwardDestinationOk returns a tuple with the VoiceForwardDestination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceForwardDestination

`func (o *CreateNumberOrderRequest) SetVoiceForwardDestination(v string)`

SetVoiceForwardDestination sets VoiceForwardDestination field to given value.

### HasVoiceForwardDestination

`func (o *CreateNumberOrderRequest) HasVoiceForwardDestination() bool`

HasVoiceForwardDestination returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


