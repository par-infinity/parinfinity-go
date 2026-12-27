# OpenAIChatRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Model** | **string** | A model &#x60;id&#x60; of **List models (OpenAI format)**. | 
**Messages** | [**[]ChatMessage**](ChatMessage.md) |  | 
**MaxTokens** | Pointer to **int32** | Most tokens the answer may have; &#x60;max_completion_tokens&#x60; is the same. The highest value is a limit of your account. | [optional] 
**MaxCompletionTokens** | Pointer to **int32** |  | [optional] 
**Stream** | Pointer to **bool** | &#x60;true&#x60;: the answer comes in parts, as server-sent events that end with &#x60;data: [DONE]&#x60;. | [optional] [default to false]
**StreamOptions** | Pointer to [**OpenAIChatRequestStreamOptions**](OpenAIChatRequestStreamOptions.md) |  | [optional] 
**User** | Pointer to **string** | Accepted, not used. | [optional] 
**Temperature** | Pointer to **float32** |  | [optional] 
**TopP** | Pointer to **float32** |  | [optional] 
**Seed** | Pointer to **int32** |  | [optional] 
**Stop** | Pointer to [**ChatExtraArgsStop**](ChatExtraArgsStop.md) |  | [optional] 
**Tools** | Pointer to **[]map[string]interface{}** |  | [optional] 
**ToolChoice** | Pointer to [**ChatExtraArgsToolChoice**](ChatExtraArgsToolChoice.md) |  | [optional] 
**ResponseFormat** | Pointer to **map[string]interface{}** |  | [optional] 
**FrequencyPenalty** | Pointer to **float32** |  | [optional] 
**PresencePenalty** | Pointer to **float32** |  | [optional] 
**ParallelToolCalls** | Pointer to **bool** |  | [optional] 

## Methods

### NewOpenAIChatRequest

`func NewOpenAIChatRequest(model string, messages []ChatMessage, ) *OpenAIChatRequest`

NewOpenAIChatRequest instantiates a new OpenAIChatRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenAIChatRequestWithDefaults

`func NewOpenAIChatRequestWithDefaults() *OpenAIChatRequest`

NewOpenAIChatRequestWithDefaults instantiates a new OpenAIChatRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetModel

`func (o *OpenAIChatRequest) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *OpenAIChatRequest) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *OpenAIChatRequest) SetModel(v string)`

SetModel sets Model field to given value.


### GetMessages

`func (o *OpenAIChatRequest) GetMessages() []ChatMessage`

GetMessages returns the Messages field if non-nil, zero value otherwise.

### GetMessagesOk

`func (o *OpenAIChatRequest) GetMessagesOk() (*[]ChatMessage, bool)`

GetMessagesOk returns a tuple with the Messages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessages

`func (o *OpenAIChatRequest) SetMessages(v []ChatMessage)`

SetMessages sets Messages field to given value.


### GetMaxTokens

`func (o *OpenAIChatRequest) GetMaxTokens() int32`

GetMaxTokens returns the MaxTokens field if non-nil, zero value otherwise.

### GetMaxTokensOk

`func (o *OpenAIChatRequest) GetMaxTokensOk() (*int32, bool)`

GetMaxTokensOk returns a tuple with the MaxTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxTokens

`func (o *OpenAIChatRequest) SetMaxTokens(v int32)`

SetMaxTokens sets MaxTokens field to given value.

### HasMaxTokens

`func (o *OpenAIChatRequest) HasMaxTokens() bool`

HasMaxTokens returns a boolean if a field has been set.

### GetMaxCompletionTokens

`func (o *OpenAIChatRequest) GetMaxCompletionTokens() int32`

GetMaxCompletionTokens returns the MaxCompletionTokens field if non-nil, zero value otherwise.

### GetMaxCompletionTokensOk

`func (o *OpenAIChatRequest) GetMaxCompletionTokensOk() (*int32, bool)`

GetMaxCompletionTokensOk returns a tuple with the MaxCompletionTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxCompletionTokens

`func (o *OpenAIChatRequest) SetMaxCompletionTokens(v int32)`

SetMaxCompletionTokens sets MaxCompletionTokens field to given value.

