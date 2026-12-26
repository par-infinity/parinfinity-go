# ClientKYC

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | For both Business and Individual | [optional] 
**KycType** | Pointer to **string** | For both Business and Individual | [optional] 
**DateSubmitted** | Pointer to **string** | For both Business and Individual | [optional] 
**ExpiryDate** | Pointer to **string** | For both Business and Individual | [optional] 
**FirstName** | Pointer to **string** | For both Business and Individual | [optional] 
**LastName** | Pointer to **string** | For both Business and Individual | [optional] 
**PhoneNumber** | Pointer to **string** | For both Business and Individual | [optional] 
**EmailId** | Pointer to **string** | For both Business and Individual | [optional] 
**PersonalTaxId** | Pointer to **string** | For Individual | [optional] 
**PassportNumber** | Pointer to **string** | For Individual | [optional] 
**CountryResidence** | Pointer to **string** | For both Business and Individual | [optional] 
**BirthPlace** | Pointer to **string** | For both Business and Individual | [optional] 
**DateOfBirth** | Pointer to **string** | For both Business and Individual | [optional] 
**CompanyName** | Pointer to **string** | For business | [optional] 
**RegistrationNumber** | Pointer to **string** | For business | [optional] 
**TaxNumber** | Pointer to **string** | For business | [optional] 
**CountryOfIncorporation** | Pointer to **string** | For business | [optional] 
**CompanyWebsite** | Pointer to **string** | For business | [optional] 
**CompanyAddress** | Pointer to **string** | For business | [optional] 
**Description** | Pointer to **string** | For business | [optional] 
**NationalIdNumber** | Pointer to **string** | For business | [optional] 
**Status** | Pointer to **string** | For both Business and Individual | [optional] 
**TaxId** | Pointer to **string** | Business only. | [optional] 
**Docs** | Pointer to [**[]KYCDocument**](KYCDocument.md) | The uploaded documents. | [optional] 

## Methods

### NewClientKYC

`func NewClientKYC() *ClientKYC`

NewClientKYC instantiates a new ClientKYC object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientKYCWithDefaults

`func NewClientKYCWithDefaults() *ClientKYC`

NewClientKYCWithDefaults instantiates a new ClientKYC object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ClientKYC) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ClientKYC) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ClientKYC) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ClientKYC) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKycType

`func (o *ClientKYC) GetKycType() string`

GetKycType returns the KycType field if non-nil, zero value otherwise.

### GetKycTypeOk

`func (o *ClientKYC) GetKycTypeOk() (*string, bool)`

GetKycTypeOk returns a tuple with the KycType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKycType

`func (o *ClientKYC) SetKycType(v string)`

SetKycType sets KycType field to given value.

### HasKycType

`func (o *ClientKYC) HasKycType() bool`

HasKycType returns a boolean if a field has been set.

### GetDateSubmitted

`func (o *ClientKYC) GetDateSubmitted() string`

GetDateSubmitted returns the DateSubmitted field if non-nil, zero value otherwise.

### GetDateSubmittedOk

`func (o *ClientKYC) GetDateSubmittedOk() (*string, bool)`

GetDateSubmittedOk returns a tuple with the DateSubmitted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateSubmitted

`func (o *ClientKYC) SetDateSubmitted(v string)`

SetDateSubmitted sets DateSubmitted field to given value.

### HasDateSubmitted

`func (o *ClientKYC) HasDateSubmitted() bool`

HasDateSubmitted returns a boolean if a field has been set.

### GetExpiryDate

`func (o *ClientKYC) GetExpiryDate() string`

GetExpiryDate returns the ExpiryDate field if non-nil, zero value otherwise.

### GetExpiryDateOk

`func (o *ClientKYC) GetExpiryDateOk() (*string, bool)`

GetExpiryDateOk returns a tuple with the ExpiryDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiryDate

`func (o *ClientKYC) SetExpiryDate(v string)`

SetExpiryDate sets ExpiryDate field to given value.

### HasExpiryDate

`func (o *ClientKYC) HasExpiryDate() bool`

HasExpiryDate returns a boolean if a field has been set.

### GetFirstName

