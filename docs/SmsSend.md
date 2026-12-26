# SmsSend

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | Pointer to **string** | Approved sender ID or number. Leave it out to use the sender ID saved in the portal for the country of the number. | [optional] 
**To** | **string** |  | 
**Message** | **string** | Use #OTP4# and #OTP6# as placeholder to generate OTP | 
**BindName** | **string** |  | 
**PeId** | Pointer to **string** | Optional. Send pe_id and template_id together. | [optional] 
**TemplateId** | Pointer to **string** | Optional. Send pe_id and template_id together. | [optional] 

## Methods

### NewSmsSend

`func NewSmsSend(to string, message string, bindName string, ) *SmsSend`

NewSmsSend instantiates a new SmsSend object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSmsSendWithDefaults

`func NewSmsSendWithDefaults() *SmsSend`

NewSmsSendWithDefaults instantiates a new SmsSend object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *SmsSend) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *SmsSend) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *SmsSend) SetFrom(v string)`

SetFrom sets From field to given value.

### HasFrom

`func (o *SmsSend) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetTo

`func (o *SmsSend) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *SmsSend) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *SmsSend) SetTo(v string)`

SetTo sets To field to given value.


### GetMessage

`func (o *SmsSend) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SmsSend) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SmsSend) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetBindName

`func (o *SmsSend) GetBindName() string`

GetBindName returns the BindName field if non-nil, zero value otherwise.

### GetBindNameOk

`func (o *SmsSend) GetBindNameOk() (*string, bool)`

GetBindNameOk returns a tuple with the BindName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBindName

`func (o *SmsSend) SetBindName(v string)`

SetBindName sets BindName field to given value.


### GetPeId

`func (o *SmsSend) GetPeId() string`

GetPeId returns the PeId field if non-nil, zero value otherwise.

### GetPeIdOk

`func (o *SmsSend) GetPeIdOk() (*string, bool)`

GetPeIdOk returns a tuple with the PeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeId

`func (o *SmsSend) SetPeId(v string)`

SetPeId sets PeId field to given value.

### HasPeId

`func (o *SmsSend) HasPeId() bool`

HasPeId returns a boolean if a field has been set.

### GetTemplateId

`func (o *SmsSend) GetTemplateId() string`

GetTemplateId returns the TemplateId field if non-nil, zero value otherwise.

### GetTemplateIdOk

`func (o *SmsSend) GetTemplateIdOk() (*string, bool)`

GetTemplateIdOk returns a tuple with the TemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateId

`func (o *SmsSend) SetTemplateId(v string)`

SetTemplateId sets TemplateId field to given value.

### HasTemplateId

`func (o *SmsSend) HasTemplateId() bool`

HasTemplateId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


