# SmsStatusItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MessageId** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** | &#x60;ESME_ROK&#x60; once the operator accepted the message; after the delivery receipt, the final result: &#x60;DELIVRD&#x60;, &#x60;UNDELIV&#x60;, &#x60;REJECTD&#x60;, &#x60;EXPIRED&#x60;, &#x60;DELETED&#x60; or &#x60;UNKNOWN&#x60; (also in &#x60;delivery_report.status&#x60;). Other &#x60;ESME_…&#x60; values: refused when submitted.  | [optional] 
**From** | Pointer to **string** |  | [optional] 
**To** | Pointer to **string** |  | [optional] 
**Country** | Pointer to **string** |  | [optional] 
**CountryCode** | Pointer to **string** |  | [optional] 
**MessageCount** | Pointer to **string** |  | [optional] 
**Direction** | Pointer to **string** |  | [optional] 
**SentAt** | Pointer to **time.Time** |  | [optional] 
**DeliveryReport** | Pointer to [**SmsStatusItemDeliveryReport**](SmsStatusItemDeliveryReport.md) |  | [optional] 

## Methods

### NewSmsStatusItem

`func NewSmsStatusItem() *SmsStatusItem`

NewSmsStatusItem instantiates a new SmsStatusItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSmsStatusItemWithDefaults

`func NewSmsStatusItemWithDefaults() *SmsStatusItem`

NewSmsStatusItemWithDefaults instantiates a new SmsStatusItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessageId

`func (o *SmsStatusItem) GetMessageId() string`

GetMessageId returns the MessageId field if non-nil, zero value otherwise.

### GetMessageIdOk

`func (o *SmsStatusItem) GetMessageIdOk() (*string, bool)`

GetMessageIdOk returns a tuple with the MessageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageId

`func (o *SmsStatusItem) SetMessageId(v string)`

SetMessageId sets MessageId field to given value.

### HasMessageId

`func (o *SmsStatusItem) HasMessageId() bool`

HasMessageId returns a boolean if a field has been set.

### GetStatus

`func (o *SmsStatusItem) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SmsStatusItem) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SmsStatusItem) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SmsStatusItem) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetFrom

`func (o *SmsStatusItem) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *SmsStatusItem) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *SmsStatusItem) SetFrom(v string)`

SetFrom sets From field to given value.

### HasFrom

`func (o *SmsStatusItem) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetTo

`func (o *SmsStatusItem) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *SmsStatusItem) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *SmsStatusItem) SetTo(v string)`

SetTo sets To field to given value.

### HasTo

`func (o *SmsStatusItem) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetCountry

`func (o *SmsStatusItem) GetCountry() string`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *SmsStatusItem) GetCountryOk() (*string, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *SmsStatusItem) SetCountry(v string)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *SmsStatusItem) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetCountryCode

`func (o *SmsStatusItem) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *SmsStatusItem) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *SmsStatusItem) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *SmsStatusItem) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetMessageCount

`func (o *SmsStatusItem) GetMessageCount() string`

GetMessageCount returns the MessageCount field if non-nil, zero value otherwise.

### GetMessageCountOk

`func (o *SmsStatusItem) GetMessageCountOk() (*string, bool)`

GetMessageCountOk returns a tuple with the MessageCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageCount

`func (o *SmsStatusItem) SetMessageCount(v string)`

SetMessageCount sets MessageCount field to given value.

### HasMessageCount

`func (o *SmsStatusItem) HasMessageCount() bool`

HasMessageCount returns a boolean if a field has been set.

### GetDirection

`func (o *SmsStatusItem) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *SmsStatusItem) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *SmsStatusItem) SetDirection(v string)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *SmsStatusItem) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetSentAt

`func (o *SmsStatusItem) GetSentAt() time.Time`

GetSentAt returns the SentAt field if non-nil, zero value otherwise.

### GetSentAtOk

`func (o *SmsStatusItem) GetSentAtOk() (*time.Time, bool)`

GetSentAtOk returns a tuple with the SentAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentAt

`func (o *SmsStatusItem) SetSentAt(v time.Time)`

SetSentAt sets SentAt field to given value.

### HasSentAt

`func (o *SmsStatusItem) HasSentAt() bool`

HasSentAt returns a boolean if a field has been set.

### GetDeliveryReport

`func (o *SmsStatusItem) GetDeliveryReport() SmsStatusItemDeliveryReport`

GetDeliveryReport returns the DeliveryReport field if non-nil, zero value otherwise.

### GetDeliveryReportOk

`func (o *SmsStatusItem) GetDeliveryReportOk() (*SmsStatusItemDeliveryReport, bool)`

GetDeliveryReportOk returns a tuple with the DeliveryReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveryReport

`func (o *SmsStatusItem) SetDeliveryReport(v SmsStatusItemDeliveryReport)`

SetDeliveryReport sets DeliveryReport field to given value.

### HasDeliveryReport

`func (o *SmsStatusItem) HasDeliveryReport() bool`

HasDeliveryReport returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


