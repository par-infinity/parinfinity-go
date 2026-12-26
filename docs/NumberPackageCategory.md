# NumberPackageCategory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CategoryId** | **string** | ID to order with. A category ID (a UUID), or for a bundle \&quot;&lt;category id&gt;__&lt;plan&gt;\&quot;, for example fc817204-79ee-4af1-b69c-1eccd8ec3935__starter_line. | 
**Nrc** | **float32** |  | 
**Mrc** | **float32** |  | 
**LandlineVoiceFee** | **float32** |  | 
**MobileVoiceFee** | **float32** |  | 
**InitialPulse** | **int32** |  | 
**IncrementalPulse** | **int32** |  | 
**SmsFee** | Pointer to **float32** | Only when &#x60;sms_out&#x60; is true. | [optional] 
**DefaultChannels** | **int32** |  | 
**VoiceIn** | **bool** |  | 
**VoiceOut** | **bool** |  | 
**SmsIn** | **bool** |  | 
**SmsOut** | **bool** |  | 
**Fax** | **bool** |  | 
**Emergency** | **bool** |  | 
**Pstn** | **bool** |  | 
**DocumentType** | **string** |  | 
**Documents** | **[]string** |  | 
**DeliveryTime** | **int32** |  | 
**ContractPeriod** | **int32** |  | 
**Bundle** | Pointer to **string** | Name of the bundle. This field and the ones below are sent only for bundles, whose category_id is \&quot;&lt;category id&gt;__&lt;plan&gt;\&quot;. | [optional] 
**IncludedMinutes** | Pointer to **int32** | Inbound minutes included per month. | [optional] 
**OveragePerMinute** | Pointer to **float32** | Price per extra minute after the included minutes, for callers in the number&#39;s own country. | [optional] 
**CallerCountryRates** | Pointer to [**[]CallerCountryRate**](CallerCountryRate.md) | Rates per extra minute, after the included minutes, for callers from other countries than the number&#39;s own, lowest rate first. Callers in the number&#39;s own country pay overage_per_minute, and so do callers from a country that is not listed when no entry holds \&quot;other\&quot;. An empty list means that every caller pays overage_per_minute. | [optional] 
**AfterMinutes** | Pointer to **string** | What happens when the included minutes are used up. \&quot;connect\&quot; &#x3D; calls go on at the extra-minute rate; \&quot;block\&quot; &#x3D; new calls are rejected until the renewal. | [optional] 
**MinimumTermMonths** | Pointer to **int32** | Minimum term in full months, paid in advance. | [optional] 
**Billing** | Pointer to **string** | Bundles are billed by calendar month. | [optional] 
**RenewalDay** | Pointer to **int32** | Day of the month on which the bundle and its minutes renew. | [optional] 
**FirstInvoice** | Pointer to **string** | What the first invoice covers. Charges count from the day the number is assigned; a difference to the day of the order is corrected on the balance. | [optional] 
**IncludedChannels** | Pointer to **int32** |  | [optional] 
**MaxChannels** | Pointer to **int32** |  | [optional] 
**Upgradeable** | Pointer to **bool** | Whether extra channels can be added. | [optional] 
**ExtraChannelNrc** | Pointer to **NullableFloat32** | One-time price per extra channel; null when channels cannot be added. | [optional] 
**ExtraChannelMrc** | Pointer to **NullableFloat32** | Monthly price per extra channel; null when channels cannot be added. | [optional] 
**IncludedFeatures** | Pointer to **[]string** |  | [optional] 

## Methods

### NewNumberPackageCategory

`func NewNumberPackageCategory(categoryId string, nrc float32, mrc float32, landlineVoiceFee float32, mobileVoiceFee float32, initialPulse int32, incrementalPulse int32, defaultChannels int32, voiceIn bool, voiceOut bool, smsIn bool, smsOut bool, fax bool, emergency bool, pstn bool, documentType string, documents []string, deliveryTime int32, contractPeriod int32, ) *NumberPackageCategory`

NewNumberPackageCategory instantiates a new NumberPackageCategory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNumberPackageCategoryWithDefaults

`func NewNumberPackageCategoryWithDefaults() *NumberPackageCategory`

NewNumberPackageCategoryWithDefaults instantiates a new NumberPackageCategory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategoryId

