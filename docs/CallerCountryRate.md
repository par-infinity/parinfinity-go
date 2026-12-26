# CallerCountryRate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rate** | **float32** | Price per minute in the currency of the package. | 
**CallerCountries** | **[]string** | ISO codes of the caller&#39;s country; \&quot;other\&quot; means every country that is not listed. | 

## Methods

### NewCallerCountryRate

`func NewCallerCountryRate(rate float32, callerCountries []string, ) *CallerCountryRate`

NewCallerCountryRate instantiates a new CallerCountryRate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCallerCountryRateWithDefaults

`func NewCallerCountryRateWithDefaults() *CallerCountryRate`

NewCallerCountryRateWithDefaults instantiates a new CallerCountryRate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRate

`func (o *CallerCountryRate) GetRate() float32`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *CallerCountryRate) GetRateOk() (*float32, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *CallerCountryRate) SetRate(v float32)`

SetRate sets Rate field to given value.


### GetCallerCountries

`func (o *CallerCountryRate) GetCallerCountries() []string`

GetCallerCountries returns the CallerCountries field if non-nil, zero value otherwise.

### GetCallerCountriesOk

`func (o *CallerCountryRate) GetCallerCountriesOk() (*[]string, bool)`

GetCallerCountriesOk returns a tuple with the CallerCountries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallerCountries

`func (o *CallerCountryRate) SetCallerCountries(v []string)`

SetCallerCountries sets CallerCountries field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


