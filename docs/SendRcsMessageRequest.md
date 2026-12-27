# SendRcsMessageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **string** | The ID of your RCS agent, with or without &#x60;@rbm.goog&#x60; | 
**To** | **string** | Number in international format | 
**MessageType** | **string** |  | 
**TrafficType** | Pointer to **string** | Required, except for a template (then it replaces the template&#39;s own) | [optional] 
**Ttl** | Pointer to **int32** | Seconds after which an undelivered message is taken back (6 seconds to 15 days). Without it Google keeps trying. | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**MediaId** | Pointer to **string** |  | [optional] 
**Link** | Pointer to **string** | Public link of the file | [optional] 
**Thumbnail** | Pointer to **string** | Public link of a small preview image (up to 100 kB) | [optional] 
**Card** | Pointer to [**RcsCard**](RcsCard.md) |  | [optional] 
**Cards** | Pointer to [**[]RcsCard**](RcsCard.md) |  | [optional] 
**CardWidth** | Pointer to **string** | Only for &#x60;carousel&#x60; | [optional] [default to "medium"]
**Fit** | Pointer to **bool** | For &#x60;card&#x60; (vertical) and &#x60;carousel&#x60;. &#x60;true&#x60; shows the whole image or video instead of cropping it. | [optional] [default to false]
**TemplateId** | Pointer to **string** |  | [optional] 
**Variables** | Pointer to **[]string** | The values for &#x60;{{1}}&#x60;, &#x60;{{2}}&#x60; and so on, in this order | [optional] 
**Suggestions** | Pointer to [**[]RcsSuggestion**](RcsSuggestion.md) |  | [optional] 

## Methods

### NewSendRcsMessageRequest

`func NewSendRcsMessageRequest(from string, to string, messageType string, ) *SendRcsMessageRequest`

NewSendRcsMessageRequest instantiates a new SendRcsMessageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendRcsMessageRequestWithDefaults

`func NewSendRcsMessageRequestWithDefaults() *SendRcsMessageRequest`

NewSendRcsMessageRequestWithDefaults instantiates a new SendRcsMessageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *SendRcsMessageRequest) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *SendRcsMessageRequest) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *SendRcsMessageRequest) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *SendRcsMessageRequest) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *SendRcsMessageRequest) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *SendRcsMessageRequest) SetTo(v string)`

SetTo sets To field to given value.


### GetMessageType

`func (o *SendRcsMessageRequest) GetMessageType() string`

GetMessageType returns the MessageType field if non-nil, zero value otherwise.

### GetMessageTypeOk

`func (o *SendRcsMessageRequest) GetMessageTypeOk() (*string, bool)`

GetMessageTypeOk returns a tuple with the MessageType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageType

`func (o *SendRcsMessageRequest) SetMessageType(v string)`

SetMessageType sets MessageType field to given value.


### GetTrafficType

`func (o *SendRcsMessageRequest) GetTrafficType() string`

GetTrafficType returns the TrafficType field if non-nil, zero value otherwise.

### GetTrafficTypeOk

`func (o *SendRcsMessageRequest) GetTrafficTypeOk() (*string, bool)`

GetTrafficTypeOk returns a tuple with the TrafficType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrafficType

`func (o *SendRcsMessageRequest) SetTrafficType(v string)`

SetTrafficType sets TrafficType field to given value.

### HasTrafficType

`func (o *SendRcsMessageRequest) HasTrafficType() bool`

HasTrafficType returns a boolean if a field has been set.

### GetTtl

`func (o *SendRcsMessageRequest) GetTtl() int32`

GetTtl returns the Ttl field if non-nil, zero value otherwise.

### GetTtlOk

`func (o *SendRcsMessageRequest) GetTtlOk() (*int32, bool)`

GetTtlOk returns a tuple with the Ttl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTtl

`func (o *SendRcsMessageRequest) SetTtl(v int32)`

SetTtl sets Ttl field to given value.

### HasTtl

`func (o *SendRcsMessageRequest) HasTtl() bool`

HasTtl returns a boolean if a field has been set.

### GetMessage

`func (o *SendRcsMessageRequest) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SendRcsMessageRequest) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SendRcsMessageRequest) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SendRcsMessageRequest) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetMediaId

`func (o *SendRcsMessageRequest) GetMediaId() string`

GetMediaId returns the MediaId field if non-nil, zero value otherwise.

### GetMediaIdOk

`func (o *SendRcsMessageRequest) GetMediaIdOk() (*string, bool)`

GetMediaIdOk returns a tuple with the MediaId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaId

`func (o *SendRcsMessageRequest) SetMediaId(v string)`

SetMediaId sets MediaId field to given value.

### HasMediaId

`func (o *SendRcsMessageRequest) HasMediaId() bool`

HasMediaId returns a boolean if a field has been set.

### GetLink

`func (o *SendRcsMessageRequest) GetLink() string`

GetLink returns the Link field if non-nil, zero value otherwise.

