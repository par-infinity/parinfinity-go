# ClientNumber

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bundle** | Pointer to [**NumberBundle**](NumberBundle.md) |  | [optional] 
**Channels** | Pointer to **float32** |  | [optional] 
**ContractPeriod** | Pointer to **float32** |  | [optional] 
**DestinationId** | Pointer to **string** |  | [optional] 
**Emergency** | Pointer to **bool** |  | [optional] 
**Fax** | Pointer to **bool** |  | [optional] 
**Id** | Pointer to **string** |  | [optional] 
**Number** | Pointer to **string** |  | [optional] 
**OrderId** | Pointer to **string** |  | [optional] 
**Package** | Pointer to [**NumberPrice**](NumberPrice.md) |  | [optional] 
**Pstn** | Pointer to **bool** |  | [optional] 
**PurchasedOn** | Pointer to **string** |  | [optional] 
**RenewalOn** | Pointer to **string** |  | [optional] 
**SmsIn** | Pointer to **bool** |  | [optional] 
**SmsOut** | Pointer to **bool** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**VoiceForwardDestination** | Pointer to **string** |  | [optional] 
**VoiceForwardType** | Pointer to **string** |  | [optional] 
**VoiceIn** | Pointer to **bool** |  | [optional] 
**VoiceOut** | Pointer to **bool** |  | [optional] 

## Methods

### NewClientNumber

`func NewClientNumber() *ClientNumber`

NewClientNumber instantiates a new ClientNumber object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientNumberWithDefaults

`func NewClientNumberWithDefaults() *ClientNumber`

NewClientNumberWithDefaults instantiates a new ClientNumber object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBundle

`func (o *ClientNumber) GetBundle() NumberBundle`

GetBundle returns the Bundle field if non-nil, zero value otherwise.

### GetBundleOk

`func (o *ClientNumber) GetBundleOk() (*NumberBundle, bool)`

GetBundleOk returns a tuple with the Bundle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBundle

`func (o *ClientNumber) SetBundle(v NumberBundle)`

SetBundle sets Bundle field to given value.

### HasBundle

`func (o *ClientNumber) HasBundle() bool`

HasBundle returns a boolean if a field has been set.

### GetChannels

