# VoiceCallRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DetectedCallerid** | Pointer to **string** | Caller number. Present on normalized current and legacy records. | [optional] 
**Caller** | Pointer to **string** | Caller number on records that have not been normalized. | [optional] 
**InCallee** | Pointer to **string** | Called number. Present on normalized current and legacy records. | [optional] 
**Callee** | Pointer to **string** | Called number on records that have not been normalized. | [optional] 
**SrcIp** | Pointer to **string** | IP address on your side of the call. Empty when not known. | [optional] 
**ClientIp** | Pointer to **string** | Same as &#x60;src_ip&#x60; (legacy voice accounts only). | [optional] 
**Codec** | Pointer to **string** |  | [optional] 
**Client** | Pointer to **string** |  | [optional] 
**ClientAccount** | Pointer to **string** |  | [optional] 
**CountryCode** | Pointer to **string** |  | [optional] 
**AreaCode** | Pointer to **string** |  | [optional] 
**Areacode** | Pointer to **string** | Legacy form of &#x60;area_code&#x60;. | [optional] 
**Country** | Pointer to **string** |  | [optional] 
**StartTime** | Pointer to **time.Time** |  | [optional] 
**AnswerTime** | Pointer to **NullableTime** |  | [optional] 
**EndTime** | Pointer to **time.Time** |  | [optional] 
**CallDuration** | Pointer to **float32** |  | [optional] 
**ClientChargedDuration** | Pointer to **float32** |  | [optional] 
**ClientCharges** | Pointer to **float64** |  | [optional] 
**Extension** | Pointer to **string** |  | [optional] 
**FailReason** | Pointer to [**VoiceCallRecordFailReason**](VoiceCallRecordFailReason.md) |  | [optional] 
**TerminationReason** | Pointer to [**VoiceCallRecordTerminationReason**](VoiceCallRecordTerminationReason.md) |  | [optional] 
**HangupSide** | Pointer to **string** |  | [optional] 
**Direction** | Pointer to **string** |  | [optional] 
**CallDirection** | Pointer to **string** |  | [optional] 
**CalleeType** | Pointer to [**VoiceCallRecordCalleeType**](VoiceCallRecordCalleeType.md) |  | [optional] 
**CallId** | Pointer to **string** | Switch call ID (current voice accounts). Use it with &#x60;GET /call/recording/{call_id}/&#x60; to download the call&#39;s recording.  | [optional] 
**Recording** | Pointer to **bool** | &#x60;true&#x60; if the call was recorded (an answered call on your PBX). Download it with &#x60;GET /call/recording/{call_id}/&#x60;; right after the call it may answer \&quot;Recording not ready yet\&quot; for a few seconds. Always &#x60;false&#x60; for legacy voice accounts.  | [optional] 

## Methods

### NewVoiceCallRecord

`func NewVoiceCallRecord() *VoiceCallRecord`

NewVoiceCallRecord instantiates a new VoiceCallRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVoiceCallRecordWithDefaults

`func NewVoiceCallRecordWithDefaults() *VoiceCallRecord`

NewVoiceCallRecordWithDefaults instantiates a new VoiceCallRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDetectedCallerid

`func (o *VoiceCallRecord) GetDetectedCallerid() string`

GetDetectedCallerid returns the DetectedCallerid field if non-nil, zero value otherwise.

### GetDetectedCalleridOk

`func (o *VoiceCallRecord) GetDetectedCalleridOk() (*string, bool)`

GetDetectedCalleridOk returns a tuple with the DetectedCallerid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetectedCallerid

`func (o *VoiceCallRecord) SetDetectedCallerid(v string)`

SetDetectedCallerid sets DetectedCallerid field to given value.

### HasDetectedCallerid

`func (o *VoiceCallRecord) HasDetectedCallerid() bool`

HasDetectedCallerid returns a boolean if a field has been set.

### GetCaller

`func (o *VoiceCallRecord) GetCaller() string`

GetCaller returns the Caller field if non-nil, zero value otherwise.

### GetCallerOk

`func (o *VoiceCallRecord) GetCallerOk() (*string, bool)`

GetCallerOk returns a tuple with the Caller field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaller

`func (o *VoiceCallRecord) SetCaller(v string)`

SetCaller sets Caller field to given value.

### HasCaller

`func (o *VoiceCallRecord) HasCaller() bool`

HasCaller returns a boolean if a field has been set.

### GetInCallee

`func (o *VoiceCallRecord) GetInCallee() string`

GetInCallee returns the InCallee field if non-nil, zero value otherwise.

### GetInCalleeOk

`func (o *VoiceCallRecord) GetInCalleeOk() (*string, bool)`

