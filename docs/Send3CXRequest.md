# Send3CXRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **string** | One of your numbers forwarded to 3CX, E.164. | 
**To** | [**Send3CXRequestTo**](Send3CXRequestTo.md) |  | 
**Text** | **string** |  | 

## Methods

### NewSend3CXRequest

`func NewSend3CXRequest(from string, to Send3CXRequestTo, text string, ) *Send3CXRequest`

NewSend3CXRequest instantiates a new Send3CXRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSend3CXRequestWithDefaults

`func NewSend3CXRequestWithDefaults() *Send3CXRequest`

NewSend3CXRequestWithDefaults instantiates a new Send3CXRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *Send3CXRequest) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *Send3CXRequest) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *Send3CXRequest) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *Send3CXRequest) GetTo() Send3CXRequestTo`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *Send3CXRequest) GetToOk() (*Send3CXRequestTo, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *Send3CXRequest) SetTo(v Send3CXRequestTo)`

SetTo sets To field to given value.


### GetText

`func (o *Send3CXRequest) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *Send3CXRequest) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *Send3CXRequest) SetText(v string)`

SetText sets Text field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


