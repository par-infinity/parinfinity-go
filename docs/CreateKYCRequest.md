# CreateKYCRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**KycType** | **string** |  | 
**FirstName** | **string** |  | 
**LastName** | **string** |  | 
**PhoneNumber** | **string** |  | 
**EmailId** | **string** |  | 
**PersonalTaxId** | Pointer to **string** | Required for &#x60;individual&#x60;. | [optional] 
**PassportNumber** | Pointer to **string** | Required for &#x60;individual&#x60;. | [optional] 
**CountryResidence** | Pointer to **string** | Required for &#x60;individual&#x60;. Country name. | [optional] 
**BirthPlace** | **string** | Country name. | 
**DateOfBirth** | **string** | YYYY-MM-DD | 
**CompanyName** | Pointer to **string** | Required for &#x60;business&#x60;. | [optional] 
**RegistrationNumber** | Pointer to **string** | Required for &#x60;business&#x60;. | [optional] 
**TaxNumber** | Pointer to **string** | Required for &#x60;business&#x60;. | [optional] 
**CountryOfIncorporation** | Pointer to **string** | Required for &#x60;business&#x60;. Country name. | [optional] 
**CompanyWebsite** | Pointer to **string** | Optional, &#x60;business&#x60; only. | [optional] 
**CompanyAddress** | Pointer to **string** | Required for &#x60;business&#x60;. | [optional] 
**Description** | Pointer to **string** | Optional, &#x60;business&#x60; only. | [optional] 
**TaxId** | Pointer to **string** | Required for &#x60;business&#x60;. | [optional] 
**NationalIdNumber** | Pointer to **string** | Required for &#x60;business&#x60;. | [optional] 

## Methods

### NewCreateKYCRequest

`func NewCreateKYCRequest(kycType string, firstName string, lastName string, phoneNumber string, emailId string, birthPlace string, dateOfBirth string, ) *CreateKYCRequest`

NewCreateKYCRequest instantiates a new CreateKYCRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateKYCRequestWithDefaults

`func NewCreateKYCRequestWithDefaults() *CreateKYCRequest`

NewCreateKYCRequestWithDefaults instantiates a new CreateKYCRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKycType

`func (o *CreateKYCRequest) GetKycType() string`

GetKycType returns the KycType field if non-nil, zero value otherwise.

### GetKycTypeOk

`func (o *CreateKYCRequest) GetKycTypeOk() (*string, bool)`

GetKycTypeOk returns a tuple with the KycType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKycType

`func (o *CreateKYCRequest) SetKycType(v string)`

SetKycType sets KycType field to given value.


### GetFirstName

`func (o *CreateKYCRequest) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *CreateKYCRequest) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *CreateKYCRequest) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.


### GetLastName

`func (o *CreateKYCRequest) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *CreateKYCRequest) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *CreateKYCRequest) SetLastName(v string)`

SetLastName sets LastName field to given value.


### GetPhoneNumber

`func (o *CreateKYCRequest) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *CreateKYCRequest) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *CreateKYCRequest) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.


### GetEmailId

`func (o *CreateKYCRequest) GetEmailId() string`

GetEmailId returns the EmailId field if non-nil, zero value otherwise.

### GetEmailIdOk

`func (o *CreateKYCRequest) GetEmailIdOk() (*string, bool)`

GetEmailIdOk returns a tuple with the EmailId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailId

`func (o *CreateKYCRequest) SetEmailId(v string)`

SetEmailId sets EmailId field to given value.


### GetPersonalTaxId

`func (o *CreateKYCRequest) GetPersonalTaxId() string`

GetPersonalTaxId returns the PersonalTaxId field if non-nil, zero value otherwise.

### GetPersonalTaxIdOk

`func (o *CreateKYCRequest) GetPersonalTaxIdOk() (*string, bool)`

GetPersonalTaxIdOk returns a tuple with the PersonalTaxId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersonalTaxId

`func (o *CreateKYCRequest) SetPersonalTaxId(v string)`

SetPersonalTaxId sets PersonalTaxId field to given value.

### HasPersonalTaxId

`func (o *CreateKYCRequest) HasPersonalTaxId() bool`

HasPersonalTaxId returns a boolean if a field has been set.

### GetPassportNumber

`func (o *CreateKYCRequest) GetPassportNumber() string`

GetPassportNumber returns the PassportNumber field if non-nil, zero value otherwise.

### GetPassportNumberOk

`func (o *CreateKYCRequest) GetPassportNumberOk() (*string, bool)`

GetPassportNumberOk returns a tuple with the PassportNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassportNumber

`func (o *CreateKYCRequest) SetPassportNumber(v string)`

SetPassportNumber sets PassportNumber field to given value.

### HasPassportNumber

`func (o *CreateKYCRequest) HasPassportNumber() bool`

HasPassportNumber returns a boolean if a field has been set.

### GetCountryResidence

`func (o *CreateKYCRequest) GetCountryResidence() string`

GetCountryResidence returns the CountryResidence field if non-nil, zero value otherwise.

### GetCountryResidenceOk

`func (o *CreateKYCRequest) GetCountryResidenceOk() (*string, bool)`

GetCountryResidenceOk returns a tuple with the CountryResidence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryResidence

`func (o *CreateKYCRequest) SetCountryResidence(v string)`

SetCountryResidence sets CountryResidence field to given value.

### HasCountryResidence

`func (o *CreateKYCRequest) HasCountryResidence() bool`

HasCountryResidence returns a boolean if a field has been set.

### GetBirthPlace

`func (o *CreateKYCRequest) GetBirthPlace() string`

GetBirthPlace returns the BirthPlace field if non-nil, zero value otherwise.

### GetBirthPlaceOk

`func (o *CreateKYCRequest) GetBirthPlaceOk() (*string, bool)`

GetBirthPlaceOk returns a tuple with the BirthPlace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBirthPlace

`func (o *CreateKYCRequest) SetBirthPlace(v string)`

SetBirthPlace sets BirthPlace field to given value.


### GetDateOfBirth

`func (o *CreateKYCRequest) GetDateOfBirth() string`

GetDateOfBirth returns the DateOfBirth field if non-nil, zero value otherwise.

### GetDateOfBirthOk

`func (o *CreateKYCRequest) GetDateOfBirthOk() (*string, bool)`

GetDateOfBirthOk returns a tuple with the DateOfBirth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateOfBirth

`func (o *CreateKYCRequest) SetDateOfBirth(v string)`

SetDateOfBirth sets DateOfBirth field to given value.


### GetCompanyName

`func (o *CreateKYCRequest) GetCompanyName() string`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *CreateKYCRequest) GetCompanyNameOk() (*string, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *CreateKYCRequest) SetCompanyName(v string)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *CreateKYCRequest) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetRegistrationNumber

`func (o *CreateKYCRequest) GetRegistrationNumber() string`

GetRegistrationNumber returns the RegistrationNumber field if non-nil, zero value otherwise.

### GetRegistrationNumberOk

`func (o *CreateKYCRequest) GetRegistrationNumberOk() (*string, bool)`

GetRegistrationNumberOk returns a tuple with the RegistrationNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationNumber

`func (o *CreateKYCRequest) SetRegistrationNumber(v string)`

SetRegistrationNumber sets RegistrationNumber field to given value.

### HasRegistrationNumber

`func (o *CreateKYCRequest) HasRegistrationNumber() bool`

HasRegistrationNumber returns a boolean if a field has been set.

### GetTaxNumber

`func (o *CreateKYCRequest) GetTaxNumber() string`

GetTaxNumber returns the TaxNumber field if non-nil, zero value otherwise.

### GetTaxNumberOk

`func (o *CreateKYCRequest) GetTaxNumberOk() (*string, bool)`