GetInCalleeOk returns a tuple with the InCallee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInCallee

`func (o *VoiceCallRecord) SetInCallee(v string)`

SetInCallee sets InCallee field to given value.

### HasInCallee

`func (o *VoiceCallRecord) HasInCallee() bool`

HasInCallee returns a boolean if a field has been set.

### GetCallee

`func (o *VoiceCallRecord) GetCallee() string`

GetCallee returns the Callee field if non-nil, zero value otherwise.

### GetCalleeOk

`func (o *VoiceCallRecord) GetCalleeOk() (*string, bool)`

GetCalleeOk returns a tuple with the Callee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallee

`func (o *VoiceCallRecord) SetCallee(v string)`

SetCallee sets Callee field to given value.

### HasCallee

`func (o *VoiceCallRecord) HasCallee() bool`

HasCallee returns a boolean if a field has been set.

### GetSrcIp

`func (o *VoiceCallRecord) GetSrcIp() string`

GetSrcIp returns the SrcIp field if non-nil, zero value otherwise.

### GetSrcIpOk

`func (o *VoiceCallRecord) GetSrcIpOk() (*string, bool)`

GetSrcIpOk returns a tuple with the SrcIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSrcIp

`func (o *VoiceCallRecord) SetSrcIp(v string)`

SetSrcIp sets SrcIp field to given value.

### HasSrcIp

`func (o *VoiceCallRecord) HasSrcIp() bool`

HasSrcIp returns a boolean if a field has been set.

### GetClientIp

`func (o *VoiceCallRecord) GetClientIp() string`

GetClientIp returns the ClientIp field if non-nil, zero value otherwise.

### GetClientIpOk

`func (o *VoiceCallRecord) GetClientIpOk() (*string, bool)`

GetClientIpOk returns a tuple with the ClientIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIp

`func (o *VoiceCallRecord) SetClientIp(v string)`

SetClientIp sets ClientIp field to given value.

### HasClientIp

`func (o *VoiceCallRecord) HasClientIp() bool`

HasClientIp returns a boolean if a field has been set.

### GetCodec

`func (o *VoiceCallRecord) GetCodec() string`

GetCodec returns the Codec field if non-nil, zero value otherwise.

### GetCodecOk

`func (o *VoiceCallRecord) GetCodecOk() (*string, bool)`

GetCodecOk returns a tuple with the Codec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodec

`func (o *VoiceCallRecord) SetCodec(v string)`

SetCodec sets Codec field to given value.

### HasCodec

`func (o *VoiceCallRecord) HasCodec() bool`

HasCodec returns a boolean if a field has been set.

### GetClient

`func (o *VoiceCallRecord) GetClient() string`

GetClient returns the Client field if non-nil, zero value otherwise.

### GetClientOk

`func (o *VoiceCallRecord) GetClientOk() (*string, bool)`

GetClientOk returns a tuple with the Client field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClient

`func (o *VoiceCallRecord) SetClient(v string)`

SetClient sets Client field to given value.

### HasClient

`func (o *VoiceCallRecord) HasClient() bool`

HasClient returns a boolean if a field has been set.

### GetClientAccount

`func (o *VoiceCallRecord) GetClientAccount() string`

GetClientAccount returns the ClientAccount field if non-nil, zero value otherwise.

### GetClientAccountOk

`func (o *VoiceCallRecord) GetClientAccountOk() (*string, bool)`

GetClientAccountOk returns a tuple with the ClientAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientAccount

`func (o *VoiceCallRecord) SetClientAccount(v string)`

SetClientAccount sets ClientAccount field to given value.

### HasClientAccount

`func (o *VoiceCallRecord) HasClientAccount() bool`

HasClientAccount returns a boolean if a field has been set.

### GetCountryCode

`func (o *VoiceCallRecord) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *VoiceCallRecord) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *VoiceCallRecord) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *VoiceCallRecord) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.

### GetAreaCode

`func (o *VoiceCallRecord) GetAreaCode() string`

GetAreaCode returns the AreaCode field if non-nil, zero value otherwise.

### GetAreaCodeOk

`func (o *VoiceCallRecord) GetAreaCodeOk() (*string, bool)`

GetAreaCodeOk returns a tuple with the AreaCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAreaCode

`func (o *VoiceCallRecord) SetAreaCode(v string)`

SetAreaCode sets AreaCode field to given value.

### HasAreaCode

`func (o *VoiceCallRecord) HasAreaCode() bool`

HasAreaCode returns a boolean if a field has been set.

### GetAreacode

`func (o *VoiceCallRecord) GetAreacode() string`

GetAreacode returns the Areacode field if non-nil, zero value otherwise.

### GetAreacodeOk

`func (o *VoiceCallRecord) GetAreacodeOk() (*string, bool)`

GetAreacodeOk returns a tuple with the Areacode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAreacode

`func (o *VoiceCallRecord) SetAreacode(v string)`

SetAreacode sets Areacode field to given value.

### HasAreacode

`func (o *VoiceCallRecord) HasAreacode() bool`

HasAreacode returns a boolean if a field has been set.

### GetCountry

`func (o *VoiceCallRecord) GetCountry() string`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *VoiceCallRecord) GetCountryOk() (*string, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *VoiceCallRecord) SetCountry(v string)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *VoiceCallRecord) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### GetStartTime

`func (o *VoiceCallRecord) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *VoiceCallRecord) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *VoiceCallRecord) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *VoiceCallRecord) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.

