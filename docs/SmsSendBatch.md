# SmsSendBatch

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | Pointer to **string** | Approved sender ID or number. Leave it out to use the sender ID saved in the portal for the country of each number. | [optional] 
**SenderByCountry** | Pointer to **bool** | Optional. true: use the sender ID saved in the portal for the country of each number, and &#x60;from&#x60; for the other countries. | [optional] 
**PhoneNumbers** | **[]string** |  | 
**Message** | **string** |  | 
**BindName** | **string** |  | 
**CampaignName** | **string** |  | 
**PeId** | Pointer to **string** | Optional. Send pe_id and template_id together. | [optional] 
**TemplateId** | Pointer to **string** | Optional. Send pe_id and template_id together. | [optional] 

## Methods

### NewSmsSendBatch

`func NewSmsSendBatch(phoneNumbers []string, message string, bindName string, campaignName string, ) *SmsSendBatch`

NewSmsSendBatch instantiates a new SmsSendBatch object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSmsSendBatchWithDefaults

`func NewSmsSendBatchWithDefaults() *SmsSendBatch`

NewSmsSendBatchWithDefaults instantiates a new SmsSendBatch object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *SmsSendBatch) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *SmsSendBatch) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *SmsSendBatch) SetFrom(v string)`

SetFrom sets From field to given value.

### HasFrom

`func (o *SmsSendBatch) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetSenderByCountry

`func (o *SmsSendBatch) GetSenderByCountry() bool`

GetSenderByCountry returns the SenderByCountry field if non-nil, zero value otherwise.

### GetSenderByCountryOk

`func (o *SmsSendBatch) GetSenderByCountryOk() (*bool, bool)`

GetSenderByCountryOk returns a tuple with the SenderByCountry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSenderByCountry

`func (o *SmsSendBatch) SetSenderByCountry(v bool)`

SetSenderByCountry sets SenderByCountry field to given value.

### HasSenderByCountry

`func (o *SmsSendBatch) HasSenderByCountry() bool`

HasSenderByCountry returns a boolean if a field has been set.

### GetPhoneNumbers

`func (o *SmsSendBatch) GetPhoneNumbers() []string`

GetPhoneNumbers returns the PhoneNumbers field if non-nil, zero value otherwise.

### GetPhoneNumbersOk

`func (o *SmsSendBatch) GetPhoneNumbersOk() (*[]string, bool)`

GetPhoneNumbersOk returns a tuple with the PhoneNumbers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumbers

`func (o *SmsSendBatch) SetPhoneNumbers(v []string)`

SetPhoneNumbers sets PhoneNumbers field to given value.


### GetMessage

`func (o *SmsSendBatch) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SmsSendBatch) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SmsSendBatch) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetBindName

`func (o *SmsSendBatch) GetBindName() string`

GetBindName returns the BindName field if non-nil, zero value otherwise.

### GetBindNameOk

`func (o *SmsSendBatch) GetBindNameOk() (*string, bool)`

GetBindNameOk returns a tuple with the BindName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBindName

`func (o *SmsSendBatch) SetBindName(v string)`

SetBindName sets BindName field to given value.


### GetCampaignName

`func (o *SmsSendBatch) GetCampaignName() string`

GetCampaignName returns the CampaignName field if non-nil, zero value otherwise.

### GetCampaignNameOk

`func (o *SmsSendBatch) GetCampaignNameOk() (*string, bool)`

GetCampaignNameOk returns a tuple with the CampaignName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCampaignName

`func (o *SmsSendBatch) SetCampaignName(v string)`

SetCampaignName sets CampaignName field to given value.


### GetPeId

`func (o *SmsSendBatch) GetPeId() string`

GetPeId returns the PeId field if non-nil, zero value otherwise.

### GetPeIdOk

`func (o *SmsSendBatch) GetPeIdOk() (*string, bool)`

GetPeIdOk returns a tuple with the PeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeId

`func (o *SmsSendBatch) SetPeId(v string)`

SetPeId sets PeId field to given value.

### HasPeId

`func (o *SmsSendBatch) HasPeId() bool`

HasPeId returns a boolean if a field has been set.

### GetTemplateId

`func (o *SmsSendBatch) GetTemplateId() string`

GetTemplateId returns the TemplateId field if non-nil, zero value otherwise.

### GetTemplateIdOk

`func (o *SmsSendBatch) GetTemplateIdOk() (*string, bool)`

GetTemplateIdOk returns a tuple with the TemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateId

`func (o *SmsSendBatch) SetTemplateId(v string)`

SetTemplateId sets TemplateId field to given value.

### HasTemplateId

`func (o *SmsSendBatch) HasTemplateId() bool`

HasTemplateId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


