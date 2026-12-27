# RcsCard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**MediaId** | Pointer to **string** | A file of your Media Center (instead of &#x60;link&#x60;) | [optional] 
**Link** | Pointer to **string** | Public link of an image, GIF, video or PDF | [optional] 
**Thumbnail** | Pointer to **string** |  | [optional] 
**AltText** | Pointer to **string** | Describes the image or video for screen readers | [optional] 
**Height** | Pointer to **string** |  | [optional] [default to "medium"]
**Orientation** | Pointer to **string** | Only for &#x60;card&#x60; | [optional] [default to "vertical"]
**ImageSide** | Pointer to **string** | Only for a horizontal card | [optional] [default to "left"]
**Suggestions** | Pointer to [**[]RcsSuggestion**](RcsSuggestion.md) |  | [optional] 

## Methods

### NewRcsCard

`func NewRcsCard() *RcsCard`

NewRcsCard instantiates a new RcsCard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRcsCardWithDefaults

`func NewRcsCardWithDefaults() *RcsCard`

NewRcsCardWithDefaults instantiates a new RcsCard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *RcsCard) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *RcsCard) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *RcsCard) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *RcsCard) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetDescription

`func (o *RcsCard) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *RcsCard) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *RcsCard) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *RcsCard) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetMediaId

`func (o *RcsCard) GetMediaId() string`

GetMediaId returns the MediaId field if non-nil, zero value otherwise.

### GetMediaIdOk

`func (o *RcsCard) GetMediaIdOk() (*string, bool)`

GetMediaIdOk returns a tuple with the MediaId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaId

`func (o *RcsCard) SetMediaId(v string)`

SetMediaId sets MediaId field to given value.

### HasMediaId

`func (o *RcsCard) HasMediaId() bool`

HasMediaId returns a boolean if a field has been set.

### GetLink

`func (o *RcsCard) GetLink() string`

GetLink returns the Link field if non-nil, zero value otherwise.

### GetLinkOk

`func (o *RcsCard) GetLinkOk() (*string, bool)`

GetLinkOk returns a tuple with the Link field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLink

`func (o *RcsCard) SetLink(v string)`

SetLink sets Link field to given value.

### HasLink

`func (o *RcsCard) HasLink() bool`

HasLink returns a boolean if a field has been set.

### GetThumbnail

`func (o *RcsCard) GetThumbnail() string`

GetThumbnail returns the Thumbnail field if non-nil, zero value otherwise.

### GetThumbnailOk

`func (o *RcsCard) GetThumbnailOk() (*string, bool)`

GetThumbnailOk returns a tuple with the Thumbnail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThumbnail

`func (o *RcsCard) SetThumbnail(v string)`

SetThumbnail sets Thumbnail field to given value.

### HasThumbnail

`func (o *RcsCard) HasThumbnail() bool`

HasThumbnail returns a boolean if a field has been set.

### GetAltText

`func (o *RcsCard) GetAltText() string`

GetAltText returns the AltText field if non-nil, zero value otherwise.

### GetAltTextOk

`func (o *RcsCard) GetAltTextOk() (*string, bool)`

GetAltTextOk returns a tuple with the AltText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAltText

`func (o *RcsCard) SetAltText(v string)`

SetAltText sets AltText field to given value.

### HasAltText

`func (o *RcsCard) HasAltText() bool`

HasAltText returns a boolean if a field has been set.

### GetHeight

`func (o *RcsCard) GetHeight() string`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *RcsCard) GetHeightOk() (*string, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *RcsCard) SetHeight(v string)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *RcsCard) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetOrientation

`func (o *RcsCard) GetOrientation() string`

GetOrientation returns the Orientation field if non-nil, zero value otherwise.

### GetOrientationOk

`func (o *RcsCard) GetOrientationOk() (*string, bool)`

GetOrientationOk returns a tuple with the Orientation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrientation

`func (o *RcsCard) SetOrientation(v string)`

SetOrientation sets Orientation field to given value.

### HasOrientation

`func (o *RcsCard) HasOrientation() bool`

HasOrientation returns a boolean if a field has been set.

### GetImageSide

`func (o *RcsCard) GetImageSide() string`

GetImageSide returns the ImageSide field if non-nil, zero value otherwise.

### GetImageSideOk

`func (o *RcsCard) GetImageSideOk() (*string, bool)`

GetImageSideOk returns a tuple with the ImageSide field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageSide

`func (o *RcsCard) SetImageSide(v string)`

SetImageSide sets ImageSide field to given value.

### HasImageSide

`func (o *RcsCard) HasImageSide() bool`

HasImageSide returns a boolean if a field has been set.

### GetSuggestions

`func (o *RcsCard) GetSuggestions() []RcsSuggestion`

GetSuggestions returns the Suggestions field if non-nil, zero value otherwise.

### GetSuggestionsOk

`func (o *RcsCard) GetSuggestionsOk() (*[]RcsSuggestion, bool)`

GetSuggestionsOk returns a tuple with the Suggestions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestions

`func (o *RcsCard) SetSuggestions(v []RcsSuggestion)`

SetSuggestions sets Suggestions field to given value.

### HasSuggestions

`func (o *RcsCard) HasSuggestions() bool`

HasSuggestions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