### GetAnswerTime

`func (o *VoiceCallRecord) GetAnswerTime() time.Time`

GetAnswerTime returns the AnswerTime field if non-nil, zero value otherwise.

### GetAnswerTimeOk

`func (o *VoiceCallRecord) GetAnswerTimeOk() (*time.Time, bool)`

GetAnswerTimeOk returns a tuple with the AnswerTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnswerTime

`func (o *VoiceCallRecord) SetAnswerTime(v time.Time)`

SetAnswerTime sets AnswerTime field to given value.

### HasAnswerTime

`func (o *VoiceCallRecord) HasAnswerTime() bool`

HasAnswerTime returns a boolean if a field has been set.

### SetAnswerTimeNil

`func (o *VoiceCallRecord) SetAnswerTimeNil(b bool)`

 SetAnswerTimeNil sets the value for AnswerTime to be an explicit nil

### UnsetAnswerTime
`func (o *VoiceCallRecord) UnsetAnswerTime()`

UnsetAnswerTime ensures that no value is present for AnswerTime, not even an explicit nil
### GetEndTime

`func (o *VoiceCallRecord) GetEndTime() time.Time`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *VoiceCallRecord) GetEndTimeOk() (*time.Time, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *VoiceCallRecord) SetEndTime(v time.Time)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *VoiceCallRecord) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetCallDuration

`func (o *VoiceCallRecord) GetCallDuration() float32`

GetCallDuration returns the CallDuration field if non-nil, zero value otherwise.

### GetCallDurationOk

`func (o *VoiceCallRecord) GetCallDurationOk() (*float32, bool)`

GetCallDurationOk returns a tuple with the CallDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallDuration

`func (o *VoiceCallRecord) SetCallDuration(v float32)`

SetCallDuration sets CallDuration field to given value.

### HasCallDuration

`func (o *VoiceCallRecord) HasCallDuration() bool`

HasCallDuration returns a boolean if a field has been set.

### GetClientChargedDuration

`func (o *VoiceCallRecord) GetClientChargedDuration() float32`

GetClientChargedDuration returns the ClientChargedDuration field if non-nil, zero value otherwise.

### GetClientChargedDurationOk

`func (o *VoiceCallRecord) GetClientChargedDurationOk() (*float32, bool)`

GetClientChargedDurationOk returns a tuple with the ClientChargedDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientChargedDuration

`func (o *VoiceCallRecord) SetClientChargedDuration(v float32)`

SetClientChargedDuration sets ClientChargedDuration field to given value.

### HasClientChargedDuration

`func (o *VoiceCallRecord) HasClientChargedDuration() bool`

HasClientChargedDuration returns a boolean if a field has been set.

### GetClientCharges

`func (o *VoiceCallRecord) GetClientCharges() float64`

GetClientCharges returns the ClientCharges field if non-nil, zero value otherwise.

### GetClientChargesOk

`func (o *VoiceCallRecord) GetClientChargesOk() (*float64, bool)`

GetClientChargesOk returns a tuple with the ClientCharges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCharges

`func (o *VoiceCallRecord) SetClientCharges(v float64)`

SetClientCharges sets ClientCharges field to given value.

### HasClientCharges

`func (o *VoiceCallRecord) HasClientCharges() bool`

HasClientCharges returns a boolean if a field has been set.

### GetExtension

`func (o *VoiceCallRecord) GetExtension() string`

GetExtension returns the Extension field if non-nil, zero value otherwise.

### GetExtensionOk

`func (o *VoiceCallRecord) GetExtensionOk() (*string, bool)`

GetExtensionOk returns a tuple with the Extension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtension

`func (o *VoiceCallRecord) SetExtension(v string)`

SetExtension sets Extension field to given value.

### HasExtension

`func (o *VoiceCallRecord) HasExtension() bool`

HasExtension returns a boolean if a field has been set.

### GetFailReason