`func (o *NumberPackageCategory) GetCategoryId() string`

GetCategoryId returns the CategoryId field if non-nil, zero value otherwise.

### GetCategoryIdOk

`func (o *NumberPackageCategory) GetCategoryIdOk() (*string, bool)`

GetCategoryIdOk returns a tuple with the CategoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategoryId

`func (o *NumberPackageCategory) SetCategoryId(v string)`

SetCategoryId sets CategoryId field to given value.


### GetNrc

`func (o *NumberPackageCategory) GetNrc() float32`

GetNrc returns the Nrc field if non-nil, zero value otherwise.

### GetNrcOk

`func (o *NumberPackageCategory) GetNrcOk() (*float32, bool)`

GetNrcOk returns a tuple with the Nrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNrc

`func (o *NumberPackageCategory) SetNrc(v float32)`

SetNrc sets Nrc field to given value.


### GetMrc

`func (o *NumberPackageCategory) GetMrc() float32`

GetMrc returns the Mrc field if non-nil, zero value otherwise.

### GetMrcOk

`func (o *NumberPackageCategory) GetMrcOk() (*float32, bool)`

GetMrcOk returns a tuple with the Mrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMrc

`func (o *NumberPackageCategory) SetMrc(v float32)`

SetMrc sets Mrc field to given value.


### GetLandlineVoiceFee

`func (o *NumberPackageCategory) GetLandlineVoiceFee() float32`

GetLandlineVoiceFee returns the LandlineVoiceFee field if non-nil, zero value otherwise.

### GetLandlineVoiceFeeOk

`func (o *NumberPackageCategory) GetLandlineVoiceFeeOk() (*float32, bool)`

GetLandlineVoiceFeeOk returns a tuple with the LandlineVoiceFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLandlineVoiceFee

`func (o *NumberPackageCategory) SetLandlineVoiceFee(v float32)`

SetLandlineVoiceFee sets LandlineVoiceFee field to given value.


### GetMobileVoiceFee

`func (o *NumberPackageCategory) GetMobileVoiceFee() float32`

GetMobileVoiceFee returns the MobileVoiceFee field if non-nil, zero value otherwise.

### GetMobileVoiceFeeOk

`func (o *NumberPackageCategory) GetMobileVoiceFeeOk() (*float32, bool)`

GetMobileVoiceFeeOk returns a tuple with the MobileVoiceFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMobileVoiceFee

`func (o *NumberPackageCategory) SetMobileVoiceFee(v float32)`

SetMobileVoiceFee sets MobileVoiceFee field to given value.


### GetInitialPulse

`func (o *NumberPackageCategory) GetInitialPulse() int32`

GetInitialPulse returns the InitialPulse field if non-nil, zero value otherwise.

### GetInitialPulseOk

`func (o *NumberPackageCategory) GetInitialPulseOk() (*int32, bool)`

GetInitialPulseOk returns a tuple with the InitialPulse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInitialPulse

`func (o *NumberPackageCategory) SetInitialPulse(v int32)`

SetInitialPulse sets InitialPulse field to given value.


### GetIncrementalPulse

`func (o *NumberPackageCategory) GetIncrementalPulse() int32`

GetIncrementalPulse returns the IncrementalPulse field if non-nil, zero value otherwise.

### GetIncrementalPulseOk

`func (o *NumberPackageCategory) GetIncrementalPulseOk() (*int32, bool)`

GetIncrementalPulseOk returns a tuple with the IncrementalPulse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncrementalPulse

`func (o *NumberPackageCategory) SetIncrementalPulse(v int32)`

SetIncrementalPulse sets IncrementalPulse field to given value.


### GetSmsFee

`func (o *NumberPackageCategory) GetSmsFee() float32`

GetSmsFee returns the SmsFee field if non-nil, zero value otherwise.

### GetSmsFeeOk

`func (o *NumberPackageCategory) GetSmsFeeOk() (*float32, bool)`

GetSmsFeeOk returns a tuple with the SmsFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsFee

`func (o *NumberPackageCategory) SetSmsFee(v float32)`

SetSmsFee sets SmsFee field to given value.

### HasSmsFee

`func (o *NumberPackageCategory) HasSmsFee() bool`

HasSmsFee returns a boolean if a field has been set.

### GetDefaultChannels

