# NumberPackage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**PackageName** | Pointer to **string** |  | [optional] 
**DestinationId** | Pointer to **string** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**Categories** | Pointer to [**[]NumberPackageCategory**](NumberPackageCategory.md) |  | [optional] 

## Methods

### NewNumberPackage

`func NewNumberPackage() *NumberPackage`

NewNumberPackage instantiates a new NumberPackage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNumberPackageWithDefaults

`func NewNumberPackageWithDefaults() *NumberPackage`

NewNumberPackageWithDefaults instantiates a new NumberPackage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *NumberPackage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *NumberPackage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *NumberPackage) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *NumberPackage) HasId() bool`

HasId returns a boolean if a field has been set.

### GetPackageName

`func (o *NumberPackage) GetPackageName() string`

GetPackageName returns the PackageName field if non-nil, zero value otherwise.

### GetPackageNameOk

`func (o *NumberPackage) GetPackageNameOk() (*string, bool)`

GetPackageNameOk returns a tuple with the PackageName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackageName

`func (o *NumberPackage) SetPackageName(v string)`

SetPackageName sets PackageName field to given value.

### HasPackageName

`func (o *NumberPackage) HasPackageName() bool`

HasPackageName returns a boolean if a field has been set.

### GetDestinationId

`func (o *NumberPackage) GetDestinationId() string`

GetDestinationId returns the DestinationId field if non-nil, zero value otherwise.

### GetDestinationIdOk

`func (o *NumberPackage) GetDestinationIdOk() (*string, bool)`

GetDestinationIdOk returns a tuple with the DestinationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinationId

`func (o *NumberPackage) SetDestinationId(v string)`

SetDestinationId sets DestinationId field to given value.

### HasDestinationId

`func (o *NumberPackage) HasDestinationId() bool`

HasDestinationId returns a boolean if a field has been set.

### GetCurrency

`func (o *NumberPackage) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *NumberPackage) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *NumberPackage) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *NumberPackage) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetCategories

`func (o *NumberPackage) GetCategories() []NumberPackageCategory`

GetCategories returns the Categories field if non-nil, zero value otherwise.

### GetCategoriesOk

`func (o *NumberPackage) GetCategoriesOk() (*[]NumberPackageCategory, bool)`

GetCategoriesOk returns a tuple with the Categories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategories

`func (o *NumberPackage) SetCategories(v []NumberPackageCategory)`

SetCategories sets Categories field to given value.

### HasCategories

`func (o *NumberPackage) HasCategories() bool`

HasCategories returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


