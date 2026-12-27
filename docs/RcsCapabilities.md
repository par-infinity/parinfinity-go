# RcsCapabilities

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**To** | Pointer to **string** |  | [optional] 
**Reachable** | Pointer to **bool** |  | [optional] 
**Features** | Pointer to **[]string** |  | [optional] 

## Methods

### NewRcsCapabilities

`func NewRcsCapabilities() *RcsCapabilities`

NewRcsCapabilities instantiates a new RcsCapabilities object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRcsCapabilitiesWithDefaults

`func NewRcsCapabilitiesWithDefaults() *RcsCapabilities`

NewRcsCapabilitiesWithDefaults instantiates a new RcsCapabilities object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTo

`func (o *RcsCapabilities) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *RcsCapabilities) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *RcsCapabilities) SetTo(v string)`

SetTo sets To field to given value.

### HasTo

`func (o *RcsCapabilities) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetReachable

`func (o *RcsCapabilities) GetReachable() bool`

GetReachable returns the Reachable field if non-nil, zero value otherwise.

### GetReachableOk

`func (o *RcsCapabilities) GetReachableOk() (*bool, bool)`

GetReachableOk returns a tuple with the Reachable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReachable

`func (o *RcsCapabilities) SetReachable(v bool)`

SetReachable sets Reachable field to given value.

### HasReachable

`func (o *RcsCapabilities) HasReachable() bool`

HasReachable returns a boolean if a field has been set.

### GetFeatures

`func (o *RcsCapabilities) GetFeatures() []string`

GetFeatures returns the Features field if non-nil, zero value otherwise.

### GetFeaturesOk

`func (o *RcsCapabilities) GetFeaturesOk() (*[]string, bool)`

GetFeaturesOk returns a tuple with the Features field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatures

`func (o *RcsCapabilities) SetFeatures(v []string)`

SetFeatures sets Features field to given value.

### HasFeatures

`func (o *RcsCapabilities) HasFeatures() bool`

HasFeatures returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