`func (o *NumberPackageCategory) GetDefaultChannels() int32`

GetDefaultChannels returns the DefaultChannels field if non-nil, zero value otherwise.

### GetDefaultChannelsOk

`func (o *NumberPackageCategory) GetDefaultChannelsOk() (*int32, bool)`

GetDefaultChannelsOk returns a tuple with the DefaultChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultChannels

`func (o *NumberPackageCategory) SetDefaultChannels(v int32)`

SetDefaultChannels sets DefaultChannels field to given value.


### GetVoiceIn

`func (o *NumberPackageCategory) GetVoiceIn() bool`

GetVoiceIn returns the VoiceIn field if non-nil, zero value otherwise.

### GetVoiceInOk

`func (o *NumberPackageCategory) GetVoiceInOk() (*bool, bool)`

GetVoiceInOk returns a tuple with the VoiceIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceIn

`func (o *NumberPackageCategory) SetVoiceIn(v bool)`

SetVoiceIn sets VoiceIn field to given value.


### GetVoiceOut

`func (o *NumberPackageCategory) GetVoiceOut() bool`

GetVoiceOut returns the VoiceOut field if non-nil, zero value otherwise.

### GetVoiceOutOk

`func (o *NumberPackageCategory) GetVoiceOutOk() (*bool, bool)`

GetVoiceOutOk returns a tuple with the VoiceOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoiceOut

`func (o *NumberPackageCategory) SetVoiceOut(v bool)`

SetVoiceOut sets VoiceOut field to given value.


### GetSmsIn

`func (o *NumberPackageCategory) GetSmsIn() bool`

GetSmsIn returns the SmsIn field if non-nil, zero value otherwise.

### GetSmsInOk

`func (o *NumberPackageCategory) GetSmsInOk() (*bool, bool)`

GetSmsInOk returns a tuple with the SmsIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsIn

`func (o *NumberPackageCategory) SetSmsIn(v bool)`

SetSmsIn sets SmsIn field to given value.


### GetSmsOut

`func (o *NumberPackageCategory) GetSmsOut() bool`

GetSmsOut returns the SmsOut field if non-nil, zero value otherwise.

### GetSmsOutOk

`func (o *NumberPackageCategory) GetSmsOutOk() (*bool, bool)`

GetSmsOutOk returns a tuple with the SmsOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmsOut

`func (o *NumberPackageCategory) SetSmsOut(v bool)`

SetSmsOut sets SmsOut field to given value.


### GetFax

`func (o *NumberPackageCategory) GetFax() bool`

GetFax returns the Fax field if non-nil, zero value otherwise.

### GetFaxOk

`func (o *NumberPackageCategory) GetFaxOk() (*bool, bool)`

GetFaxOk returns a tuple with the Fax field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFax

`func (o *NumberPackageCategory) SetFax(v bool)`

SetFax sets Fax field to given value.


### GetEmergency

`func (o *NumberPackageCategory) GetEmergency() bool`

GetEmergency returns the Emergency field if non-nil, zero value otherwise.

### GetEmergencyOk

`func (o *NumberPackageCategory) GetEmergencyOk() (*bool, bool)`

GetEmergencyOk returns a tuple with the Emergency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmergency

`func (o *NumberPackageCategory) SetEmergency(v bool)`

SetEmergency sets Emergency field to given value.


### GetPstn

`func (o *NumberPackageCategory) GetPstn() bool`

GetPstn returns the Pstn field if non-nil, zero value otherwise.

### GetPstnOk

`func (o *NumberPackageCategory) GetPstnOk() (*bool, bool)`

GetPstnOk returns a tuple with the Pstn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPstn

`func (o *NumberPackageCategory) SetPstn(v bool)`

SetPstn sets Pstn field to given value.


### GetDocumentType

`func (o *NumberPackageCategory) GetDocumentType() string`

GetDocumentType returns the DocumentType field if non-nil, zero value otherwise.

### GetDocumentTypeOk

`func (o *NumberPackageCategory) GetDocumentTypeOk() (*string, bool)`

GetDocumentTypeOk returns a tuple with the DocumentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocumentType

`func (o *NumberPackageCategory) SetDocumentType(v string)`

SetDocumentType sets DocumentType field to given value.


### GetDocuments

