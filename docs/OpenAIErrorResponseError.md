# OpenAIErrorResponseError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** |  | 
**Type** | **string** |  | 
**Param** | Pointer to **NullableString** |  | [optional] 
**Code** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewOpenAIErrorResponseError

`func NewOpenAIErrorResponseError(message string, type_ string, ) *OpenAIErrorResponseError`

NewOpenAIErrorResponseError instantiates a new OpenAIErrorResponseError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenAIErrorResponseErrorWithDefaults

`func NewOpenAIErrorResponseErrorWithDefaults() *OpenAIErrorResponseError`

NewOpenAIErrorResponseErrorWithDefaults instantiates a new OpenAIErrorResponseError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *OpenAIErrorResponseError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *OpenAIErrorResponseError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *OpenAIErrorResponseError) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetType

`func (o *OpenAIErrorResponseError) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpenAIErrorResponseError) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpenAIErrorResponseError) SetType(v string)`

SetType sets Type field to given value.


### GetParam

`func (o *OpenAIErrorResponseError) GetParam() string`

GetParam returns the Param field if non-nil, zero value otherwise.

### GetParamOk

`func (o *OpenAIErrorResponseError) GetParamOk() (*string, bool)`

GetParamOk returns a tuple with the Param field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParam

`func (o *OpenAIErrorResponseError) SetParam(v string)`

SetParam sets Param field to given value.

### HasParam

`func (o *OpenAIErrorResponseError) HasParam() bool`

HasParam returns a boolean if a field has been set.

### SetParamNil

`func (o *OpenAIErrorResponseError) SetParamNil(b bool)`

 SetParamNil sets the value for Param to be an explicit nil

### UnsetParam
`func (o *OpenAIErrorResponseError) UnsetParam()`

UnsetParam ensures that no value is present for Param, not even an explicit nil
### GetCode

`func (o *OpenAIErrorResponseError) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *OpenAIErrorResponseError) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *OpenAIErrorResponseError) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *OpenAIErrorResponseError) HasCode() bool`

HasCode returns a boolean if a field has been set.

### SetCodeNil

`func (o *OpenAIErrorResponseError) SetCodeNil(b bool)`

 SetCodeNil sets the value for Code to be an explicit nil

### UnsetCode
`func (o *OpenAIErrorResponseError) UnsetCode()`

UnsetCode ensures that no value is present for Code, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


