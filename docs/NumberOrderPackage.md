# NumberOrderPackage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pack** | [**OrderedPack**](OrderedPack.md) |  | 
**Category** | **string** |  | 
**Channels** | **float32** |  | 
**Quantity** | **float32** |  | 
**Numbers** | **[]string** |  | 

## Methods

### NewNumberOrderPackage

`func NewNumberOrderPackage(pack OrderedPack, category string, channels float32, quantity float32, numbers []string, ) *NumberOrderPackage`

NewNumberOrderPackage instantiates a new NumberOrderPackage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNumberOrderPackageWithDefaults

`func NewNumberOrderPackageWithDefaults() *NumberOrderPackage`

NewNumberOrderPackageWithDefaults instantiates a new NumberOrderPackage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPack

`func (o *NumberOrderPackage) GetPack() OrderedPack`

GetPack returns the Pack field if non-nil, zero value otherwise.

### GetPackOk

`func (o *NumberOrderPackage) GetPackOk() (*OrderedPack, bool)`

GetPackOk returns a tuple with the Pack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPack

`func (o *NumberOrderPackage) SetPack(v OrderedPack)`

SetPack sets Pack field to given value.


### GetCategory

`func (o *NumberOrderPackage) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *NumberOrderPackage) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *NumberOrderPackage) SetCategory(v string)`

SetCategory sets Category field to given value.


### GetChannels

`func (o *NumberOrderPackage) GetChannels() float32`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *NumberOrderPackage) GetChannelsOk() (*float32, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *NumberOrderPackage) SetChannels(v float32)`

SetChannels sets Channels field to given value.


### GetQuantity

`func (o *NumberOrderPackage) GetQuantity() float32`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *NumberOrderPackage) GetQuantityOk() (*float32, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *NumberOrderPackage) SetQuantity(v float32)`

SetQuantity sets Quantity field to given value.


### GetNumbers

`func (o *NumberOrderPackage) GetNumbers() []string`

GetNumbers returns the Numbers field if non-nil, zero value otherwise.

### GetNumbersOk

`func (o *NumberOrderPackage) GetNumbersOk() (*[]string, bool)`

GetNumbersOk returns a tuple with the Numbers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumbers

`func (o *NumberOrderPackage) SetNumbers(v []string)`

SetNumbers sets Numbers field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