`func (o *NumberPackageCategory) GetDocuments() []string`

GetDocuments returns the Documents field if non-nil, zero value otherwise.

### GetDocumentsOk

`func (o *NumberPackageCategory) GetDocumentsOk() (*[]string, bool)`

GetDocumentsOk returns a tuple with the Documents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocuments

`func (o *NumberPackageCategory) SetDocuments(v []string)`

SetDocuments sets Documents field to given value.


### GetDeliveryTime

`func (o *NumberPackageCategory) GetDeliveryTime() int32`

GetDeliveryTime returns the DeliveryTime field if non-nil, zero value otherwise.

### GetDeliveryTimeOk

`func (o *NumberPackageCategory) GetDeliveryTimeOk() (*int32, bool)`

GetDeliveryTimeOk returns a tuple with the DeliveryTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryTime

`func (o *NumberPackageCategory) SetDeliveryTime(v int32)`

SetDeliveryTime sets DeliveryTime field to given value.


### GetContractPeriod

`func (o *NumberPackageCategory) GetContractPeriod() int32`

GetContractPeriod returns the ContractPeriod field if non-nil, zero value otherwise.

### GetContractPeriodOk

`func (o *NumberPackageCategory) GetContractPeriodOk() (*int32, bool)`

GetContractPeriodOk returns a tuple with the ContractPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContractPeriod

`func (o *NumberPackageCategory) SetContractPeriod(v int32)`

SetContractPeriod sets ContractPeriod field to given value.


### GetBundle

`func (o *NumberPackageCategory) GetBundle() string`

GetBundle returns the Bundle field if non-nil, zero value otherwise.

### GetBundleOk

`func (o *NumberPackageCategory) GetBundleOk() (*string, bool)`

GetBundleOk returns a tuple with the Bundle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBundle

`func (o *NumberPackageCategory) SetBundle(v string)`

SetBundle sets Bundle field to given value.

### HasBundle

`func (o *NumberPackageCategory) HasBundle() bool`

HasBundle returns a boolean if a field has been set.

### GetIncludedMinutes

`func (o *NumberPackageCategory) GetIncludedMinutes() int32`

GetIncludedMinutes returns the IncludedMinutes field if non-nil, zero value otherwise.

### GetIncludedMinutesOk

`func (o *NumberPackageCategory) GetIncludedMinutesOk() (*int32, bool)`

GetIncludedMinutesOk returns a tuple with the IncludedMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedMinutes

`func (o *NumberPackageCategory) SetIncludedMinutes(v int32)`

SetIncludedMinutes sets IncludedMinutes field to given value.

### HasIncludedMinutes

`func (o *NumberPackageCategory) HasIncludedMinutes() bool`

HasIncludedMinutes returns a boolean if a field has been set.

### GetOveragePerMinute

`func (o *NumberPackageCategory) GetOveragePerMinute() float32`

GetOveragePerMinute returns the OveragePerMinute field if non-nil, zero value otherwise.

### GetOveragePerMinuteOk

`func (o *NumberPackageCategory) GetOveragePerMinuteOk() (*float32, bool)`

GetOveragePerMinuteOk returns a tuple with the OveragePerMinute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOveragePerMinute

`func (o *NumberPackageCategory) SetOveragePerMinute(v float32)`

SetOveragePerMinute sets OveragePerMinute field to given value.

### HasOveragePerMinute

`func (o *NumberPackageCategory) HasOveragePerMinute() bool`

HasOveragePerMinute returns a boolean if a field has been set.

### GetCallerCountryRates

`func (o *NumberPackageCategory) GetCallerCountryRates() []CallerCountryRate`

GetCallerCountryRates returns the CallerCountryRates field if non-nil, zero value otherwise.

### GetCallerCountryRatesOk

`func (o *NumberPackageCategory) GetCallerCountryRatesOk() (*[]CallerCountryRate, bool)`

GetCallerCountryRatesOk returns a tuple with the CallerCountryRates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallerCountryRates

`func (o *NumberPackageCategory) SetCallerCountryRates(v []CallerCountryRate)`

SetCallerCountryRates sets CallerCountryRates field to given value.

### HasCallerCountryRates

`func (o *NumberPackageCategory) HasCallerCountryRates() bool`

HasCallerCountryRates returns a boolean if a field has been set.