GetTaxNumberOk returns a tuple with the TaxNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxNumber

`func (o *CreateKYCRequest) SetTaxNumber(v string)`

SetTaxNumber sets TaxNumber field to given value.

### HasTaxNumber

`func (o *CreateKYCRequest) HasTaxNumber() bool`

HasTaxNumber returns a boolean if a field has been set.

### GetCountryOfIncorporation

`func (o *CreateKYCRequest) GetCountryOfIncorporation() string`

GetCountryOfIncorporation returns the CountryOfIncorporation field if non-nil, zero value otherwise.

### GetCountryOfIncorporationOk

`func (o *CreateKYCRequest) GetCountryOfIncorporationOk() (*string, bool)`

GetCountryOfIncorporationOk returns a tuple with the CountryOfIncorporation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryOfIncorporation

`func (o *CreateKYCRequest) SetCountryOfIncorporation(v string)`

SetCountryOfIncorporation sets CountryOfIncorporation field to given value.

### HasCountryOfIncorporation

`func (o *CreateKYCRequest) HasCountryOfIncorporation() bool`

HasCountryOfIncorporation returns a boolean if a field has been set.

### GetCompanyWebsite

`func (o *CreateKYCRequest) GetCompanyWebsite() string`

GetCompanyWebsite returns the CompanyWebsite field if non-nil, zero value otherwise.

### GetCompanyWebsiteOk

`func (o *CreateKYCRequest) GetCompanyWebsiteOk() (*string, bool)`

GetCompanyWebsiteOk returns a tuple with the CompanyWebsite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyWebsite

`func (o *CreateKYCRequest) SetCompanyWebsite(v string)`

SetCompanyWebsite sets CompanyWebsite field to given value.

### HasCompanyWebsite

`func (o *CreateKYCRequest) HasCompanyWebsite() bool`

HasCompanyWebsite returns a boolean if a field has been set.

### GetCompanyAddress

`func (o *CreateKYCRequest) GetCompanyAddress() string`

GetCompanyAddress returns the CompanyAddress field if non-nil, zero value otherwise.

### GetCompanyAddressOk

`func (o *CreateKYCRequest) GetCompanyAddressOk() (*string, bool)`

GetCompanyAddressOk returns a tuple with the CompanyAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyAddress

`func (o *CreateKYCRequest) SetCompanyAddress(v string)`

SetCompanyAddress sets CompanyAddress field to given value.

### HasCompanyAddress

`func (o *CreateKYCRequest) HasCompanyAddress() bool`

HasCompanyAddress returns a boolean if a field has been set.

### GetDescription

`func (o *CreateKYCRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CreateKYCRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CreateKYCRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CreateKYCRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetTaxId

`func (o *CreateKYCRequest) GetTaxId() string`

GetTaxId returns the TaxId field if non-nil, zero value otherwise.

### GetTaxIdOk

`func (o *CreateKYCRequest) GetTaxIdOk() (*string, bool)`

GetTaxIdOk returns a tuple with the TaxId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxId

`func (o *CreateKYCRequest) SetTaxId(v string)`

SetTaxId sets TaxId field to given value.

### HasTaxId

`func (o *CreateKYCRequest) HasTaxId() bool`

HasTaxId returns a boolean if a field has been set.

### GetNationalIdNumber

`func (o *CreateKYCRequest) GetNationalIdNumber() string`

GetNationalIdNumber returns the NationalIdNumber field if non-nil, zero value otherwise.

### GetNationalIdNumberOk

`func (o *CreateKYCRequest) GetNationalIdNumberOk() (*string, bool)`

GetNationalIdNumberOk returns a tuple with the NationalIdNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNationalIdNumber

`func (o *CreateKYCRequest) SetNationalIdNumber(v string)`

SetNationalIdNumber sets NationalIdNumber field to given value.

### HasNationalIdNumber

`func (o *CreateKYCRequest) HasNationalIdNumber() bool`

HasNationalIdNumber returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


