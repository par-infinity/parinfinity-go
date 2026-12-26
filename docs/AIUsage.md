# AIUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InputTokens** | Pointer to **NullableInt32** |  | [optional] 
**OutputTokens** | Pointer to **NullableInt32** |  | [optional] 
**CachedTokens** | Pointer to **NullableInt32** |  | [optional] 
**ReasoningTokens** | Pointer to **NullableInt32** |  | [optional] 
**AudioSeconds** | Pointer to **NullableFloat32** |  | [optional] 
**TokensKnown** | Pointer to **bool** |  | [optional] 

## Methods

### NewAIUsage

`func NewAIUsage() *AIUsage`

NewAIUsage instantiates a new AIUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIUsageWithDefaults

`func NewAIUsageWithDefaults() *AIUsage`

NewAIUsageWithDefaults instantiates a new AIUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInputTokens

`func (o *AIUsage) GetInputTokens() int32`

GetInputTokens returns the InputTokens field if non-nil, zero value otherwise.

### GetInputTokensOk

`func (o *AIUsage) GetInputTokensOk() (*int32, bool)`

GetInputTokensOk returns a tuple with the InputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputTokens

`func (o *AIUsage) SetInputTokens(v int32)`

SetInputTokens sets InputTokens field to given value.

### HasInputTokens

`func (o *AIUsage) HasInputTokens() bool`

HasInputTokens returns a boolean if a field has been set.

### SetInputTokensNil

`func (o *AIUsage) SetInputTokensNil(b bool)`

 SetInputTokensNil sets the value for InputTokens to be an explicit nil

### UnsetInputTokens
`func (o *AIUsage) UnsetInputTokens()`

UnsetInputTokens ensures that no value is present for InputTokens, not even an explicit nil
### GetOutputTokens

`func (o *AIUsage) GetOutputTokens() int32`

GetOutputTokens returns the OutputTokens field if non-nil, zero value otherwise.

### GetOutputTokensOk

`func (o *AIUsage) GetOutputTokensOk() (*int32, bool)`

GetOutputTokensOk returns a tuple with the OutputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputTokens

`func (o *AIUsage) SetOutputTokens(v int32)`

SetOutputTokens sets OutputTokens field to given value.

### HasOutputTokens

`func (o *AIUsage) HasOutputTokens() bool`

HasOutputTokens returns a boolean if a field has been set.

### SetOutputTokensNil

`func (o *AIUsage) SetOutputTokensNil(b bool)`

 SetOutputTokensNil sets the value for OutputTokens to be an explicit nil

### UnsetOutputTokens
`func (o *AIUsage) UnsetOutputTokens()`

UnsetOutputTokens ensures that no value is present for OutputTokens, not even an explicit nil
### GetCachedTokens

`func (o *AIUsage) GetCachedTokens() int32`

GetCachedTokens returns the CachedTokens field if non-nil, zero value otherwise.

### GetCachedTokensOk

`func (o *AIUsage) GetCachedTokensOk() (*int32, bool)`

GetCachedTokensOk returns a tuple with the CachedTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCachedTokens

`func (o *AIUsage) SetCachedTokens(v int32)`

SetCachedTokens sets CachedTokens field to given value.

### HasCachedTokens

`func (o *AIUsage) HasCachedTokens() bool`

HasCachedTokens returns a boolean if a field has been set.

### SetCachedTokensNil

`func (o *AIUsage) SetCachedTokensNil(b bool)`

 SetCachedTokensNil sets the value for CachedTokens to be an explicit nil

### UnsetCachedTokens
`func (o *AIUsage) UnsetCachedTokens()`

UnsetCachedTokens ensures that no value is present for CachedTokens, not even an explicit nil
### GetReasoningTokens

`func (o *AIUsage) GetReasoningTokens() int32`

GetReasoningTokens returns the ReasoningTokens field if non-nil, zero value otherwise.

### GetReasoningTokensOk

`func (o *AIUsage) GetReasoningTokensOk() (*int32, bool)`

GetReasoningTokensOk returns a tuple with the ReasoningTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasoningTokens

`func (o *AIUsage) SetReasoningTokens(v int32)`

SetReasoningTokens sets ReasoningTokens field to given value.

### HasReasoningTokens

`func (o *AIUsage) HasReasoningTokens() bool`

HasReasoningTokens returns a boolean if a field has been set.

### SetReasoningTokensNil

`func (o *AIUsage) SetReasoningTokensNil(b bool)`

 SetReasoningTokensNil sets the value for ReasoningTokens to be an explicit nil

### UnsetReasoningTokens
`func (o *AIUsage) UnsetReasoningTokens()`

UnsetReasoningTokens ensures that no value is present for ReasoningTokens, not even an explicit nil
### GetAudioSeconds

`func (o *AIUsage) GetAudioSeconds() float32`

GetAudioSeconds returns the AudioSeconds field if non-nil, zero value otherwise.

### GetAudioSecondsOk

`func (o *AIUsage) GetAudioSecondsOk() (*float32, bool)`

GetAudioSecondsOk returns a tuple with the AudioSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudioSeconds

`func (o *AIUsage) SetAudioSeconds(v float32)`

SetAudioSeconds sets AudioSeconds field to given value.

### HasAudioSeconds

`func (o *AIUsage) HasAudioSeconds() bool`

HasAudioSeconds returns a boolean if a field has been set.

### SetAudioSecondsNil

`func (o *AIUsage) SetAudioSecondsNil(b bool)`

 SetAudioSecondsNil sets the value for AudioSeconds to be an explicit nil

### UnsetAudioSeconds
`func (o *AIUsage) UnsetAudioSeconds()`

UnsetAudioSeconds ensures that no value is present for AudioSeconds, not even an explicit nil
### GetTokensKnown

`func (o *AIUsage) GetTokensKnown() bool`

GetTokensKnown returns the TokensKnown field if non-nil, zero value otherwise.

### GetTokensKnownOk

`func (o *AIUsage) GetTokensKnownOk() (*bool, bool)`

GetTokensKnownOk returns a tuple with the TokensKnown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokensKnown

`func (o *AIUsage) SetTokensKnown(v bool)`

SetTokensKnown sets TokensKnown field to given value.

### HasTokensKnown

`func (o *AIUsage) HasTokensKnown() bool`

HasTokensKnown returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


