# RcsSuggestion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | - &#x60;reply&#x60;: sends its text back to you - &#x60;url&#x60;: needs &#x60;url&#x60; - &#x60;dial&#x60;: needs &#x60;phone_number&#x60; - &#x60;location&#x60;: needs &#x60;latitude&#x60; and &#x60;longitude&#x60;, or &#x60;query&#x60; - &#x60;share_location&#x60;: asks the user for a location - &#x60;calendar&#x60;: needs &#x60;title&#x60;, &#x60;start_time&#x60; and &#x60;end_time&#x60; - &#x60;copy&#x60;: needs &#x60;copy_text&#x60;  | 
**Text** | **string** |  | 
**ReplyId** | Pointer to **string** | Your own value, sent back in &#x60;rcs_received&#x60; when the user taps it. Without it, &#x60;text&#x60; is sent back. | [optional] 
**Persistent** | Pointer to **bool** | Only for &#x60;text&#x60; messages, at most 4. The button stays with the message in Google Messages. | [optional] 
**Url** | Pointer to **string** |  | [optional] 
**Webview** | Pointer to **string** | Opens &#x60;url&#x60; inside the messages app, where the phone supports it | [optional] 
**PhoneNumber** | Pointer to **string** |  | [optional] 
**Latitude** | Pointer to **float32** |  | [optional] 
**Longitude** | Pointer to **float32** |  | [optional] 
**Label** | Pointer to **string** | Name shown at the location | [optional] 
**Query** | Pointer to **string** | Text to search on the map, instead of &#x60;latitude&#x60; and &#x60;longitude&#x60; | [optional] 
**Title** | Pointer to **string** | Calendar event title | [optional] 
**Description** | Pointer to **string** | Calendar event description, or the description of a webview for screen readers | [optional] 
**StartTime** | Pointer to **time.Time** |  | [optional] 
**EndTime** | Pointer to **time.Time** |  | [optional] 
**CopyText** | Pointer to **string** |  | [optional] 
**FallbackUrl** | Pointer to **string** | Opened when the phone does not support the action | [optional] 

## Methods

### NewRcsSuggestion

`func NewRcsSuggestion(type_ string, text string, ) *RcsSuggestion`

NewRcsSuggestion instantiates a new RcsSuggestion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRcsSuggestionWithDefaults

`func NewRcsSuggestionWithDefaults() *RcsSuggestion`

NewRcsSuggestionWithDefaults instantiates a new RcsSuggestion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *RcsSuggestion) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RcsSuggestion) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RcsSuggestion) SetType(v string)`

SetType sets Type field to given value.


### GetText

`func (o *RcsSuggestion) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *RcsSuggestion) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *RcsSuggestion) SetText(v string)`

SetText sets Text field to given value.


### GetReplyId

`func (o *RcsSuggestion) GetReplyId() string`

GetReplyId returns the ReplyId field if non-nil, zero value otherwise.

### GetReplyIdOk

`func (o *RcsSuggestion) GetReplyIdOk() (*string, bool)`

GetReplyIdOk returns a tuple with the ReplyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplyId

`func (o *RcsSuggestion) SetReplyId(v string)`

SetReplyId sets ReplyId field to given value.

### HasReplyId

`func (o *RcsSuggestion) HasReplyId() bool`

HasReplyId returns a boolean if a field has been set.

### GetPersistent

`func (o *RcsSuggestion) GetPersistent() bool`

GetPersistent returns the Persistent field if non-nil, zero value otherwise.

### GetPersistentOk

`func (o *RcsSuggestion) GetPersistentOk() (*bool, bool)`

GetPersistentOk returns a tuple with the Persistent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersistent

`func (o *RcsSuggestion) SetPersistent(v bool)`

SetPersistent sets Persistent field to given value.

### HasPersistent

`func (o *RcsSuggestion) HasPersistent() bool`

HasPersistent returns a boolean if a field has been set.

### GetUrl

`func (o *RcsSuggestion) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *RcsSuggestion) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *RcsSuggestion) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *RcsSuggestion) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetWebview

`func (o *RcsSuggestion) GetWebview() string`

GetWebview returns the Webview field if non-nil, zero value otherwise.

### GetWebviewOk

`func (o *RcsSuggestion) GetWebviewOk() (*string, bool)`

GetWebviewOk returns a tuple with the Webview field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebview

`func (o *RcsSuggestion) SetWebview(v string)`

SetWebview sets Webview field to given value.

### HasWebview

`func (o *RcsSuggestion) HasWebview() bool`

HasWebview returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *RcsSuggestion) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *RcsSuggestion) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *RcsSuggestion) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *RcsSuggestion) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetLatitude

`func (o *RcsSuggestion) GetLatitude() float32`

GetLatitude returns the Latitude field if non-nil, zero value otherwise.

### GetLatitudeOk

`func (o *RcsSuggestion) GetLatitudeOk() (*float32, bool)`

GetLatitudeOk returns a tuple with the Latitude field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatitude

`func (o *RcsSuggestion) SetLatitude(v float32)`

SetLatitude sets Latitude field to given value.

### HasLatitude

`func (o *RcsSuggestion) HasLatitude() bool`

HasLatitude returns a boolean if a field has been set.

### GetLongitude

`func (o *RcsSuggestion) GetLongitude() float32`

GetLongitude returns the Longitude field if non-nil, zero value otherwise.

### GetLongitudeOk

`func (o *RcsSuggestion) GetLongitudeOk() (*float32, bool)`

GetLongitudeOk returns a tuple with the Longitude field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLongitude

`func (o *RcsSuggestion) SetLongitude(v float32)`

SetLongitude sets Longitude field to given value.

### HasLongitude

`func (o *RcsSuggestion) HasLongitude() bool`

HasLongitude returns a boolean if a field has been set.

### GetLabel

`func (o *RcsSuggestion) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *RcsSuggestion) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *RcsSuggestion) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *RcsSuggestion) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetQuery

`func (o *RcsSuggestion) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *RcsSuggestion) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *RcsSuggestion) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *RcsSuggestion) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetTitle

`func (o *RcsSuggestion) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *RcsSuggestion) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *RcsSuggestion) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *RcsSuggestion) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *RcsSuggestion) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *RcsSuggestion) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *RcsSuggestion) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *RcsSuggestion) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetStartTime

`func (o *RcsSuggestion) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *RcsSuggestion) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *RcsSuggestion) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *RcsSuggestion) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetEndTime

`func (o *RcsSuggestion) GetEndTime() time.Time`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *RcsSuggestion) GetEndTimeOk() (*time.Time, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *RcsSuggestion) SetEndTime(v time.Time)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *RcsSuggestion) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetCopyText

`func (o *RcsSuggestion) GetCopyText() string`

GetCopyText returns the CopyText field if non-nil, zero value otherwise.

### GetCopyTextOk

`func (o *RcsSuggestion) GetCopyTextOk() (*string, bool)`

GetCopyTextOk returns a tuple with the CopyText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCopyText

`func (o *RcsSuggestion) SetCopyText(v string)`

SetCopyText sets CopyText field to given value.

### HasCopyText

`func (o *RcsSuggestion) HasCopyText() bool`

HasCopyText returns a boolean if a field has been set.

### GetFallbackUrl

`func (o *RcsSuggestion) GetFallbackUrl() string`

GetFallbackUrl returns the FallbackUrl field if non-nil, zero value otherwise.

### GetFallbackUrlOk

`func (o *RcsSuggestion) GetFallbackUrlOk() (*string, bool)`

GetFallbackUrlOk returns a tuple with the FallbackUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFallbackUrl

`func (o *RcsSuggestion) SetFallbackUrl(v string)`

SetFallbackUrl sets FallbackUrl field to given value.

### HasFallbackUrl

`func (o *RcsSuggestion) HasFallbackUrl() bool`

HasFallbackUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