### GetAfterMinutes

`func (o *NumberPackageCategory) GetAfterMinutes() string`

GetAfterMinutes returns the AfterMinutes field if non-nil, zero value otherwise.

### GetAfterMinutesOk

`func (o *NumberPackageCategory) GetAfterMinutesOk() (*string, bool)`

GetAfterMinutesOk returns a tuple with the AfterMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAfterMinutes

`func (o *NumberPackageCategory) SetAfterMinutes(v string)`

SetAfterMinutes sets AfterMinutes field to given value.

### HasAfterMinutes

`func (o *NumberPackageCategory) HasAfterMinutes() bool`

HasAfterMinutes returns a boolean if a field has been set.

### GetMinimumTermMonths

`func (o *NumberPackageCategory) GetMinimumTermMonths() int32`

GetMinimumTermMonths returns the MinimumTermMonths field if non-nil, zero value otherwise.

### GetMinimumTermMonthsOk

`func (o *NumberPackageCategory) GetMinimumTermMonthsOk() (*int32, bool)`

GetMinimumTermMonthsOk returns a tuple with the MinimumTermMonths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumTermMonths

`func (o *NumberPackageCategory) SetMinimumTermMonths(v int32)`

SetMinimumTermMonths sets MinimumTermMonths field to given value.

### HasMinimumTermMonths

`func (o *NumberPackageCategory) HasMinimumTermMonths() bool`

HasMinimumTermMonths returns a boolean if a field has been set.

### GetBilling

`func (o *NumberPackageCategory) GetBilling() string`

GetBilling returns the Billing field if non-nil, zero value otherwise.

### GetBillingOk

`func (o *NumberPackageCategory) GetBillingOk() (*string, bool)`

GetBillingOk returns a tuple with the Billing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBilling

`func (o *NumberPackageCategory) SetBilling(v string)`

SetBilling sets Billing field to given value.

### HasBilling

`func (o *NumberPackageCategory) HasBilling() bool`

HasBilling returns a boolean if a field has been set.

### GetRenewalDay

`func (o *NumberPackageCategory) GetRenewalDay() int32`

GetRenewalDay returns the RenewalDay field if non-nil, zero value otherwise.

### GetRenewalDayOk

`func (o *NumberPackageCategory) GetRenewalDayOk() (*int32, bool)`

GetRenewalDayOk returns a tuple with the RenewalDay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRenewalDay

`func (o *NumberPackageCategory) SetRenewalDay(v int32)`

SetRenewalDay sets RenewalDay field to given value.

### HasRenewalDay

`func (o *NumberPackageCategory) HasRenewalDay() bool`

HasRenewalDay returns a boolean if a field has been set.

### GetFirstInvoice

`func (o *NumberPackageCategory) GetFirstInvoice() string`

GetFirstInvoice returns the FirstInvoice field if non-nil, zero value otherwise.

### GetFirstInvoiceOk

`func (o *NumberPackageCategory) GetFirstInvoiceOk() (*string, bool)`

GetFirstInvoiceOk returns a tuple with the FirstInvoice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstInvoice

`func (o *NumberPackageCategory) SetFirstInvoice(v string)`

SetFirstInvoice sets FirstInvoice field to given value.

### HasFirstInvoice

`func (o *NumberPackageCategory) HasFirstInvoice() bool`

HasFirstInvoice returns a boolean if a field has been set.

### GetIncludedChannels

`func (o *NumberPackageCategory) GetIncludedChannels() int32`

GetIncludedChannels returns the IncludedChannels field if non-nil, zero value otherwise.

### GetIncludedChannelsOk

`func (o *NumberPackageCategory) GetIncludedChannelsOk() (*int32, bool)`

GetIncludedChannelsOk returns a tuple with the IncludedChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedChannels

`func (o *NumberPackageCategory) SetIncludedChannels(v int32)`

SetIncludedChannels sets IncludedChannels field to given value.

### HasIncludedChannels

`func (o *NumberPackageCategory) HasIncludedChannels() bool`

HasIncludedChannels returns a boolean if a field has been set.

### GetMaxChannels

`func (o *NumberPackageCategory) GetMaxChannels() int32`

GetMaxChannels returns the MaxChannels field if non-nil, zero value otherwise.

