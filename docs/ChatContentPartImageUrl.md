# ChatContentPartImageUrl

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | An https URL, or a png, jpeg, webp or gif as a data URL (&#x60;data:image/png;base64,...&#x60;). | 
**Detail** | Pointer to **string** |  | [optional] 

## Methods

### NewChatContentPartImageUrl

`func NewChatContentPartImageUrl(url string, ) *ChatContentPartImageUrl`

NewChatContentPartImageUrl instantiates a new ChatContentPartImageUrl object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChatContentPartImageUrlWithDefaults

`func NewChatContentPartImageUrlWithDefaults() *ChatContentPartImageUrl`

NewChatContentPartImageUrlWithDefaults instantiates a new ChatContentPartImageUrl object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *ChatContentPartImageUrl) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ChatContentPartImageUrl) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ChatContentPartImageUrl) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetDetail

`func (o *ChatContentPartImageUrl) GetDetail() string`

GetDetail returns the Detail field if non-nil, zero value otherwise.

### GetDetailOk

`func (o *ChatContentPartImageUrl) GetDetailOk() (*string, bool)`

GetDetailOk returns a tuple with the Detail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetail

`func (o *ChatContentPartImageUrl) SetDetail(v string)`

SetDetail sets Detail field to given value.

### HasDetail

`func (o *ChatContentPartImageUrl) HasDetail() bool`

HasDetail returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


