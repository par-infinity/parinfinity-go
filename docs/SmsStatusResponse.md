# SmsStatusResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]SmsStatusItem**](SmsStatusItem.md) |  | [optional] 
**NotFound** | Pointer to **[]string** |  | [optional] 

## Methods

### NewSmsStatusResponse

`func NewSmsStatusResponse() *SmsStatusResponse`

NewSmsStatusResponse instantiates a new SmsStatusResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSmsStatusResponseWithDefaults

`func NewSmsStatusResponseWithDefaults() *SmsStatusResponse`

NewSmsStatusResponseWithDefaults instantiates a new SmsStatusResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *SmsStatusResponse) GetData() []SmsStatusItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *SmsStatusResponse) GetDataOk() (*[]SmsStatusItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *SmsStatusResponse) SetData(v []SmsStatusItem)`

SetData sets Data field to given value.

### HasData

`func (o *SmsStatusResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetNotFound

`func (o *SmsStatusResponse) GetNotFound() []string`

GetNotFound returns the NotFound field if non-nil, zero value otherwise.

### GetNotFoundOk

`func (o *SmsStatusResponse) GetNotFoundOk() (*[]string, bool)`

GetNotFoundOk returns a tuple with the NotFound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotFound

`func (o *SmsStatusResponse) SetNotFound(v []string)`

SetNotFound sets NotFound field to given value.

### HasNotFound

`func (o *SmsStatusResponse) HasNotFound() bool`

HasNotFound returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


