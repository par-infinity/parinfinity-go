# SendWhatsappMessageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MessageType** | **string** |  | 
**From** | **string** | One of your WhatsApp numbers (&#x60;phone_number&#x60;). | 
**To** | **string** | The number to send to, with country code. | 
**Message** | Pointer to **string** | Text. Required for &#x60;text&#x60;. | [optional] 
**PreviewUrl** | Pointer to **bool** | &#x60;text&#x60;: show a preview of a link in the text. | [optional] [default to true]
**Longitude** | Pointer to **string** | &#x60;location&#x60;, or a template with a location header. | [optional] 
**Latitude** | Pointer to **string** | &#x60;location&#x60;, or a template with a location header. | [optional] 
**LocationName** | Pointer to **string** |  | [optional] 
**LocationAddress** | Pointer to **string** |  | [optional] 
**MediaId** | Pointer to **string** | ID of a WhatsApp media file saved in the portal. | [optional] 
**Link** | Pointer to **string** | &#x60;https://&#x60; link to the file, when you do not use &#x60;media_id&#x60;. | [optional] 
**Filename** | Pointer to **string** | File name shown for a document. | [optional] 
**TemplateId** | Pointer to **string** | Required for &#x60;template&#x60;. | [optional] 
**HeaderVariable** | Pointer to **string** |  | [optional] 
**BodyVariables** | Pointer to **string** | Values of the template text, in order, separated by commas. For a template with named variables: in the order the names first appear in the text. | [optional] 
**UrlVariable** | Pointer to **string** |  | [optional] 
**InteractiveId** | Pointer to **string** | Required for &#x60;interactive&#x60;. | [optional] 
**RepliedBy** | Pointer to **string** | Optional. A name to store with the message. | [optional] 

## Methods

### NewSendWhatsappMessageRequest

`func NewSendWhatsappMessageRequest(messageType string, from string, to string, ) *SendWhatsappMessageRequest`

NewSendWhatsappMessageRequest instantiates a new SendWhatsappMessageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendWhatsappMessageRequestWithDefaults

`func NewSendWhatsappMessageRequestWithDefaults() *SendWhatsappMessageRequest`

NewSendWhatsappMessageRequestWithDefaults instantiates a new SendWhatsappMessageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessageType

`func (o *SendWhatsappMessageRequest) GetMessageType() string`

GetMessageType returns the MessageType field if non-nil, zero value otherwise.

### GetMessageTypeOk

`func (o *SendWhatsappMessageRequest) GetMessageTypeOk() (*string, bool)`

GetMessageTypeOk returns a tuple with the MessageType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageType

`func (o *SendWhatsappMessageRequest) SetMessageType(v string)`

SetMessageType sets MessageType field to given value.


### GetFrom

`func (o *SendWhatsappMessageRequest) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *SendWhatsappMessageRequest) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *SendWhatsappMessageRequest) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *SendWhatsappMessageRequest) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *SendWhatsappMessageRequest) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *SendWhatsappMessageRequest) SetTo(v string)`

SetTo sets To field to given value.


### GetMessage

`func (o *SendWhatsappMessageRequest) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SendWhatsappMessageRequest) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SendWhatsappMessageRequest) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SendWhatsappMessageRequest) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetPreviewUrl

`func (o *SendWhatsappMessageRequest) GetPreviewUrl() bool`

GetPreviewUrl returns the PreviewUrl field if non-nil, zero value otherwise.

### GetPreviewUrlOk

`func (o *SendWhatsappMessageRequest) GetPreviewUrlOk() (*bool, bool)`

GetPreviewUrlOk returns a tuple with the PreviewUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviewUrl

`func (o *SendWhatsappMessageRequest) SetPreviewUrl(v bool)`

SetPreviewUrl sets PreviewUrl field to given value.

### HasPreviewUrl

`func (o *SendWhatsappMessageRequest) HasPreviewUrl() bool`

HasPreviewUrl returns a boolean if a field has been set.

### GetLongitude

`func (o *SendWhatsappMessageRequest) GetLongitude() string`

GetLongitude returns the Longitude field if non-nil, zero value otherwise.

### GetLongitudeOk

`func (o *SendWhatsappMessageRequest) GetLongitudeOk() (*string, bool)`

GetLongitudeOk returns a tuple with the Longitude field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLongitude

`func (o *SendWhatsappMessageRequest) SetLongitude(v string)`

SetLongitude sets Longitude field to given value.

### HasLongitude

`func (o *SendWhatsappMessageRequest) HasLongitude() bool`

HasLongitude returns a boolean if a field has been set.

### GetLatitude

`func (o *SendWhatsappMessageRequest) GetLatitude() string`

GetLatitude returns the Latitude field if non-nil, zero value otherwise.

### GetLatitudeOk

`func (o *SendWhatsappMessageRequest) GetLatitudeOk() (*string, bool)`

GetLatitudeOk returns a tuple with the Latitude field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatitude

`func (o *SendWhatsappMessageRequest) SetLatitude(v string)`

SetLatitude sets Latitude field to given value.

### HasLatitude

`func (o *SendWhatsappMessageRequest) HasLatitude() bool`

HasLatitude returns a boolean if a field has been set.

### GetLocationName

`func (o *SendWhatsappMessageRequest) GetLocationName() string`

GetLocationName returns the LocationName field if non-nil, zero value otherwise.

### GetLocationNameOk

`func (o *SendWhatsappMessageRequest) GetLocationNameOk() (*string, bool)`

GetLocationNameOk returns a tuple with the LocationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocationName

`func (o *SendWhatsappMessageRequest) SetLocationName(v string)`

SetLocationName sets LocationName field to given value.

### HasLocationName

`func (o *SendWhatsappMessageRequest) HasLocationName() bool`

HasLocationName returns a boolean if a field has been set.

### GetLocationAddress

`func (o *SendWhatsappMessageRequest) GetLocationAddress() string`

GetLocationAddress returns the LocationAddress field if non-nil, zero value otherwise.

### GetLocationAddressOk

`func (o *SendWhatsappMessageRequest) GetLocationAddressOk() (*string, bool)`

GetLocationAddressOk returns a tuple with the LocationAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocationAddress

`func (o *SendWhatsappMessageRequest) SetLocationAddress(v string)`

SetLocationAddress sets LocationAddress field to given value.

### HasLocationAddress

`func (o *SendWhatsappMessageRequest) HasLocationAddress() bool`

HasLocationAddress returns a boolean if a field has been set.

### GetMediaId

`func (o *SendWhatsappMessageRequest) GetMediaId() string`

GetMediaId returns the MediaId field if non-nil, zero value otherwise.

### GetMediaIdOk

`func (o *SendWhatsappMessageRequest) GetMediaIdOk() (*string, bool)`

GetMediaIdOk returns a tuple with the MediaId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMediaId

`func (o *SendWhatsappMessageRequest) SetMediaId(v string)`

SetMediaId sets MediaId field to given value.

### HasMediaId

`func (o *SendWhatsappMessageRequest) HasMediaId() bool`

HasMediaId returns a boolean if a field has been set.

### GetLink

`func (o *SendWhatsappMessageRequest) GetLink() string`

GetLink returns the Link field if non-nil, zero value otherwise.

### GetLinkOk

`func (o *SendWhatsappMessageRequest) GetLinkOk() (*string, bool)`

GetLinkOk returns a tuple with the Link field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLink

`func (o *SendWhatsappMessageRequest) SetLink(v string)`

SetLink sets Link field to given value.

### HasLink

`func (o *SendWhatsappMessageRequest) HasLink() bool`

HasLink returns a boolean if a field has been set.

### GetFilename

`func (o *SendWhatsappMessageRequest) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *SendWhatsappMessageRequest) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *SendWhatsappMessageRequest) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *SendWhatsappMessageRequest) HasFilename() bool`

HasFilename returns a boolean if a field has been set.

### GetTemplateId

`func (o *SendWhatsappMessageRequest) GetTemplateId() string`

GetTemplateId returns the TemplateId field if non-nil, zero value otherwise.

### GetTemplateIdOk

`func (o *SendWhatsappMessageRequest) GetTemplateIdOk() (*string, bool)`

GetTemplateIdOk returns a tuple with the TemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateId

`func (o *SendWhatsappMessageRequest) SetTemplateId(v string)`

SetTemplateId sets TemplateId field to given value.

### HasTemplateId

`func (o *SendWhatsappMessageRequest) HasTemplateId() bool`

HasTemplateId returns a boolean if a field has been set.

### GetHeaderVariable

`func (o *SendWhatsappMessageRequest) GetHeaderVariable() string`

GetHeaderVariable returns the HeaderVariable field if non-nil, zero value otherwise.

### GetHeaderVariableOk

`func (o *SendWhatsappMessageRequest) GetHeaderVariableOk() (*string, bool)`

GetHeaderVariableOk returns a tuple with the HeaderVariable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderVariable

`func (o *SendWhatsappMessageRequest) SetHeaderVariable(v string)`

SetHeaderVariable sets HeaderVariable field to given value.

### HasHeaderVariable

`func (o *SendWhatsappMessageRequest) HasHeaderVariable() bool`

HasHeaderVariable returns a boolean if a field has been set.

### GetBodyVariables

`func (o *SendWhatsappMessageRequest) GetBodyVariables() string`

GetBodyVariables returns the BodyVariables field if non-nil, zero value otherwise.

### GetBodyVariablesOk

`func (o *SendWhatsappMessageRequest) GetBodyVariablesOk() (*string, bool)`

GetBodyVariablesOk returns a tuple with the BodyVariables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBodyVariables

`func (o *SendWhatsappMessageRequest) SetBodyVariables(v string)`

SetBodyVariables sets BodyVariables field to given value.

### HasBodyVariables

`func (o *SendWhatsappMessageRequest) HasBodyVariables() bool`

HasBodyVariables returns a boolean if a field has been set.

### GetUrlVariable

`func (o *SendWhatsappMessageRequest) GetUrlVariable() string`

GetUrlVariable returns the UrlVariable field if non-nil, zero value otherwise.

### GetUrlVariableOk

`func (o *SendWhatsappMessageRequest) GetUrlVariableOk() (*string, bool)`

GetUrlVariableOk returns a tuple with the UrlVariable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlVariable

`func (o *SendWhatsappMessageRequest) SetUrlVariable(v string)`

SetUrlVariable sets UrlVariable field to given value.

### HasUrlVariable

`func (o *SendWhatsappMessageRequest) HasUrlVariable() bool`

HasUrlVariable returns a boolean if a field has been set.

### GetInteractiveId

`func (o *SendWhatsappMessageRequest) GetInteractiveId() string`

GetInteractiveId returns the InteractiveId field if non-nil, zero value otherwise.

### GetInteractiveIdOk

`func (o *SendWhatsappMessageRequest) GetInteractiveIdOk() (*string, bool)`

GetInteractiveIdOk returns a tuple with the InteractiveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInteractiveId

`func (o *SendWhatsappMessageRequest) SetInteractiveId(v string)`

SetInteractiveId sets InteractiveId field to given value.

### HasInteractiveId

`func (o *SendWhatsappMessageRequest) HasInteractiveId() bool`

HasInteractiveId returns a boolean if a field has been set.

### GetRepliedBy

`func (o *SendWhatsappMessageRequest) GetRepliedBy() string`

GetRepliedBy returns the RepliedBy field if non-nil, zero value otherwise.

### GetRepliedByOk

`func (o *SendWhatsappMessageRequest) GetRepliedByOk() (*string, bool)`

GetRepliedByOk returns a tuple with the RepliedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepliedBy

`func (o *SendWhatsappMessageRequest) SetRepliedBy(v string)`

SetRepliedBy sets RepliedBy field to given value.

### HasRepliedBy

`func (o *SendWhatsappMessageRequest) HasRepliedBy() bool`

HasRepliedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


