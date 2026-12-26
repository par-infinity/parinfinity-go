# NumberBundle

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**CategoryId** | Pointer to **string** |  | [optional] 
**IncludedMinutes** | Pointer to **int32** |  | [optional] 
**MonthlyMrc** | Pointer to **float32** |  | [optional] 
**OveragePerMinute** | Pointer to **float32** | Price per extra minute after the included minutes, for callers in the number&#39;s own country. | [optional] 
**CallerCountryRates** | Pointer to [**[]CallerCountryRate**](CallerCountryRate.md) | Rates per extra minute, after the included minutes, for callers from other countries than the number&#39;s own, lowest rate first. Callers in the number&#39;s own country pay overage_per_minute, and so do callers from a country that is not listed when no entry holds \&quot;other\&quot;. Fixed when the number was ordered; left out for numbers ordered before these rates were published. | [optional] 
**CommitmentMonths** | Pointer to **int32** |  | [optional] 
**CommitmentStart** | Pointer to **string** |  | [optional] 
**CommitmentEnd** | Pointer to **string** |  | [optional] 

## Methods

### NewNumberBundle

`func NewNumberBundle() *NumberBundle`

NewNumberBundle instantiates a new NumberBundle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNumberBundleWithDefaults

`func NewNumberBundleWithDefaults() *NumberBundle`

NewNumberBundleWithDefaults instantiates a new NumberBundle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *NumberBundle) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *NumberBundle) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *NumberBundle) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *NumberBundle) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetName

`func (o *NumberBundle) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *NumberBundle) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *NumberBundle) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *NumberBundle) HasName() bool`

HasName returns a boolean if a field has been set.

### GetCategoryId

`func (o *NumberBundle) GetCategoryId() string`

GetCategoryId returns the CategoryId field if non-nil, zero value otherwise.

### GetCategoryIdOk

`func (o *NumberBundle) GetCategoryIdOk() (*string, bool)`

GetCategoryIdOk returns a tuple with the CategoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategoryId

`func (o *NumberBundle) SetCategoryId(v string)`

SetCategoryId sets CategoryId field to given value.

### HasCategoryId

`func (o *NumberBundle) HasCategoryId() bool`

HasCategoryId returns a boolean if a field has been set.

### GetIncludedMinutes

`func (o *NumberBundle) GetIncludedMinutes() int32`

GetIncludedMinutes returns the IncludedMinutes field if non-nil, zero value otherwise.

### GetIncludedMinutesOk

`func (o *NumberBundle) GetIncludedMinutesOk() (*int32, bool)`

GetIncludedMinutesOk returns a tuple with the IncludedMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedMinutes

`func (o *NumberBundle) SetIncludedMinutes(v int32)`

SetIncludedMinutes sets IncludedMinutes field to given value.

### HasIncludedMinutes

`func (o *NumberBundle) HasIncludedMinutes() bool`

HasIncludedMinutes returns a boolean if a field has been set.

### GetMonthlyMrc

`func (o *NumberBundle) GetMonthlyMrc() float32`

GetMonthlyMrc returns the MonthlyMrc field if non-nil, zero value otherwise.

### GetMonthlyMrcOk

`func (o *NumberBundle) GetMonthlyMrcOk() (*float32, bool)`

GetMonthlyMrcOk returns a tuple with the MonthlyMrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthlyMrc

`func (o *NumberBundle) SetMonthlyMrc(v float32)`

SetMonthlyMrc sets MonthlyMrc field to given value.

### HasMonthlyMrc

`func (o *NumberBundle) HasMonthlyMrc() bool`

HasMonthlyMrc returns a boolean if a field has been set.

### GetOveragePerMinute

`func (o *NumberBundle) GetOveragePerMinute() float32`

GetOveragePerMinute returns the OveragePerMinute field if non-nil, zero value otherwise.

### GetOveragePerMinuteOk

`func (o *NumberBundle) GetOveragePerMinuteOk() (*float32, bool)`

GetOveragePerMinuteOk returns a tuple with the OveragePerMinute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOveragePerMinute

`func (o *NumberBundle) SetOveragePerMinute(v float32)`

SetOveragePerMinute sets OveragePerMinute field to given value.

### HasOveragePerMinute

`func (o *NumberBundle) HasOveragePerMinute() bool`

HasOveragePerMinute returns a boolean if a field has been set.

### GetCallerCountryRates

`func (o *NumberBundle) GetCallerCountryRates() []CallerCountryRate`

GetCallerCountryRates returns the CallerCountryRates field if non-nil, zero value otherwise.

### GetCallerCountryRatesOk

`func (o *NumberBundle) GetCallerCountryRatesOk() (*[]CallerCountryRate, bool)`

GetCallerCountryRatesOk returns a tuple with the CallerCountryRates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallerCountryRates

`func (o *NumberBundle) SetCallerCountryRates(v []CallerCountryRate)`

SetCallerCountryRates sets CallerCountryRates field to given value.

### HasCallerCountryRates

`func (o *NumberBundle) HasCallerCountryRates() bool`

HasCallerCountryRates returns a boolean if a field has been set.

### GetCommitmentMonths

`func (o *NumberBundle) GetCommitmentMonths() int32`

GetCommitmentMonths returns the CommitmentMonths field if non-nil, zero value otherwise.

### GetCommitmentMonthsOk

`func (o *NumberBundle) GetCommitmentMonthsOk() (*int32, bool)`

GetCommitmentMonthsOk returns a tuple with the CommitmentMonths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitmentMonths

`func (o *NumberBundle) SetCommitmentMonths(v int32)`

SetCommitmentMonths sets CommitmentMonths field to given value.

### HasCommitmentMonths

`func (o *NumberBundle) HasCommitmentMonths() bool`

HasCommitmentMonths returns a boolean if a field has been set.

### GetCommitmentStart

`func (o *NumberBundle) GetCommitmentStart() string`

GetCommitmentStart returns the CommitmentStart field if non-nil, zero value otherwise.

### GetCommitmentStartOk

`func (o *NumberBundle) GetCommitmentStartOk() (*string, bool)`

GetCommitmentStartOk returns a tuple with the CommitmentStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitmentStart

`func (o *NumberBundle) SetCommitmentStart(v string)`

SetCommitmentStart sets CommitmentStart field to given value.

### HasCommitmentStart

`func (o *NumberBundle) HasCommitmentStart() bool`

HasCommitmentStart returns a boolean if a field has been set.

### GetCommitmentEnd

`func (o *NumberBundle) GetCommitmentEnd() string`

GetCommitmentEnd returns the CommitmentEnd field if non-nil, zero value otherwise.

### GetCommitmentEndOk

`func (o *NumberBundle) GetCommitmentEndOk() (*string, bool)`

GetCommitmentEndOk returns a tuple with the CommitmentEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitmentEnd

`func (o *NumberBundle) SetCommitmentEnd(v string)`

SetCommitmentEnd sets CommitmentEnd field to given value.

### HasCommitmentEnd

`func (o *NumberBundle) HasCommitmentEnd() bool`

HasCommitmentEnd returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


