# GetVoiceReports

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]VoiceCallRecord**](VoiceCallRecord.md) | Voice CDRs. Optional fields vary between current and legacy report backends. | 
**TotalCount** | **int32** |  | 
**PageSize** | **int32** |  | 
**PageNumber** | **int32** |  | 
**Paging** | Pointer to [**Paging**](Paging.md) |  | [optional] 

## Methods

### NewGetVoiceReports

`func NewGetVoiceReports(data []VoiceCallRecord, totalCount int32, pageSize int32, pageNumber int32, ) *GetVoiceReports`

NewGetVoiceReports instantiates a new GetVoiceReports object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetVoiceReportsWithDefaults

`func NewGetVoiceReportsWithDefaults() *GetVoiceReports`

NewGetVoiceReportsWithDefaults instantiates a new GetVoiceReports object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *GetVoiceReports) GetData() []VoiceCallRecord`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GetVoiceReports) GetDataOk() (*[]VoiceCallRecord, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GetVoiceReports) SetData(v []VoiceCallRecord)`

SetData sets Data field to given value.


### GetTotalCount

`func (o *GetVoiceReports) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *GetVoiceReports) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *GetVoiceReports) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.


### GetPageSize

`func (o *GetVoiceReports) GetPageSize() int32`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *GetVoiceReports) GetPageSizeOk() (*int32, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *GetVoiceReports) SetPageSize(v int32)`

SetPageSize sets PageSize field to given value.


### GetPageNumber

`func (o *GetVoiceReports) GetPageNumber() int32`

GetPageNumber returns the PageNumber field if non-nil, zero value otherwise.

### GetPageNumberOk

`func (o *GetVoiceReports) GetPageNumberOk() (*int32, bool)`

GetPageNumberOk returns a tuple with the PageNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageNumber

`func (o *GetVoiceReports) SetPageNumber(v int32)`

SetPageNumber sets PageNumber field to given value.


### GetPaging

`func (o *GetVoiceReports) GetPaging() Paging`

GetPaging returns the Paging field if non-nil, zero value otherwise.

### GetPagingOk

`func (o *GetVoiceReports) GetPagingOk() (*Paging, bool)`

GetPagingOk returns a tuple with the Paging field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaging

`func (o *GetVoiceReports) SetPaging(v Paging)`

SetPaging sets Paging field to given value.

### HasPaging

`func (o *GetVoiceReports) HasPaging() bool`

HasPaging returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


