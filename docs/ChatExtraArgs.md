# ChatExtraArgs

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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

### NewChatExtraArgs

`func NewChatExtraArgs() *ChatExtraArgs`

NewChatExtraArgs instantiates a new ChatExtraArgs object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChatExtraArgsWithDefaults

`func NewChatExtraArgsWithDefaults() *ChatExtraArgs`

NewChatExtraArgsWithDefaults instantiates a new ChatExtraArgs object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTemperature

`func (o *ChatExtraArgs) GetTemperature() float32`

GetTemperature returns the Temperature field if non-nil, zero value otherwise.

### GetTemperatureOk

`func (o *ChatExtraArgs) GetTemperatureOk() (*float32, bool)`

GetTemperatureOk returns a tuple with the Temperature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemperature

`func (o *ChatExtraArgs) SetTemperature(v float32)`

SetTemperature sets Temperature field to given value.

### HasTemperature

`func (o *ChatExtraArgs) HasTemperature() bool`

HasTemperature returns a boolean if a field has been set.

### GetTopP

`func (o *ChatExtraArgs) GetTopP() float32`

GetTopP returns the TopP field if non-nil, zero value otherwise.

### GetTopPOk

`func (o *ChatExtraArgs) GetTopPOk() (*float32, bool)`

GetTopPOk returns a tuple with the TopP field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopP

`func (o *ChatExtraArgs) SetTopP(v float32)`

SetTopP sets TopP field to given value.

### HasTopP

`func (o *ChatExtraArgs) HasTopP() bool`

HasTopP returns a boolean if a field has been set.

### GetSeed

`func (o *ChatExtraArgs) GetSeed() int32`

GetSeed returns the Seed field if non-nil, zero value otherwise.

### GetSeedOk

`func (o *ChatExtraArgs) GetSeedOk() (*int32, bool)`

GetSeedOk returns a tuple with the Seed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeed

`func (o *ChatExtraArgs) SetSeed(v int32)`

SetSeed sets Seed field to given value.

### HasSeed

`func (o *ChatExtraArgs) HasSeed() bool`

HasSeed returns a boolean if a field has been set.

### GetStop

`func (o *ChatExtraArgs) GetStop() ChatExtraArgsStop`

GetStop returns the Stop field if non-nil, zero value otherwise.

### GetStopOk

`func (o *ChatExtraArgs) GetStopOk() (*ChatExtraArgsStop, bool)`

GetStopOk returns a tuple with the Stop field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStop

`func (o *ChatExtraArgs) SetStop(v ChatExtraArgsStop)`

SetStop sets Stop field to given value.

### HasStop

`func (o *ChatExtraArgs) HasStop() bool`

HasStop returns a boolean if a field has been set.

### GetTools

`func (o *ChatExtraArgs) GetTools() []map[string]interface{}`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *ChatExtraArgs) GetToolsOk() (*[]map[string]interface{}, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *ChatExtraArgs) SetTools(v []map[string]interface{})`

SetTools sets Tools field to given value.

### HasTools

`func (o *ChatExtraArgs) HasTools() bool`

HasTools returns a boolean if a field has been set.

### GetToolChoice

`func (o *ChatExtraArgs) GetToolChoice() ChatExtraArgsToolChoice`

GetToolChoice returns the ToolChoice field if non-nil, zero value otherwise.

### GetToolChoiceOk

`func (o *ChatExtraArgs) GetToolChoiceOk() (*ChatExtraArgsToolChoice, bool)`

GetToolChoiceOk returns a tuple with the ToolChoice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToolChoice

`func (o *ChatExtraArgs) SetToolChoice(v ChatExtraArgsToolChoice)`

SetToolChoice sets ToolChoice field to given value.

### HasToolChoice

`func (o *ChatExtraArgs) HasToolChoice() bool`

HasToolChoice returns a boolean if a field has been set.

### GetResponseFormat

`func (o *ChatExtraArgs) GetResponseFormat() map[string]interface{}`

GetResponseFormat returns the ResponseFormat field if non-nil, zero value otherwise.

### GetResponseFormatOk

`func (o *ChatExtraArgs) GetResponseFormatOk() (*map[string]interface{}, bool)`

GetResponseFormatOk returns a tuple with the ResponseFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseFormat

`func (o *ChatExtraArgs) SetResponseFormat(v map[string]interface{})`

SetResponseFormat sets ResponseFormat field to given value.

### HasResponseFormat

`func (o *ChatExtraArgs) HasResponseFormat() bool`

HasResponseFormat returns a boolean if a field has been set.

### GetFrequencyPenalty

`func (o *ChatExtraArgs) GetFrequencyPenalty() float32`

GetFrequencyPenalty returns the FrequencyPenalty field if non-nil, zero value otherwise.

### GetFrequencyPenaltyOk

`func (o *ChatExtraArgs) GetFrequencyPenaltyOk() (*float32, bool)`

GetFrequencyPenaltyOk returns a tuple with the FrequencyPenalty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrequencyPenalty

`func (o *ChatExtraArgs) SetFrequencyPenalty(v float32)`

SetFrequencyPenalty sets FrequencyPenalty field to given value.

### HasFrequencyPenalty

`func (o *ChatExtraArgs) HasFrequencyPenalty() bool`

HasFrequencyPenalty returns a boolean if a field has been set.

### GetPresencePenalty

`func (o *ChatExtraArgs) GetPresencePenalty() float32`

GetPresencePenalty returns the PresencePenalty field if non-nil, zero value otherwise.

### GetPresencePenaltyOk

`func (o *ChatExtraArgs) GetPresencePenaltyOk() (*float32, bool)`

GetPresencePenaltyOk returns a tuple with the PresencePenalty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPresencePenalty

`func (o *ChatExtraArgs) SetPresencePenalty(v float32)`

SetPresencePenalty sets PresencePenalty field to given value.

### HasPresencePenalty

`func (o *ChatExtraArgs) HasPresencePenalty() bool`

HasPresencePenalty returns a boolean if a field has been set.

### GetParallelToolCalls

`func (o *ChatExtraArgs) GetParallelToolCalls() bool`

GetParallelToolCalls returns the ParallelToolCalls field if non-nil, zero value otherwise.

### GetParallelToolCallsOk

`func (o *ChatExtraArgs) GetParallelToolCallsOk() (*bool, bool)`

GetParallelToolCallsOk returns a tuple with the ParallelToolCalls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParallelToolCalls

`func (o *ChatExtraArgs) SetParallelToolCalls(v bool)`

SetParallelToolCalls sets ParallelToolCalls field to given value.

### HasParallelToolCalls

`func (o *ChatExtraArgs) HasParallelToolCalls() bool`

HasParallelToolCalls returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


