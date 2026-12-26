# ListCallRecordingsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **string** |  | [optional] 
**TotalCount** | Pointer to **int32** |  | [optional] 
**Data** | Pointer to [**[]CallRecording**](CallRecording.md) |  | [optional] 
**Paging** | Pointer to [**Paging**](Paging.md) |  | [optional] 

## Methods

### NewListCallRecordingsResponse

`func NewListCallRecordingsResponse() *ListCallRecordingsResponse`

NewListCallRecordingsResponse instantiates a new ListCallRecordingsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListCallRecordingsResponseWithDefaults

`func NewListCallRecordingsResponseWithDefaults() *ListCallRecordingsResponse`

NewListCallRecordingsResponseWithDefaults instantiates a new ListCallRecordingsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *ListCallRecordingsResponse) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *ListCallRecordingsResponse) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *ListCallRecordingsResponse) SetDate(v string)`

SetDate sets Date field to given value.

### HasDate

`func (o *ListCallRecordingsResponse) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetTotalCount

`func (o *ListCallRecordingsResponse) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ListCallRecordingsResponse) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ListCallRecordingsResponse) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *ListCallRecordingsResponse) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.

### GetData

`func (o *ListCallRecordingsResponse) GetData() []CallRecording`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListCallRecordingsResponse) GetDataOk() (*[]CallRecording, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListCallRecordingsResponse) SetData(v []CallRecording)`

SetData sets Data field to given value.

### HasData

`func (o *ListCallRecordingsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetPaging

`func (o *ListCallRecordingsResponse) GetPaging() Paging`

GetPaging returns the Paging field if non-nil, zero value otherwise.

### GetPagingOk

`func (o *ListCallRecordingsResponse) GetPagingOk() (*Paging, bool)`

GetPagingOk returns a tuple with the Paging field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaging

`func (o *ListCallRecordingsResponse) SetPaging(v Paging)`

SetPaging sets Paging field to given value.

### HasPaging

`func (o *ListCallRecordingsResponse) HasPaging() bool`

HasPaging returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


