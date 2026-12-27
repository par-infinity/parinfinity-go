# AIModel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The value for &#x60;model&#x60;. | 
**Object** | **string** |  | 
**Created** | **int32** |  | 
**OwnedBy** | **string** |  | 
**Name** | Pointer to **string** | Name of the model. | [optional] 
**Endpoints** | Pointer to **[]string** | Where the model can be used. | [optional] 

## Methods

### NewAIModel

`func NewAIModel(id string, object string, created int32, ownedBy string, ) *AIModel`

NewAIModel instantiates a new AIModel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIModelWithDefaults

`func NewAIModelWithDefaults() *AIModel`

NewAIModelWithDefaults instantiates a new AIModel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AIModel) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AIModel) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AIModel) SetId(v string)`

SetId sets Id field to given value.


### GetObject

`func (o *AIModel) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *AIModel) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *AIModel) SetObject(v string)`

SetObject sets Object field to given value.


### GetCreated

`func (o *AIModel) GetCreated() int32`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AIModel) GetCreatedOk() (*int32, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AIModel) SetCreated(v int32)`

SetCreated sets Created field to given value.


### GetOwnedBy

`func (o *AIModel) GetOwnedBy() string`

GetOwnedBy returns the OwnedBy field if non-nil, zero value otherwise.

### GetOwnedByOk

`func (o *AIModel) GetOwnedByOk() (*string, bool)`

GetOwnedByOk returns a tuple with the OwnedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnedBy

`func (o *AIModel) SetOwnedBy(v string)`

SetOwnedBy sets OwnedBy field to given value.


### GetName

`func (o *AIModel) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AIModel) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AIModel) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AIModel) HasName() bool`

HasName returns a boolean if a field has been set.

### GetEndpoints

`func (o *AIModel) GetEndpoints() []string`

GetEndpoints returns the Endpoints field if non-nil, zero value otherwise.

### GetEndpointsOk

`func (o *AIModel) GetEndpointsOk() (*[]string, bool)`

GetEndpointsOk returns a tuple with the Endpoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoints

`func (o *AIModel) SetEndpoints(v []string)`

SetEndpoints sets Endpoints field to given value.

### HasEndpoints

`func (o *AIModel) HasEndpoints() bool`

HasEndpoints returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