`func (o *ClientKYC) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *ClientKYC) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *ClientKYC) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *ClientKYC) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *ClientKYC) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *ClientKYC) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *ClientKYC) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *ClientKYC) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *ClientKYC) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *ClientKYC) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *ClientKYC) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *ClientKYC) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetEmailId

`func (o *ClientKYC) GetEmailId() string`

GetEmailId returns the EmailId field if non-nil, zero value otherwise.

### GetEmailIdOk

`func (o *ClientKYC) GetEmailIdOk() (*string, bool)`

GetEmailIdOk returns a tuple with the EmailId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailId

`func (o *ClientKYC) SetEmailId(v string)`

SetEmailId sets EmailId field to given value.

### HasEmailId

`func (o *ClientKYC) HasEmailId() bool`

HasEmailId returns a boolean if a field has been set.

### GetPersonalTaxId

`func (o *ClientKYC) GetPersonalTaxId() string`

GetPersonalTaxId returns the PersonalTaxId field if non-nil, zero value otherwise.

### GetPersonalTaxIdOk

`func (o *ClientKYC) GetPersonalTaxIdOk() (*string, bool)`

GetPersonalTaxIdOk returns a tuple with the PersonalTaxId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersonalTaxId

`func (o *ClientKYC) SetPersonalTaxId(v string)`

SetPersonalTaxId sets PersonalTaxId field to given value.

### HasPersonalTaxId

`func (o *ClientKYC) HasPersonalTaxId() bool`

HasPersonalTaxId returns a boolean if a field has been set.

### GetPassportNumber

`func (o *ClientKYC) GetPassportNumber() string`

GetPassportNumber returns the PassportNumber field if non-nil, zero value otherwise.

### GetPassportNumberOk

`func (o *ClientKYC) GetPassportNumberOk() (*string, bool)`

GetPassportNumberOk returns a tuple with the PassportNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassportNumber

`func (o *ClientKYC) SetPassportNumber(v string)`

SetPassportNumber sets PassportNumber field to given value.

### HasPassportNumber

`func (o *ClientKYC) HasPassportNumber() bool`

HasPassportNumber returns a boolean if a field has been set.

### GetCountryResidence

`func (o *ClientKYC) GetCountryResidence() string`

GetCountryResidence returns the CountryResidence field if non-nil, zero value otherwise.

### GetCountryResidenceOk

`func (o *ClientKYC) GetCountryResidenceOk() (*string, bool)`

GetCountryResidenceOk returns a tuple with the CountryResidence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryResidence

`func (o *ClientKYC) SetCountryResidence(v string)`

SetCountryResidence sets CountryResidence field to given value.

### HasCountryResidence

`func (o *ClientKYC) HasCountryResidence() bool`

HasCountryResidence returns a boolean if a field has been set.

### GetBirthPlace

`func (o *ClientKYC) GetBirthPlace() string`

GetBirthPlace returns the BirthPlace field if non-nil, zero value otherwise.

### GetBirthPlaceOk

`func (o *ClientKYC) GetBirthPlaceOk() (*string, bool)`

GetBirthPlaceOk returns a tuple with the BirthPlace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBirthPlace

`func (o *ClientKYC) SetBirthPlace(v string)`

SetBirthPlace sets BirthPlace field to given value.

### HasBirthPlace

`func (o *ClientKYC) HasBirthPlace() bool`

HasBirthPlace returns a boolean if a field has been set.

### GetDateOfBirth

`func (o *ClientKYC) GetDateOfBirth() string`

GetDateOfBirth returns the DateOfBirth field if non-nil, zero value otherwise.

### GetDateOfBirthOk

`func (o *ClientKYC) GetDateOfBirthOk() (*string, bool)`

GetDateOfBirthOk returns a tuple with the DateOfBirth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateOfBirth

`func (o *ClientKYC) SetDateOfBirth(v string)`

SetDateOfBirth sets DateOfBirth field to given value.

### HasDateOfBirth

`func (o *ClientKYC) HasDateOfBirth() bool`

HasDateOfBirth returns a boolean if a field has been set.

### GetCompanyName

`func (o *ClientKYC) GetCompanyName() string`

GetCompanyName returns the CompanyName field if non-nil, zero value otherwise.

### GetCompanyNameOk

`func (o *ClientKYC) GetCompanyNameOk() (*string, bool)`

GetCompanyNameOk returns a tuple with the CompanyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyName

`func (o *ClientKYC) SetCompanyName(v string)`

SetCompanyName sets CompanyName field to given value.

### HasCompanyName

`func (o *ClientKYC) HasCompanyName() bool`

HasCompanyName returns a boolean if a field has been set.

### GetRegistrationNumber

`func (o *ClientKYC) GetRegistrationNumber() string`

GetRegistrationNumber returns the RegistrationNumber field if non-nil, zero value otherwise.

### GetRegistrationNumberOk

`func (o *ClientKYC) GetRegistrationNumberOk() (*string, bool)`

GetRegistrationNumberOk returns a tuple with the RegistrationNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationNumber

`func (o *ClientKYC) SetRegistrationNumber(v string)`

SetRegistrationNumber sets RegistrationNumber field to given value.

### HasRegistrationNumber

`func (o *ClientKYC) HasRegistrationNumber() bool`

HasRegistrationNumber returns a boolean if a field has been set.

### GetTaxNumber

`func (o *ClientKYC) GetTaxNumber() string`

GetTaxNumber returns the TaxNumber field if non-nil, zero value otherwise.

### GetTaxNumberOk

`func (o *ClientKYC) GetTaxNumberOk() (*string, bool)`

GetTaxNumberOk returns a tuple with the TaxNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxNumber

`func (o *ClientKYC) SetTaxNumber(v string)`

SetTaxNumber sets TaxNumber field to given value.

### HasTaxNumber

`func (o *ClientKYC) HasTaxNumber() bool`

HasTaxNumber returns a boolean if a field has been set.

### GetCountryOfIncorporation

`func (o *ClientKYC) GetCountryOfIncorporation() string`

GetCountryOfIncorporation returns the CountryOfIncorporation field if non-nil, zero value otherwise.

### GetCountryOfIncorporationOk

`func (o *ClientKYC) GetCountryOfIncorporationOk() (*string, bool)`

GetCountryOfIncorporationOk returns a tuple with the CountryOfIncorporation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryOfIncorporation

`func (o *ClientKYC) SetCountryOfIncorporation(v string)`

SetCountryOfIncorporation sets CountryOfIncorporation field to given value.

### HasCountryOfIncorporation

`func (o *ClientKYC) HasCountryOfIncorporation() bool`

HasCountryOfIncorporation returns a boolean if a field has been set.

### GetCompanyWebsite

`func (o *ClientKYC) GetCompanyWebsite() string`

GetCompanyWebsite returns the CompanyWebsite field if non-nil, zero value otherwise.

### GetCompanyWebsiteOk

`func (o *ClientKYC) GetCompanyWebsiteOk() (*string, bool)`

GetCompanyWebsiteOk returns a tuple with the CompanyWebsite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyWebsite

`func (o *ClientKYC) SetCompanyWebsite(v string)`

SetCompanyWebsite sets CompanyWebsite field to given value.

### HasCompanyWebsite

`func (o *ClientKYC) HasCompanyWebsite() bool`

HasCompanyWebsite returns a boolean if a field has been set.

### GetCompanyAddress

`func (o *ClientKYC) GetCompanyAddress() string`

GetCompanyAddress returns the CompanyAddress field if non-nil, zero value otherwise.

### GetCompanyAddressOk

`func (o *ClientKYC) GetCompanyAddressOk() (*string, bool)`

GetCompanyAddressOk returns a tuple with the CompanyAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompanyAddress

`func (o *ClientKYC) SetCompanyAddress(v string)`

SetCompanyAddress sets CompanyAddress field to given value.

### HasCompanyAddress

`func (o *ClientKYC) HasCompanyAddress() bool`

HasCompanyAddress returns a boolean if a field has been set.

### GetDescription

`func (o *ClientKYC) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ClientKYC) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ClientKYC) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ClientKYC) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetNationalIdNumber

