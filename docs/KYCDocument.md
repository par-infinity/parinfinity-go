# KYCDocument

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**KycType** | Pointer to **string** | The document type (&#x60;GET /kyc/types/&#x60;). | [optional] 
**FileType** | Pointer to **string** |  | [optional] 

## Methods

### NewKYCDocument

`func NewKYCDocument() *KYCDocument`

NewKYCDocument instantiates a new KYCDocument object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewKYCDocumentWithDefaults

`func NewKYCDocumentWithDefaults() *KYCDocument`

NewKYCDocumentWithDefaults instantiates a new KYCDocument object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *KYCDocument) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *KYCDocument) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *KYCDocument) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *KYCDocument) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKycType

`func (o *KYCDocument) GetKycType() string`

GetKycType returns the KycType field if non-nil, zero value otherwise.

### GetKycTypeOk

`func (o *KYCDocument) GetKycTypeOk() (*string, bool)`

GetKycTypeOk returns a tuple with the KycType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKycType

`func (o *KYCDocument) SetKycType(v string)`

SetKycType sets KycType field to given value.

### HasKycType

`func (o *KYCDocument) HasKycType() bool`

HasKycType returns a boolean if a field has been set.

### GetFileType

`func (o *KYCDocument) GetFileType() string`

GetFileType returns the FileType field if non-nil, zero value otherwise.

### GetFileTypeOk

`func (o *KYCDocument) GetFileTypeOk() (*string, bool)`

GetFileTypeOk returns a tuple with the FileType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileType

`func (o *KYCDocument) SetFileType(v string)`

SetFileType sets FileType field to given value.

### HasFileType

`func (o *KYCDocument) HasFileType() bool`

HasFileType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


