# RcsTemplate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TemplateId** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**TrafficType** | Pointer to **string** |  | [optional] 
**Variables** | Pointer to **int32** | How many variables it needs | [optional] 
**Message** | Pointer to **map[string]interface{}** | The message, with the fields of **Send an RCS message** | [optional] 

## Methods

### NewRcsTemplate

`func NewRcsTemplate() *RcsTemplate`

NewRcsTemplate instantiates a new RcsTemplate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRcsTemplateWithDefaults

`func NewRcsTemplateWithDefaults() *RcsTemplate`

NewRcsTemplateWithDefaults instantiates a new RcsTemplate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTemplateId

`func (o *RcsTemplate) GetTemplateId() string`

GetTemplateId returns the TemplateId field if non-nil, zero value otherwise.

### GetTemplateIdOk

`func (o *RcsTemplate) GetTemplateIdOk() (*string, bool)`

GetTemplateIdOk returns a tuple with the TemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateId

`func (o *RcsTemplate) SetTemplateId(v string)`

SetTemplateId sets TemplateId field to given value.

### HasTemplateId

`func (o *RcsTemplate) HasTemplateId() bool`

HasTemplateId returns a boolean if a field has been set.

### GetName

`func (o *RcsTemplate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RcsTemplate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RcsTemplate) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RcsTemplate) HasName() bool`

HasName returns a boolean if a field has been set.

### GetTrafficType

`func (o *RcsTemplate) GetTrafficType() string`

GetTrafficType returns the TrafficType field if non-nil, zero value otherwise.

### GetTrafficTypeOk

`func (o *RcsTemplate) GetTrafficTypeOk() (*string, bool)`

GetTrafficTypeOk returns a tuple with the TrafficType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrafficType

`func (o *RcsTemplate) SetTrafficType(v string)`

SetTrafficType sets TrafficType field to given value.

### HasTrafficType

`func (o *RcsTemplate) HasTrafficType() bool`

HasTrafficType returns a boolean if a field has been set.

### GetVariables

`func (o *RcsTemplate) GetVariables() int32`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *RcsTemplate) GetVariablesOk() (*int32, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *RcsTemplate) SetVariables(v int32)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *RcsTemplate) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetMessage

`func (o *RcsTemplate) GetMessage() map[string]interface{}`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *RcsTemplate) GetMessageOk() (*map[string]interface{}, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *RcsTemplate) SetMessage(v map[string]interface{})`

SetMessage sets Message field to given value.

### HasMessage

`func (o *RcsTemplate) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


