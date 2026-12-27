# SendRcsMessageResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Status** | **string** |  | 
**Error** | Pointer to **string** |  | [optional] 
**ErrorCode** | Pointer to **string** | Google&#39;s HTTP status, empty when there is no error or no answer | [optional] 

## Methods

### NewSendRcsMessageResponse

`func NewSendRcsMessageResponse(id string, status string, ) *SendRcsMessageResponse`

NewSendRcsMessageResponse instantiates a new SendRcsMessageResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSendRcsMessageResponseWithDefaults

`func NewSendRcsMessageResponseWithDefaults() *SendRcsMessageResponse`

NewSendRcsMessageResponseWithDefaults instantiates a new SendRcsMessageResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SendRcsMessageResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SendRcsMessageResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SendRcsMessageResponse) SetId(v string)`

SetId sets Id field to given value.


### GetStatus

`func (o *SendRcsMessageResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SendRcsMessageResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SendRcsMessageResponse) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetError

`func (o *SendRcsMessageResponse) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *SendRcsMessageResponse) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *SendRcsMessageResponse) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *SendRcsMessageResponse) HasError() bool`

HasError returns a boolean if a field has been set.

### GetErrorCode

`func (o *SendRcsMessageResponse) GetErrorCode() string`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *SendRcsMessageResponse) GetErrorCodeOk() (*string, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *SendRcsMessageResponse) SetErrorCode(v string)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *SendRcsMessageResponse) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


