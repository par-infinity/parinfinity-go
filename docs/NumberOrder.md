# NumberOrder

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Date** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**TotalAmount** | Pointer to **float32** |  | [optional] 
**Packages** | Pointer to [**[]NumberOrderPackage**](NumberOrderPackage.md) |  | [optional] 

## Methods

### NewNumberOrder

`func NewNumberOrder() *NumberOrder`

NewNumberOrder instantiates a new NumberOrder object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNumberOrderWithDefaults

`func NewNumberOrderWithDefaults() *NumberOrder`

NewNumberOrderWithDefaults instantiates a new NumberOrder object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *NumberOrder) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *NumberOrder) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *NumberOrder) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *NumberOrder) HasId() bool`

HasId returns a boolean if a field has been set.

### GetDate

`func (o *NumberOrder) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *NumberOrder) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *NumberOrder) SetDate(v string)`

SetDate sets Date field to given value.

### HasDate

`func (o *NumberOrder) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetStatus

`func (o *NumberOrder) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *NumberOrder) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *NumberOrder) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *NumberOrder) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTotalAmount

`func (o *NumberOrder) GetTotalAmount() float32`

GetTotalAmount returns the TotalAmount field if non-nil, zero value otherwise.

### GetTotalAmountOk

`func (o *NumberOrder) GetTotalAmountOk() (*float32, bool)`

GetTotalAmountOk returns a tuple with the TotalAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAmount

`func (o *NumberOrder) SetTotalAmount(v float32)`

SetTotalAmount sets TotalAmount field to given value.

### HasTotalAmount

`func (o *NumberOrder) HasTotalAmount() bool`

HasTotalAmount returns a boolean if a field has been set.

### GetPackages

`func (o *NumberOrder) GetPackages() []NumberOrderPackage`

GetPackages returns the Packages field if non-nil, zero value otherwise.

### GetPackagesOk

`func (o *NumberOrder) GetPackagesOk() (*[]NumberOrderPackage, bool)`

GetPackagesOk returns a tuple with the Packages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackages

`func (o *NumberOrder) SetPackages(v []NumberOrderPackage)`

SetPackages sets Packages field to given value.

### HasPackages

`func (o *NumberOrder) HasPackages() bool`

HasPackages returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