### GetMaxChannelsOk

`func (o *NumberPackageCategory) GetMaxChannelsOk() (*int32, bool)`

GetMaxChannelsOk returns a tuple with the MaxChannels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxChannels

`func (o *NumberPackageCategory) SetMaxChannels(v int32)`

SetMaxChannels sets MaxChannels field to given value.

### HasMaxChannels

`func (o *NumberPackageCategory) HasMaxChannels() bool`

HasMaxChannels returns a boolean if a field has been set.

### GetUpgradeable

`func (o *NumberPackageCategory) GetUpgradeable() bool`

GetUpgradeable returns the Upgradeable field if non-nil, zero value otherwise.

### GetUpgradeableOk

`func (o *NumberPackageCategory) GetUpgradeableOk() (*bool, bool)`

GetUpgradeableOk returns a tuple with the Upgradeable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgradeable

`func (o *NumberPackageCategory) SetUpgradeable(v bool)`

SetUpgradeable sets Upgradeable field to given value.

### HasUpgradeable

`func (o *NumberPackageCategory) HasUpgradeable() bool`

HasUpgradeable returns a boolean if a field has been set.

### GetExtraChannelNrc

`func (o *NumberPackageCategory) GetExtraChannelNrc() float32`

GetExtraChannelNrc returns the ExtraChannelNrc field if non-nil, zero value otherwise.

### GetExtraChannelNrcOk

`func (o *NumberPackageCategory) GetExtraChannelNrcOk() (*float32, bool)`

GetExtraChannelNrcOk returns a tuple with the ExtraChannelNrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtraChannelNrc

`func (o *NumberPackageCategory) SetExtraChannelNrc(v float32)`

SetExtraChannelNrc sets ExtraChannelNrc field to given value.

### HasExtraChannelNrc

`func (o *NumberPackageCategory) HasExtraChannelNrc() bool`

HasExtraChannelNrc returns a boolean if a field has been set.

### SetExtraChannelNrcNil

`func (o *NumberPackageCategory) SetExtraChannelNrcNil(b bool)`

 SetExtraChannelNrcNil sets the value for ExtraChannelNrc to be an explicit nil

### UnsetExtraChannelNrc
`func (o *NumberPackageCategory) UnsetExtraChannelNrc()`

UnsetExtraChannelNrc ensures that no value is present for ExtraChannelNrc, not even an explicit nil
### GetExtraChannelMrc

`func (o *NumberPackageCategory) GetExtraChannelMrc() float32`

GetExtraChannelMrc returns the ExtraChannelMrc field if non-nil, zero value otherwise.

### GetExtraChannelMrcOk

`func (o *NumberPackageCategory) GetExtraChannelMrcOk() (*float32, bool)`

GetExtraChannelMrcOk returns a tuple with the ExtraChannelMrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtraChannelMrc

`func (o *NumberPackageCategory) SetExtraChannelMrc(v float32)`

SetExtraChannelMrc sets ExtraChannelMrc field to given value.

### HasExtraChannelMrc

`func (o *NumberPackageCategory) HasExtraChannelMrc() bool`

HasExtraChannelMrc returns a boolean if a field has been set.

### SetExtraChannelMrcNil

`func (o *NumberPackageCategory) SetExtraChannelMrcNil(b bool)`

 SetExtraChannelMrcNil sets the value for ExtraChannelMrc to be an explicit nil

### UnsetExtraChannelMrc
`func (o *NumberPackageCategory) UnsetExtraChannelMrc()`

UnsetExtraChannelMrc ensures that no value is present for ExtraChannelMrc, not even an explicit nil
### GetIncludedFeatures

`func (o *NumberPackageCategory) GetIncludedFeatures() []string`

GetIncludedFeatures returns the IncludedFeatures field if non-nil, zero value otherwise.

### GetIncludedFeaturesOk

`func (o *NumberPackageCategory) GetIncludedFeaturesOk() (*[]string, bool)`

GetIncludedFeaturesOk returns a tuple with the IncludedFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedFeatures

`func (o *NumberPackageCategory) SetIncludedFeatures(v []string)`

SetIncludedFeatures sets IncludedFeatures field to given value.

### HasIncludedFeatures

`func (o *NumberPackageCategory) HasIncludedFeatures() bool`

HasIncludedFeatures returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