`func (o *VoiceCallRecord) GetFailReason() VoiceCallRecordFailReason`

GetFailReason returns the FailReason field if non-nil, zero value otherwise.

### GetFailReasonOk

`func (o *VoiceCallRecord) GetFailReasonOk() (*VoiceCallRecordFailReason, bool)`

GetFailReasonOk returns a tuple with the FailReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailReason

`func (o *VoiceCallRecord) SetFailReason(v VoiceCallRecordFailReason)`

SetFailReason sets FailReason field to given value.

### HasFailReason

`func (o *VoiceCallRecord) HasFailReason() bool`

HasFailReason returns a boolean if a field has been set.

### GetTerminationReason

`func (o *VoiceCallRecord) GetTerminationReason() VoiceCallRecordTerminationReason`

GetTerminationReason returns the TerminationReason field if non-nil, zero value otherwise.

### GetTerminationReasonOk

`func (o *VoiceCallRecord) GetTerminationReasonOk() (*VoiceCallRecordTerminationReason, bool)`

GetTerminationReasonOk returns a tuple with the TerminationReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerminationReason

`func (o *VoiceCallRecord) SetTerminationReason(v VoiceCallRecordTerminationReason)`

SetTerminationReason sets TerminationReason field to given value.

### HasTerminationReason

`func (o *VoiceCallRecord) HasTerminationReason() bool`

HasTerminationReason returns a boolean if a field has been set.

### GetHangupSide

`func (o *VoiceCallRecord) GetHangupSide() string`

GetHangupSide returns the HangupSide field if non-nil, zero value otherwise.

### GetHangupSideOk

`func (o *VoiceCallRecord) GetHangupSideOk() (*string, bool)`

GetHangupSideOk returns a tuple with the HangupSide field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHangupSide

`func (o *VoiceCallRecord) SetHangupSide(v string)`

SetHangupSide sets HangupSide field to given value.

### HasHangupSide

`func (o *VoiceCallRecord) HasHangupSide() bool`

HasHangupSide returns a boolean if a field has been set.

### GetDirection

`func (o *VoiceCallRecord) GetDirection() string`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *VoiceCallRecord) GetDirectionOk() (*string, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *VoiceCallRecord) SetDirection(v string)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *VoiceCallRecord) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetCallDirection

`func (o *VoiceCallRecord) GetCallDirection() string`

GetCallDirection returns the CallDirection field if non-nil, zero value otherwise.

### GetCallDirectionOk

`func (o *VoiceCallRecord) GetCallDirectionOk() (*string, bool)`

GetCallDirectionOk returns a tuple with the CallDirection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallDirection

`func (o *VoiceCallRecord) SetCallDirection(v string)`

SetCallDirection sets CallDirection field to given value.

### HasCallDirection

`func (o *VoiceCallRecord) HasCallDirection() bool`

HasCallDirection returns a boolean if a field has been set.

### GetCalleeType

`func (o *VoiceCallRecord) GetCalleeType() VoiceCallRecordCalleeType`

GetCalleeType returns the CalleeType field if non-nil, zero value otherwise.

### GetCalleeTypeOk

`func (o *VoiceCallRecord) GetCalleeTypeOk() (*VoiceCallRecordCalleeType, bool)`

GetCalleeTypeOk returns a tuple with the CalleeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalleeType

`func (o *VoiceCallRecord) SetCalleeType(v VoiceCallRecordCalleeType)`

SetCalleeType sets CalleeType field to given value.

### HasCalleeType

`func (o *VoiceCallRecord) HasCalleeType() bool`

HasCalleeType returns a boolean if a field has been set.

### GetCallId

`func (o *VoiceCallRecord) GetCallId() string`

GetCallId returns the CallId field if non-nil, zero value otherwise.

### GetCallIdOk

`func (o *VoiceCallRecord) GetCallIdOk() (*string, bool)`

GetCallIdOk returns a tuple with the CallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallId

`func (o *VoiceCallRecord) SetCallId(v string)`

SetCallId sets CallId field to given value.

### HasCallId

`func (o *VoiceCallRecord) HasCallId() bool`

HasCallId returns a boolean if a field has been set.

### GetRecording

`func (o *VoiceCallRecord) GetRecording() bool`

GetRecording returns the Recording field if non-nil, zero value otherwise.

### GetRecordingOk

`func (o *VoiceCallRecord) GetRecordingOk() (*bool, bool)`

GetRecordingOk returns a tuple with the Recording field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecording

`func (o *VoiceCallRecord) SetRecording(v bool)`

SetRecording sets Recording field to given value.

### HasRecording

`func (o *VoiceCallRecord) HasRecording() bool`

HasRecording returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


