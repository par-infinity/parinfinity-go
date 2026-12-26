# AIRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RequestId** | **string** |  | 
**Model** | **string** |  | 
**State** | **string** |  | 
**Currency** | **string** |  | 
**Reserved** | **string** | Amount reserved from your balance, as decimal text. | 
**Charged** | Pointer to **NullableString** | Amount charged, as decimal text; null until it is settled. | [optional] 
**Usage** | Pointer to [**NullableAIUsage**](AIUsage.md) |  | [optional] 
**Result** | Pointer to **map[string]interface{}** | The answer of the model: &#x60;choices&#x60; for a chat completion, &#x60;text&#x60; for a transcription, with &#x60;model&#x60; &#x3D; the model you asked for. Null until the request is completed. | [optional] 
**Error** | Pointer to **NullableString** | A short text when the request failed. | [optional] 

## Methods

### NewAIRequest

`func NewAIRequest(requestId string, model string, state string, currency string, reserved string, ) *AIRequest`

NewAIRequest instantiates a new AIRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIRequestWithDefaults

`func NewAIRequestWithDefaults() *AIRequest`

NewAIRequestWithDefaults instantiates a new AIRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRequestId

`func (o *AIRequest) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *AIRequest) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *AIRequest) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.


### GetModel

`func (o *AIRequest) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *AIRequest) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *AIRequest) SetModel(v string)`

SetModel sets Model field to given value.


### GetState

`func (o *AIRequest) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *AIRequest) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *AIRequest) SetState(v string)`

SetState sets State field to given value.


### GetCurrency

`func (o *AIRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *AIRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *AIRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### GetReserved

`func (o *AIRequest) GetReserved() string`

GetReserved returns the Reserved field if non-nil, zero value otherwise.

### GetReservedOk

`func (o *AIRequest) GetReservedOk() (*string, bool)`

GetReservedOk returns a tuple with the Reserved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReserved

`func (o *AIRequest) SetReserved(v string)`

SetReserved sets Reserved field to given value.


### GetCharged

`func (o *AIRequest) GetCharged() string`

GetCharged returns the Charged field if non-nil, zero value otherwise.

### GetChargedOk

`func (o *AIRequest) GetChargedOk() (*string, bool)`

GetChargedOk returns a tuple with the Charged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharged

`func (o *AIRequest) SetCharged(v string)`

SetCharged sets Charged field to given value.

### HasCharged

`func (o *AIRequest) HasCharged() bool`

HasCharged returns a boolean if a field has been set.

### SetChargedNil

`func (o *AIRequest) SetChargedNil(b bool)`

 SetChargedNil sets the value for Charged to be an explicit nil

### UnsetCharged
`func (o *AIRequest) UnsetCharged()`

UnsetCharged ensures that no value is present for Charged, not even an explicit nil
### GetUsage

`func (o *AIRequest) GetUsage() AIUsage`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *AIRequest) GetUsageOk() (*AIUsage, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *AIRequest) SetUsage(v AIUsage)`

SetUsage sets Usage field to given value.

### HasUsage

`func (o *AIRequest) HasUsage() bool`

HasUsage returns a boolean if a field has been set.

### SetUsageNil

`func (o *AIRequest) SetUsageNil(b bool)`

 SetUsageNil sets the value for Usage to be an explicit nil

### UnsetUsage
`func (o *AIRequest) UnsetUsage()`

UnsetUsage ensures that no value is present for Usage, not even an explicit nil
### GetResult

`func (o *AIRequest) GetResult() map[string]interface{}`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *AIRequest) GetResultOk() (*map[string]interface{}, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *AIRequest) SetResult(v map[string]interface{})`

SetResult sets Result field to given value.

### HasResult

`func (o *AIRequest) HasResult() bool`

HasResult returns a boolean if a field has been set.

### SetResultNil

`func (o *AIRequest) SetResultNil(b bool)`

 SetResultNil sets the value for Result to be an explicit nil

### UnsetResult
`func (o *AIRequest) UnsetResult()`

UnsetResult ensures that no value is present for Result, not even an explicit nil
### GetError

`func (o *AIRequest) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *AIRequest) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *AIRequest) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *AIRequest) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *AIRequest) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *AIRequest) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


