# OpenAIChatResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Also the &#x60;request_id&#x60; for **Get an AI request**, which has the charge. | 
**Object** | **string** |  | 
**Created** | **int32** |  | 
**Model** | **string** |  | 
**Choices** | [**[]OpenAIChatResponseChoicesInner**](OpenAIChatResponseChoicesInner.md) |  | 
**Usage** | Pointer to [**NullableOpenAIUsage**](OpenAIUsage.md) |  | [optional] 

## Methods

### NewOpenAIChatResponse

`func NewOpenAIChatResponse(id string, object string, created int32, model string, choices []OpenAIChatResponseChoicesInner, ) *OpenAIChatResponse`

NewOpenAIChatResponse instantiates a new OpenAIChatResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenAIChatResponseWithDefaults

`func NewOpenAIChatResponseWithDefaults() *OpenAIChatResponse`

NewOpenAIChatResponseWithDefaults instantiates a new OpenAIChatResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OpenAIChatResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpenAIChatResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpenAIChatResponse) SetId(v string)`

SetId sets Id field to given value.


### GetObject

`func (o *OpenAIChatResponse) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *OpenAIChatResponse) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *OpenAIChatResponse) SetObject(v string)`

SetObject sets Object field to given value.


### GetCreated

`func (o *OpenAIChatResponse) GetCreated() int32`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *OpenAIChatResponse) GetCreatedOk() (*int32, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *OpenAIChatResponse) SetCreated(v int32)`

SetCreated sets Created field to given value.


### GetModel

`func (o *OpenAIChatResponse) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *OpenAIChatResponse) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *OpenAIChatResponse) SetModel(v string)`

SetModel sets Model field to given value.


### GetChoices

`func (o *OpenAIChatResponse) GetChoices() []OpenAIChatResponseChoicesInner`

GetChoices returns the Choices field if non-nil, zero value otherwise.

### GetChoicesOk

`func (o *OpenAIChatResponse) GetChoicesOk() (*[]OpenAIChatResponseChoicesInner, bool)`

GetChoicesOk returns a tuple with the Choices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChoices

`func (o *OpenAIChatResponse) SetChoices(v []OpenAIChatResponseChoicesInner)`

SetChoices sets Choices field to given value.


### GetUsage

`func (o *OpenAIChatResponse) GetUsage() OpenAIUsage`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *OpenAIChatResponse) GetUsageOk() (*OpenAIUsage, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *OpenAIChatResponse) SetUsage(v OpenAIUsage)`

SetUsage sets Usage field to given value.

### HasUsage

`func (o *OpenAIChatResponse) HasUsage() bool`

HasUsage returns a boolean if a field has been set.

### SetUsageNil

`func (o *OpenAIChatResponse) SetUsageNil(b bool)`

 SetUsageNil sets the value for Usage to be an explicit nil

### UnsetUsage
`func (o *OpenAIChatResponse) UnsetUsage()`

UnsetUsage ensures that no value is present for Usage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


