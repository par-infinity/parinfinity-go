# RevokeRcsMessageResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Revoked** | **bool** |  | 

## Methods

### NewRevokeRcsMessageResponse

`func NewRevokeRcsMessageResponse(id string, revoked bool, ) *RevokeRcsMessageResponse`

NewRevokeRcsMessageResponse instantiates a new RevokeRcsMessageResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRevokeRcsMessageResponseWithDefaults

`func NewRevokeRcsMessageResponseWithDefaults() *RevokeRcsMessageResponse`

NewRevokeRcsMessageResponseWithDefaults instantiates a new RevokeRcsMessageResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RevokeRcsMessageResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RevokeRcsMessageResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RevokeRcsMessageResponse) SetId(v string)`

SetId sets Id field to given value.


### GetRevoked

`func (o *RevokeRcsMessageResponse) GetRevoked() bool`

GetRevoked returns the Revoked field if non-nil, zero value otherwise.

### GetRevokedOk

`func (o *RevokeRcsMessageResponse) GetRevokedOk() (*bool, bool)`

GetRevokedOk returns a tuple with the Revoked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevoked

`func (o *RevokeRcsMessageResponse) SetRevoked(v bool)`

SetRevoked sets Revoked field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