### HasMaxCompletionTokens

`func (o *OpenAIChatRequest) HasMaxCompletionTokens() bool`

HasMaxCompletionTokens returns a boolean if a field has been set.

### GetStream

`func (o *OpenAIChatRequest) GetStream() bool`

GetStream returns the Stream field if non-nil, zero value otherwise.

### GetStreamOk

`func (o *OpenAIChatRequest) GetStreamOk() (*bool, bool)`

GetStreamOk returns a tuple with the Stream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStream

`func (o *OpenAIChatRequest) SetStream(v bool)`

SetStream sets Stream field to given value.

### HasStream

`func (o *OpenAIChatRequest) HasStream() bool`

HasStream returns a boolean if a field has been set.

### GetStreamOptions

`func (o *OpenAIChatRequest) GetStreamOptions() OpenAIChatRequestStreamOptions`

GetStreamOptions returns the StreamOptions field if non-nil, zero value otherwise.

### GetStreamOptionsOk

`func (o *OpenAIChatRequest) GetStreamOptionsOk() (*OpenAIChatRequestStreamOptions, bool)`

GetStreamOptionsOk returns a tuple with the StreamOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamOptions

`func (o *OpenAIChatRequest) SetStreamOptions(v OpenAIChatRequestStreamOptions)`

SetStreamOptions sets StreamOptions field to given value.

### HasStreamOptions

`func (o *OpenAIChatRequest) HasStreamOptions() bool`

HasStreamOptions returns a boolean if a field has been set.

### GetUser

`func (o *OpenAIChatRequest) GetUser() string`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *OpenAIChatRequest) GetUserOk() (*string, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *OpenAIChatRequest) SetUser(v string)`

SetUser sets User field to given value.

### HasUser

`func (o *OpenAIChatRequest) HasUser() bool`

HasUser returns a boolean if a field has been set.

### GetTemperature

`func (o *OpenAIChatRequest) GetTemperature() float32`

GetTemperature returns the Temperature field if non-nil, zero value otherwise.

### GetTemperatureOk

`func (o *OpenAIChatRequest) GetTemperatureOk() (*float32, bool)`

GetTemperatureOk returns a tuple with the Temperature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemperature

`func (o *OpenAIChatRequest) SetTemperature(v float32)`

SetTemperature sets Temperature field to given value.

### HasTemperature

`func (o *OpenAIChatRequest) HasTemperature() bool`

HasTemperature returns a boolean if a field has been set.

### GetTopP

`func (o *OpenAIChatRequest) GetTopP() float32`

GetTopP returns the TopP field if non-nil, zero value otherwise.

### GetTopPOk

`func (o *OpenAIChatRequest) GetTopPOk() (*float32, bool)`

GetTopPOk returns a tuple with the TopP field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopP

`func (o *OpenAIChatRequest) SetTopP(v float32)`

SetTopP sets TopP field to given value.

### HasTopP

`func (o *OpenAIChatRequest) HasTopP() bool`

HasTopP returns a boolean if a field has been set.

### GetSeed

`func (o *OpenAIChatRequest) GetSeed() int32`

GetSeed returns the Seed field if non-nil, zero value otherwise.

### GetSeedOk

`func (o *OpenAIChatRequest) GetSeedOk() (*int32, bool)`

GetSeedOk returns a tuple with the Seed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeed

`func (o *OpenAIChatRequest) SetSeed(v int32)`

SetSeed sets Seed field to given value.

### HasSeed

`func (o *OpenAIChatRequest) HasSeed() bool`

HasSeed returns a boolean if a field has been set.

### GetStop

`func (o *OpenAIChatRequest) GetStop() ChatExtraArgsStop`

GetStop returns the Stop field if non-nil, zero value otherwise.

### GetStopOk

`func (o *OpenAIChatRequest) GetStopOk() (*ChatExtraArgsStop, bool)`

GetStopOk returns a tuple with the Stop field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStop

`func (o *OpenAIChatRequest) SetStop(v ChatExtraArgsStop)`

SetStop sets Stop field to given value.

### HasStop

`func (o *OpenAIChatRequest) HasStop() bool`

HasStop returns a boolean if a field has been set.

### GetTools

`func (o *OpenAIChatRequest) GetTools() []map[string]interface{}`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *OpenAIChatRequest) GetToolsOk() (*[]map[string]interface{}, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *OpenAIChatRequest) SetTools(v []map[string]interface{})`

