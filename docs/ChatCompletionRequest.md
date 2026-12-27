# ChatCompletionRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Model** | **string** | A model enabled for your account. | 
**Messages** | [**[]ChatMessage**](ChatMessage.md) | The conversation so far, oldest first. | 
**MaxOutputTokens** | Pointer to **int32** | Most tokens the answer may have. The highest value is a limit of your account. | [optional] 
**Stream** | Pointer to **bool** | &#x60;true&#x60;: the answer comes in parts, as server-sent events. | [optional] [default to false]
**ExtraArgs** | Pointer to [**ChatExtraArgs**](ChatExtraArgs.md) |  | [optional] 

## Methods

### NewChatCompletionRequest

`func NewChatCompletionRequest(model string, messages []ChatMessage, ) *ChatCompletionRequest`

NewChatCompletionRequest instantiates a new ChatCompletionRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChatCompletionRequestWithDefaults

`func NewChatCompletionRequestWithDefaults() *ChatCompletionRequest`

NewChatCompletionRequestWithDefaults instantiates a new ChatCompletionRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetModel

`func (o *ChatCompletionRequest) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *ChatCompletionRequest) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *ChatCompletionRequest) SetModel(v string)`

SetModel sets Model field to given value.


### GetMessages

`func (o *ChatCompletionRequest) GetMessages() []ChatMessage`

GetMessages returns the Messages field if non-nil, zero value otherwise.

### GetMessagesOk

`func (o *ChatCompletionRequest) GetMessagesOk() (*[]ChatMessage, bool)`

GetMessagesOk returns a tuple with the Messages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessages

`func (o *ChatCompletionRequest) SetMessages(v []ChatMessage)`

SetMessages sets Messages field to given value.


### GetMaxOutputTokens

`func (o *ChatCompletionRequest) GetMaxOutputTokens() int32`

GetMaxOutputTokens returns the MaxOutputTokens field if non-nil, zero value otherwise.

### GetMaxOutputTokensOk

`func (o *ChatCompletionRequest) GetMaxOutputTokensOk() (*int32, bool)`

GetMaxOutputTokensOk returns a tuple with the MaxOutputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxOutputTokens

`func (o *ChatCompletionRequest) SetMaxOutputTokens(v int32)`

SetMaxOutputTokens sets MaxOutputTokens field to given value.

### HasMaxOutputTokens

`func (o *ChatCompletionRequest) HasMaxOutputTokens() bool`

HasMaxOutputTokens returns a boolean if a field has been set.

### GetStream

`func (o *ChatCompletionRequest) GetStream() bool`

GetStream returns the Stream field if non-nil, zero value otherwise.

### GetStreamOk

`func (o *ChatCompletionRequest) GetStreamOk() (*bool, bool)`

GetStreamOk returns a tuple with the Stream field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStream

`func (o *ChatCompletionRequest) SetStream(v bool)`

SetStream sets Stream field to given value.

### HasStream

`func (o *ChatCompletionRequest) HasStream() bool`

HasStream returns a boolean if a field has been set.

### GetExtraArgs

`func (o *ChatCompletionRequest) GetExtraArgs() ChatExtraArgs`

GetExtraArgs returns the ExtraArgs field if non-nil, zero value otherwise.

### GetExtraArgsOk

`func (o *ChatCompletionRequest) GetExtraArgsOk() (*ChatExtraArgs, bool)`

GetExtraArgsOk returns a tuple with the ExtraArgs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtraArgs

`func (o *ChatCompletionRequest) SetExtraArgs(v ChatExtraArgs)`

SetExtraArgs sets ExtraArgs field to given value.

### HasExtraArgs

`func (o *ChatCompletionRequest) HasExtraArgs() bool`

HasExtraArgs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