### GetLinkOk

`func (o *SendRcsMessageRequest) GetLinkOk() (*string, bool)`

GetLinkOk returns a tuple with the Link field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLink

`func (o *SendRcsMessageRequest) SetLink(v string)`

SetLink sets Link field to given value.

### HasLink

`func (o *SendRcsMessageRequest) HasLink() bool`

HasLink returns a boolean if a field has been set.

### GetThumbnail

`func (o *SendRcsMessageRequest) GetThumbnail() string`

GetThumbnail returns the Thumbnail field if non-nil, zero value otherwise.

### GetThumbnailOk

`func (o *SendRcsMessageRequest) GetThumbnailOk() (*string, bool)`

GetThumbnailOk returns a tuple with the Thumbnail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbnail

`func (o *SendRcsMessageRequest) SetThumbnail(v string)`

SetThumbnail sets Thumbnail field to given value.

### HasThumbnail

`func (o *SendRcsMessageRequest) HasThumbnail() bool`

HasThumbnail returns a boolean if a field has been set.

### GetCard

`func (o *SendRcsMessageRequest) GetCard() RcsCard`

GetCard returns the Card field if non-nil, zero value otherwise.

### GetCardOk

`func (o *SendRcsMessageRequest) GetCardOk() (*RcsCard, bool)`

GetCardOk returns a tuple with the Card field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCard

`func (o *SendRcsMessageRequest) SetCard(v RcsCard)`

SetCard sets Card field to given value.

### HasCard

`func (o *SendRcsMessageRequest) HasCard() bool`

HasCard returns a boolean if a field has been set.

### GetCards

`func (o *SendRcsMessageRequest) GetCards() []RcsCard`

GetCards returns the Cards field if non-nil, zero value otherwise.

### GetCardsOk

`func (o *SendRcsMessageRequest) GetCardsOk() (*[]RcsCard, bool)`

GetCardsOk returns a tuple with the Cards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCards

`func (o *SendRcsMessageRequest) SetCards(v []RcsCard)`

SetCards sets Cards field to given value.

### HasCards

`func (o *SendRcsMessageRequest) HasCards() bool`

HasCards returns a boolean if a field has been set.

### GetCardWidth

`func (o *SendRcsMessageRequest) GetCardWidth() string`

GetCardWidth returns the CardWidth field if non-nil, zero value otherwise.

### GetCardWidthOk

`func (o *SendRcsMessageRequest) GetCardWidthOk() (*string, bool)`

GetCardWidthOk returns a tuple with the CardWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardWidth

`func (o *SendRcsMessageRequest) SetCardWidth(v string)`

SetCardWidth sets CardWidth field to given value.

### HasCardWidth

`func (o *SendRcsMessageRequest) HasCardWidth() bool`

HasCardWidth returns a boolean if a field has been set.

### GetFit

`func (o *SendRcsMessageRequest) GetFit() bool`

GetFit returns the Fit field if non-nil, zero value otherwise.

### GetFitOk

`func (o *SendRcsMessageRequest) GetFitOk() (*bool, bool)`

GetFitOk returns a tuple with the Fit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFit

`func (o *SendRcsMessageRequest) SetFit(v bool)`

SetFit sets Fit field to given value.

### HasFit

`func (o *SendRcsMessageRequest) HasFit() bool`

HasFit returns a boolean if a field has been set.

### GetTemplateId

`func (o *SendRcsMessageRequest) GetTemplateId() string`

GetTemplateId returns the TemplateId field if non-nil, zero value otherwise.

### GetTemplateIdOk

`func (o *SendRcsMessageRequest) GetTemplateIdOk() (*string, bool)`

GetTemplateIdOk returns a tuple with the TemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateId

`func (o *SendRcsMessageRequest) SetTemplateId(v string)`

SetTemplateId sets TemplateId field to given value.

### HasTemplateId

`func (o *SendRcsMessageRequest) HasTemplateId() bool`

HasTemplateId returns a boolean if a field has been set.

### GetVariables

`func (o *SendRcsMessageRequest) GetVariables() []string`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *SendRcsMessageRequest) GetVariablesOk() (*[]string, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *SendRcsMessageRequest) SetVariables(v []string)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *SendRcsMessageRequest) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetSuggestions

`func (o *SendRcsMessageRequest) GetSuggestions() []RcsSuggestion`

GetSuggestions returns the Suggestions field if non-nil, zero value otherwise.

### GetSuggestionsOk

`func (o *SendRcsMessageRequest) GetSuggestionsOk() (*[]RcsSuggestion, bool)`

GetSuggestionsOk returns a tuple with the Suggestions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestions

`func (o *SendRcsMessageRequest) SetSuggestions(v []RcsSuggestion)`

SetSuggestions sets Suggestions field to given value.

### HasSuggestions

`func (o *SendRcsMessageRequest) HasSuggestions() bool`

HasSuggestions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