SetTools sets Tools field to given value.

### HasTools

`func (o *OpenAIChatRequest) HasTools() bool`

HasTools returns a boolean if a field has been set.

### GetToolChoice

`func (o *OpenAIChatRequest) GetToolChoice() ChatExtraArgsToolChoice`

GetToolChoice returns the ToolChoice field if non-nil, zero value otherwise.

### GetToolChoiceOk

`func (o *OpenAIChatRequest) GetToolChoiceOk() (*ChatExtraArgsToolChoice, bool)`

GetToolChoiceOk returns a tuple with the ToolChoice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToolChoice

`func (o *OpenAIChatRequest) SetToolChoice(v ChatExtraArgsToolChoice)`

SetToolChoice sets ToolChoice field to given value.

### HasToolChoice

`func (o *OpenAIChatRequest) HasToolChoice() bool`

HasToolChoice returns a boolean if a field has been set.

### GetResponseFormat

`func (o *OpenAIChatRequest) GetResponseFormat() map[string]interface{}`

GetResponseFormat returns the ResponseFormat field if non-nil, zero value otherwise.

### GetResponseFormatOk

`func (o *OpenAIChatRequest) GetResponseFormatOk() (*map[string]interface{}, bool)`

GetResponseFormatOk returns a tuple with the ResponseFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseFormat

`func (o *OpenAIChatRequest) SetResponseFormat(v map[string]interface{})`

SetResponseFormat sets ResponseFormat field to given value.

### HasResponseFormat

`func (o *OpenAIChatRequest) HasResponseFormat() bool`

HasResponseFormat returns a boolean if a field has been set.

### GetFrequencyPenalty

`func (o *OpenAIChatRequest) GetFrequencyPenalty() float32`

GetFrequencyPenalty returns the FrequencyPenalty field if non-nil, zero value otherwise.

### GetFrequencyPenaltyOk

`func (o *OpenAIChatRequest) GetFrequencyPenaltyOk() (*float32, bool)`

GetFrequencyPenaltyOk returns a tuple with the FrequencyPenalty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrequencyPenalty

`func (o *OpenAIChatRequest) SetFrequencyPenalty(v float32)`

SetFrequencyPenalty sets FrequencyPenalty field to given value.

### HasFrequencyPenalty

`func (o *OpenAIChatRequest) HasFrequencyPenalty() bool`

HasFrequencyPenalty returns a boolean if a field has been set.

### GetPresencePenalty

`func (o *OpenAIChatRequest) GetPresencePenalty() float32`

GetPresencePenalty returns the PresencePenalty field if non-nil, zero value otherwise.

### GetPresencePenaltyOk

`func (o *OpenAIChatRequest) GetPresencePenaltyOk() (*float32, bool)`

GetPresencePenaltyOk returns a tuple with the PresencePenalty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPresencePenalty

`func (o *OpenAIChatRequest) SetPresencePenalty(v float32)`

SetPresencePenalty sets PresencePenalty field to given value.

### HasPresencePenalty

`func (o *OpenAIChatRequest) HasPresencePenalty() bool`

HasPresencePenalty returns a boolean if a field has been set.

### GetParallelToolCalls

`func (o *OpenAIChatRequest) GetParallelToolCalls() bool`

GetParallelToolCalls returns the ParallelToolCalls field if non-nil, zero value otherwise.

### GetParallelToolCallsOk

`func (o *OpenAIChatRequest) GetParallelToolCallsOk() (*bool, bool)`

GetParallelToolCallsOk returns a tuple with the ParallelToolCalls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParallelToolCalls

`func (o *OpenAIChatRequest) SetParallelToolCalls(v bool)`

SetParallelToolCalls sets ParallelToolCalls field to given value.

### HasParallelToolCalls

`func (o *OpenAIChatRequest) HasParallelToolCalls() bool`

HasParallelToolCalls returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


