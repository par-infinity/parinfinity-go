# OpenAITranscription

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Text** | **string** |  | 
**Task** | Pointer to **string** | This and the next fields only with &#x60;verbose_json&#x60;. | [optional] 
**Language** | Pointer to **string** |  | [optional] 
**Duration** | Pointer to **float32** |  | [optional] 
**Segments** | Pointer to **[]map[string]interface{}** |  | [optional] 
**Words** | Pointer to **[]map[string]interface{}** |  | [optional] 

## Methods

### NewOpenAITranscription

`func NewOpenAITranscription(text string, ) *OpenAITranscription`

NewOpenAITranscription instantiates a new OpenAITranscription object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenAITranscriptionWithDefaults

`func NewOpenAITranscriptionWithDefaults() *OpenAITranscription`

NewOpenAITranscriptionWithDefaults instantiates a new OpenAITranscription object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetText

`func (o *OpenAITranscription) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *OpenAITranscription) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *OpenAITranscription) SetText(v string)`

SetText sets Text field to given value.


### GetTask

`func (o *OpenAITranscription) GetTask() string`

GetTask returns the Task field if non-nil, zero value otherwise.

### GetTaskOk

`func (o *OpenAITranscription) GetTaskOk() (*string, bool)`

GetTaskOk returns a tuple with the Task field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTask

`func (o *OpenAITranscription) SetTask(v string)`

SetTask sets Task field to given value.

### HasTask

`func (o *OpenAITranscription) HasTask() bool`

HasTask returns a boolean if a field has been set.

### GetLanguage

`func (o *OpenAITranscription) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *OpenAITranscription) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *OpenAITranscription) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *OpenAITranscription) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetDuration

`func (o *OpenAITranscription) GetDuration() float32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *OpenAITranscription) GetDurationOk() (*float32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *OpenAITranscription) SetDuration(v float32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *OpenAITranscription) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetSegments

`func (o *OpenAITranscription) GetSegments() []map[string]interface{}`

GetSegments returns the Segments field if non-nil, zero value otherwise.

### GetSegmentsOk

`func (o *OpenAITranscription) GetSegmentsOk() (*[]map[string]interface{}, bool)`

GetSegmentsOk returns a tuple with the Segments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSegments

`func (o *OpenAITranscription) SetSegments(v []map[string]interface{})`

SetSegments sets Segments field to given value.

### HasSegments

`func (o *OpenAITranscription) HasSegments() bool`

HasSegments returns a boolean if a field has been set.

### GetWords

`func (o *OpenAITranscription) GetWords() []map[string]interface{}`

GetWords returns the Words field if non-nil, zero value otherwise.

### GetWordsOk

`func (o *OpenAITranscription) GetWordsOk() (*[]map[string]interface{}, bool)`

GetWordsOk returns a tuple with the Words field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWords

`func (o *OpenAITranscription) SetWords(v []map[string]interface{})`

SetWords sets Words field to given value.

### HasWords

`func (o *OpenAITranscription) HasWords() bool`

HasWords returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