`func (o *ClientKYC) GetNationalIdNumber() string`

GetNationalIdNumber returns the NationalIdNumber field if non-nil, zero value otherwise.

### GetNationalIdNumberOk

`func (o *ClientKYC) GetNationalIdNumberOk() (*string, bool)`

GetNationalIdNumberOk returns a tuple with the NationalIdNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNationalIdNumber

`func (o *ClientKYC) SetNationalIdNumber(v string)`

SetNationalIdNumber sets NationalIdNumber field to given value.

### HasNationalIdNumber

`func (o *ClientKYC) HasNationalIdNumber() bool`

HasNationalIdNumber returns a boolean if a field has been set.

### GetStatus

`func (o *ClientKYC) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ClientKYC) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ClientKYC) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ClientKYC) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTaxId

`func (o *ClientKYC) GetTaxId() string`

GetTaxId returns the TaxId field if non-nil, zero value otherwise.

### GetTaxIdOk

`func (o *ClientKYC) GetTaxIdOk() (*string, bool)`

GetTaxIdOk returns a tuple with the TaxId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxId

`func (o *ClientKYC) SetTaxId(v string)`

SetTaxId sets TaxId field to given value.

### HasTaxId

`func (o *ClientKYC) HasTaxId() bool`

HasTaxId returns a boolean if a field has been set.

### GetDocs

`func (o *ClientKYC) GetDocs() []KYCDocument`

GetDocs returns the Docs field if non-nil, zero value otherwise.

### GetDocsOk

`func (o *ClientKYC) GetDocsOk() (*[]KYCDocument, bool)`

GetDocsOk returns a tuple with the Docs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocs

`func (o *ClientKYC) SetDocs(v []KYCDocument)`

SetDocs sets Docs field to given value.

### HasDocs

`func (o *ClientKYC) HasDocs() bool`

HasDocs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