`func (o *ClientNumber) GetChannels() float32`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *ClientNumber) GetChannelsOk() (*float32, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *ClientNumber) SetChannels(v float32)`

SetChannels sets Channels field to given value.

### HasChannels

`func (o *ClientNumber) HasChannels() bool`

HasChannels returns a boolean if a field has been set.

### GetContractPeriod

`func (o *ClientNumber) GetContractPeriod() float32`

GetContractPeriod returns the ContractPeriod field if non-nil, zero value otherwise.

### GetContractPeriodOk

`func (o *ClientNumber) GetContractPeriodOk() (*float32, bool)`

GetContractPeriodOk returns a tuple with the ContractPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractPeriod

`func (o *ClientNumber) SetContractPeriod(v float32)`

SetContractPeriod sets ContractPeriod field to given value.

### HasContractPeriod

`func (o *ClientNumber) HasContractPeriod() bool`

HasContractPeriod returns a boolean if a field has been set.

### GetDestinationId

`func (o *ClientNumber) GetDestinationId() string`

GetDestinationId returns the DestinationId field if non-nil, zero value otherwise.

### GetDestinationIdOk

`func (o *ClientNumber) GetDestinationIdOk() (*string, bool)`

GetDestinationIdOk returns a tuple with the DestinationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinationId

`func (o *ClientNumber) SetDestinationId(v string)`

SetDestinationId sets DestinationId field to given value.

### HasDestinationId

`func (o *ClientNumber) HasDestinationId() bool`

HasDestinationId returns a boolean if a field has been set.

### GetEmergency

`func (o *ClientNumber) GetEmergency() bool`

GetEmergency returns the Emergency field if non-nil, zero value otherwise.

### GetEmergencyOk

`func (o *ClientNumber) GetEmergencyOk() (*bool, bool)`

GetEmergencyOk returns a tuple with the Emergency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmergency

`func (o *ClientNumber) SetEmergency(v bool)`

SetEmergency sets Emergency field to given value.

### HasEmergency

`func (o *ClientNumber) HasEmergency() bool`

HasEmergency returns a boolean if a field has been set.

### GetFax

`func (o *ClientNumber) GetFax() bool`

GetFax returns the Fax field if non-nil, zero value otherwise.

### GetFaxOk

`func (o *ClientNumber) GetFaxOk() (*bool, bool)`

GetFaxOk returns a tuple with the Fax field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFax

`func (o *ClientNumber) SetFax(v bool)`

SetFax sets Fax field to given value.

### HasFax

`func (o *ClientNumber) HasFax() bool`

HasFax returns a boolean if a field has been set.

### GetId

`func (o *ClientNumber) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ClientNumber) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ClientNumber) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ClientNumber) HasId() bool`

HasId returns a boolean if a field has been set.

### GetNumber

`func (o *ClientNumber) GetNumber() string`

GetNumber returns the Number field if non-nil, zero value otherwise.

### GetNumberOk

`func (o *ClientNumber) GetNumberOk() (*string, bool)`

GetNumberOk returns a tuple with the Number field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumber

`func (o *ClientNumber) SetNumber(v string)`

SetNumber sets Number field to given value.

### HasNumber

`func (o *ClientNumber) HasNumber() bool`

HasNumber returns a boolean if a field has been set.

### GetOrderId

`func (o *ClientNumber) GetOrderId() string`

GetOrderId returns the OrderId field if non-nil, zero value otherwise.

### GetOrderIdOk

`func (o *ClientNumber) GetOrderIdOk() (*string, bool)`

GetOrderIdOk returns a tuple with the OrderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderId

`func (o *ClientNumber) SetOrderId(v string)`

SetOrderId sets OrderId field to given value.

### HasOrderId

`func (o *ClientNumber) HasOrderId() bool`

HasOrderId returns a boolean if a field has been set.

### GetPackage

`func (o *ClientNumber) GetPackage() NumberPrice`

GetPackage returns the Package field if non-nil, zero value otherwise.

### GetPackageOk

`func (o *ClientNumber) GetPackageOk() (*NumberPrice, bool)`

GetPackageOk returns a tuple with the Package field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackage

`func (o *ClientNumber) SetPackage(v NumberPrice)`

SetPackage sets Package field to given value.

### HasPackage

`func (o *ClientNumber) HasPackage() bool`

HasPackage returns a boolean if a field has been set.

### GetPstn

`func (o *ClientNumber) GetPstn() bool`

GetPstn returns the Pstn field if non-nil, zero value otherwise.

### GetPstnOk

`func (o *ClientNumber) GetPstnOk() (*bool, bool)`

GetPstnOk returns a tuple with the Pstn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPstn

`func (o *ClientNumber) SetPstn(v bool)`

SetPstn sets Pstn field to given value.

### HasPstn

`func (o *ClientNumber) HasPstn() bool`

HasPstn returns a boolean if a field has been set.

### GetPurchasedOn

`func (o *ClientNumber) GetPurchasedOn() string`

GetPurchasedOn returns the PurchasedOn field if non-nil, zero value otherwise.

### GetPurchasedOnOk

`func (o *ClientNumber) GetPurchasedOnOk() (*string, bool)`

GetPurchasedOnOk returns a tuple with the PurchasedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchasedOn

`func (o *ClientNumber) SetPurchasedOn(v string)`

SetPurchasedOn sets PurchasedOn field to given value.

### HasPurchasedOn

`func (o *ClientNumber) HasPurchasedOn() bool`

HasPurchasedOn returns a boolean if a field has been set.

### GetRenewalOn

`func (o *ClientNumber) GetRenewalOn() string`

GetRenewalOn returns the RenewalOn field if non-nil, zero value otherwise.

### GetRenewalOnOk

`func (o *ClientNumber) GetRenewalOnOk() (*string, bool)`

GetRenewalOnOk returns a tuple with the RenewalOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewalOn

`func (o *ClientNumber) SetRenewalOn(v string)`

SetRenewalOn sets RenewalOn field to given value.

### HasRenewalOn

`func (o *ClientNumber) HasRenewalOn() bool`

HasRenewalOn returns a boolean if a field has been set.

### GetSmsIn

`func (o *ClientNumber) GetSmsIn() bool`

GetSmsIn returns the SmsIn field if non-nil, zero value otherwise.

### GetSmsInOk

`func (o *ClientNumber) GetSmsInOk() (*bool, bool)`

GetSmsInOk returns a tuple with the SmsIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsIn

`func (o *ClientNumber) SetSmsIn(v bool)`

SetSmsIn sets SmsIn field to given value.

### HasSmsIn

`func (o *ClientNumber) HasSmsIn() bool`

HasSmsIn returns a boolean if a field has been set.

### GetSmsOut

`func (o *ClientNumber) GetSmsOut() bool`

GetSmsOut returns the SmsOut field if non-nil, zero value otherwise.

### GetSmsOutOk

`func (o *ClientNumber) GetSmsOutOk() (*bool, bool)`

GetSmsOutOk returns a tuple with the SmsOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsOut

`func (o *ClientNumber) SetSmsOut(v bool)`

SetSmsOut sets SmsOut field to given value.

### HasSmsOut

`func (o *ClientNumber) HasSmsOut() bool`

HasSmsOut returns a boolean if a field has been set.

### GetStatus

`func (o *ClientNumber) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ClientNumber) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ClientNumber) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ClientNumber) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetVoiceForwardDestination

`func (o *ClientNumber) GetVoiceForwardDestination() string`

GetVoiceForwardDestination returns the VoiceForwardDestination field if non-nil, zero value otherwise.

### GetVoiceForwardDestinationOk

`func (o *ClientNumber) GetVoiceForwardDestinationOk() (*string, bool)`

GetVoiceForwardDestinationOk returns a tuple with the VoiceForwardDestination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceForwardDestination

`func (o *ClientNumber) SetVoiceForwardDestination(v string)`

SetVoiceForwardDestination sets VoiceForwardDestination field to given value.

### HasVoiceForwardDestination

`func (o *ClientNumber) HasVoiceForwardDestination() bool`

HasVoiceForwardDestination returns a boolean if a field has been set.

### GetVoiceForwardType

`func (o *ClientNumber) GetVoiceForwardType() string`

GetVoiceForwardType returns the VoiceForwardType field if non-nil, zero value otherwise.

### GetVoiceForwardTypeOk

`func (o *ClientNumber) GetVoiceForwardTypeOk() (*string, bool)`

GetVoiceForwardTypeOk returns a tuple with the VoiceForwardType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceForwardType

`func (o *ClientNumber) SetVoiceForwardType(v string)`

SetVoiceForwardType sets VoiceForwardType field to given value.

### HasVoiceForwardType

`func (o *ClientNumber) HasVoiceForwardType() bool`

HasVoiceForwardType returns a boolean if a field has been set.

### GetVoiceIn

`func (o *ClientNumber) GetVoiceIn() bool`

GetVoiceIn returns the VoiceIn field if non-nil, zero value otherwise.

### GetVoiceInOk

`func (o *ClientNumber) GetVoiceInOk() (*bool, bool)`

GetVoiceInOk returns a tuple with the VoiceIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceIn

`func (o *ClientNumber) SetVoiceIn(v bool)`

SetVoiceIn sets VoiceIn field to given value.

### HasVoiceIn

`func (o *ClientNumber) HasVoiceIn() bool`

HasVoiceIn returns a boolean if a field has been set.

### GetVoiceOut

`func (o *ClientNumber) GetVoiceOut() bool`

GetVoiceOut returns the VoiceOut field if non-nil, zero value otherwise.

### GetVoiceOutOk

`func (o *ClientNumber) GetVoiceOutOk() (*bool, bool)`

GetVoiceOutOk returns a tuple with the VoiceOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceOut

`func (o *ClientNumber) SetVoiceOut(v bool)`

SetVoiceOut sets VoiceOut field to given value.

### HasVoiceOut

`func (o *ClientNumber) HasVoiceOut() bool`

HasVoiceOut returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


