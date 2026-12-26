# Send3CXResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RecordType** | Pointer to **string** |  | [optional] 
**Direction** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** |  | [optional] 
**From** | Pointer to [**Send3CXResponseDataFrom**](Send3CXResponseDataFrom.md) |  | [optional] 
**To** | Pointer to [**[]Send3CXResponseDataToInner**](Send3CXResponseDataToInner.md) |  | [optional] 
**Text** | Pointer to **string** |  | [optional] 
**ReceivedAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewSend3CXResponseData

`func NewSend3CXResponseData() *Send3CXResponseData`

NewSend3CXResponseData instantiates a new Send3CXResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSend3CXResponseDataWithDefaults

`func NewSend3CXResponseDataWithDefaults() *Send3CXResponseData`

NewSend3CXResponseDataWithDefaults instantiates a new Send3CXResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRecordType

`func (o *Send3CXResponseData) GetRecordType() string`

GetRecordType returns the RecordType field if non-nil, zero value otherwise.

### GetRecordTypeOk

`func (o *Send3CXResponseData) GetRecordTypeOk() (*string, bool)`

GetRecordTypeOk returns a tuple with the RecordType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordType

`func (o *Send3CXResponseData) SetRecordType(v string)`

SetRecordType sets RecordType field to given value.

### HasRecordType

`func (o *Send3CXResponseData) HasRecordType() bool`

HasRecordType returns a boolean if a field has been set.

### GetDirection

`func (o *Send3CXResponseData) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *Send3CXResponseData) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *Send3CXResponseData) SetDirection(v string)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *Send3CXResponseData) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetId

`func (o *Send3CXResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Send3CXResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Send3CXResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Send3CXResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *Send3CXResponseData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Send3CXResponseData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Send3CXResponseData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Send3CXResponseData) HasType() bool`

HasType returns a boolean if a field has been set.

### GetFrom

`func (o *Send3CXResponseData) GetFrom() Send3CXResponseDataFrom`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *Send3CXResponseData) GetFromOk() (*Send3CXResponseDataFrom, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *Send3CXResponseData) SetFrom(v Send3CXResponseDataFrom)`

SetFrom sets From field to given value.

### HasFrom

`func (o *Send3CXResponseData) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetTo

`func (o *Send3CXResponseData) GetTo() []Send3CXResponseDataToInner`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *Send3CXResponseData) GetToOk() (*[]Send3CXResponseDataToInner, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *Send3CXResponseData) SetTo(v []Send3CXResponseDataToInner)`

SetTo sets To field to given value.

### HasTo

`func (o *Send3CXResponseData) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetText

`func (o *Send3CXResponseData) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *Send3CXResponseData) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *Send3CXResponseData) SetText(v string)`

SetText sets Text field to given value.

### HasText

`func (o *Send3CXResponseData) HasText() bool`

HasText returns a boolean if a field has been set.

### GetReceivedAt

`func (o *Send3CXResponseData) GetReceivedAt() time.Time`

GetReceivedAt returns the ReceivedAt field if non-nil, zero value otherwise.

### GetReceivedAtOk

`func (o *Send3CXResponseData) GetReceivedAtOk() (*time.Time, bool)`

GetReceivedAtOk returns a tuple with the ReceivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceivedAt

`func (o *Send3CXResponseData) SetReceivedAt(v time.Time)`

SetReceivedAt sets ReceivedAt field to given value.

### HasReceivedAt

`func (o *Send3CXResponseData) HasReceivedAt() bool`

HasReceivedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


