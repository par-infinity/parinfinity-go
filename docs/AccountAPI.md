# \AccountAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ClientBalance**](AccountAPI.md#ClientBalance) | **Get** /balance/ | Get Balance
[**ClientKYC**](AccountAPI.md#ClientKYC) | **Get** /kyc/{kyc_id}/ | Get KYC
[**ClientKYCs**](AccountAPI.md#ClientKYCs) | **Get** /kyc/ | Get KYC&#39;s
[**ClientKYCsPost**](AccountAPI.md#ClientKYCsPost) | **Post** /kyc/ | Create KYC
[**ClientKycDocuments**](AccountAPI.md#ClientKycDocuments) | **Post** /kyc/documents/ | Attach Document
[**KycTypes**](AccountAPI.md#KycTypes) | **Get** /kyc/types/ | Get KYC Types
[**SmsReports**](AccountAPI.md#SmsReports) | **Get** /reports/sms/ | Get SMS Reports
[**VoiceReports**](AccountAPI.md#VoiceReports) | **Get** /reports/voice/ | Get Voice Reports



## ClientBalance

> Balance ClientBalance(ctx).Execute()

Get Balance



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/par-infinity/parinfinity-go"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountAPI.ClientBalance(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountAPI.ClientBalance``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClientBalance`: Balance
	fmt.Fprintf(os.Stdout, "Response from `AccountAPI.ClientBalance`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiClientBalanceRequest struct via the builder pattern


### Return type

[**Balance**](Balance.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ClientKYC

> GetClientKYC ClientKYC(ctx, kycId).Execute()

Get KYC



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/par-infinity/parinfinity-go"
)

func main() {
	kycId := "kycId_example" // string | Unique ID of the KYC

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountAPI.ClientKYC(context.Background(), kycId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountAPI.ClientKYC``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClientKYC`: GetClientKYC
	fmt.Fprintf(os.Stdout, "Response from `AccountAPI.ClientKYC`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**kycId** | **string** | Unique ID of the KYC | 

### Other Parameters

Other parameters are passed through a pointer to a apiClientKYCRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetClientKYC**](GetClientKYC.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ClientKYCs

> GetClientKYCs ClientKYCs(ctx).PageNumber(pageNumber).PageSize(pageSize).Execute()

Get KYC's



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/par-infinity/parinfinity-go"
)

func main() {
	pageNumber := int32(56) // int32 | Page number, starting at 1 (optional) (default to 1)
	pageSize := int32(56) // int32 | Items per page (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountAPI.ClientKYCs(context.Background()).PageNumber(pageNumber).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountAPI.ClientKYCs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClientKYCs`: GetClientKYCs
	fmt.Fprintf(os.Stdout, "Response from `AccountAPI.ClientKYCs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiClientKYCsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageNumber** | **int32** | Page number, starting at 1 | [default to 1]
 **pageSize** | **int32** | Items per page | [default to 10]

### Return type

[**GetClientKYCs**](GetClientKYCs.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ClientKYCsPost

> CreateKYCResponse ClientKYCsPost(ctx).CreateKYCRequest(createKYCRequest).Execute()

Create KYC



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/par-infinity/parinfinity-go"
)

func main() {
	createKYCRequest := *openapiclient.NewCreateKYCRequest("KycType_example", "first", "last", "15553192312", "test@test.com", "USA", "1990-12-31") // CreateKYCRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountAPI.ClientKYCsPost(context.Background()).CreateKYCRequest(createKYCRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountAPI.ClientKYCsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClientKYCsPost`: CreateKYCResponse
	fmt.Fprintf(os.Stdout, "Response from `AccountAPI.ClientKYCsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiClientKYCsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createKYCRequest** | [**CreateKYCRequest**](CreateKYCRequest.md) |  | 

### Return type

[**CreateKYCResponse**](CreateKYCResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ClientKycDocuments

> UploadKYCDocumentResponse ClientKycDocuments(ctx).MediaFile(mediaFile).MediaName(mediaName).KycId(kycId).KycDocType(kycDocType).Execute()

Attach Document



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/par-infinity/parinfinity-go"
)

func main() {
	mediaFile := os.NewFile(1234, "some_file") // *os.File | 
	mediaName := "mediaName_example" // string | 
	kycId := "kycId_example" // string | 
	kycDocType := "kycDocType_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountAPI.ClientKycDocuments(context.Background()).MediaFile(mediaFile).MediaName(mediaName).KycId(kycId).KycDocType(kycDocType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountAPI.ClientKycDocuments``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClientKycDocuments`: UploadKYCDocumentResponse
	fmt.Fprintf(os.Stdout, "Response from `AccountAPI.ClientKycDocuments`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiClientKycDocumentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **mediaFile** | ***os.File** |  | 
 **mediaName** | **string** |  | 
 **kycId** | **string** |  | 
 **kycDocType** | **string** |  | 

### Return type

[**UploadKYCDocumentResponse**](UploadKYCDocumentResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## KycTypes

> GetKycTypes KycTypes(ctx).Execute()

Get KYC Types



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/par-infinity/parinfinity-go"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountAPI.KycTypes(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountAPI.KycTypes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `KycTypes`: GetKycTypes
	fmt.Fprintf(os.Stdout, "Response from `AccountAPI.KycTypes`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiKycTypesRequest struct via the builder pattern


### Return type

[**GetKycTypes**](GetKycTypes.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SmsReports

> GetSMSReports SmsReports(ctx).PageNumber(pageNumber).PageSize(pageSize).Sort(sort).StartDate(startDate).EndDate(endDate).CountryCode(countryCode).Source(source).Destination(destination).Direction(direction).Execute()

Get SMS Reports



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/par-infinity/parinfinity-go"
)

func main() {
	pageNumber := int32(56) // int32 | Page number, starting at 1 (optional) (default to 1)
	pageSize := int32(56) // int32 | Items per page (optional) (default to 10)
	sort := "country_code,destination" // string | One or more of `country_code`, `source`, `destination` and `direction`, separated by commas. A `-` before a field sorts descending. (optional)
	startDate := "01-01-2026" // string | First UTC day, DD-MM-YYYY. Default: 30 days before `end_date`. (optional)
	endDate := "01-01-2026" // string | Last UTC day, DD-MM-YYYY. Default: today. (optional)
	countryCode := "1" // string | Filter by Country Code (optional)
	source := "Test" // string | Filter by Source Address (optional)
	destination := "15559281231" // string | Filter by Destination (optional)
	direction := "direction_example" // string | Filter by Direction (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountAPI.SmsReports(context.Background()).PageNumber(pageNumber).PageSize(pageSize).Sort(sort).StartDate(startDate).EndDate(endDate).CountryCode(countryCode).Source(source).Destination(destination).Direction(direction).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountAPI.SmsReports``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SmsReports`: GetSMSReports
	fmt.Fprintf(os.Stdout, "Response from `AccountAPI.SmsReports`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSmsReportsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageNumber** | **int32** | Page number, starting at 1 | [default to 1]
 **pageSize** | **int32** | Items per page | [default to 10]
 **sort** | **string** | One or more of &#x60;country_code&#x60;, &#x60;source&#x60;, &#x60;destination&#x60; and &#x60;direction&#x60;, separated by commas. A &#x60;-&#x60; before a field sorts descending. | 
 **startDate** | **string** | First UTC day, DD-MM-YYYY. Default: 30 days before &#x60;end_date&#x60;. | 
 **endDate** | **string** | Last UTC day, DD-MM-YYYY. Default: today. | 
 **countryCode** | **string** | Filter by Country Code | 
 **source** | **string** | Filter by Source Address | 
 **destination** | **string** | Filter by Destination | 
 **direction** | **string** | Filter by Direction | 

### Return type

[**GetSMSReports**](GetSMSReports.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VoiceReports

> GetVoiceReports VoiceReports(ctx).StartDate(startDate).EndDate(endDate).PageNumber(pageNumber).PageSize(pageSize).Page(page).Limit(limit).Start(start).End(end).CountryCode(countryCode).Source(source).Destination(destination).Direction(direction).SourceIp(sourceIp).Caller(caller).Callee(callee).CallDirection(callDirection).Execute()

Get Voice Reports



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/par-infinity/parinfinity-go"
)

func main() {
	startDate := "01-01-2026" // string | Inclusive UTC start date.
	endDate := "31-01-2026" // string | Inclusive UTC end date; the range cannot exceed 31 days.
	pageNumber := int32(56) // int32 | Page number, starting at 1 (optional) (default to 1)
	pageSize := int32(56) // int32 | Items per page (optional) (default to 10)
	page := int32(56) // int32 | Backward-compatible alias of `page_number`. (optional)
	limit := int32(56) // int32 | Backward-compatible alias of `page_size`. (optional)
	start := "start_example" // string | Backward-compatible alias of `start_date`. (optional)
	end := "end_example" // string | Backward-compatible alias of `end_date`. (optional)
	countryCode := "1" // string | Filter by called-number country or area code. (optional)
	source := "441111111111" // string | Filter by caller number. Current reports use an exact match; legacy reports use a contains match. (optional)
	destination := "15559281231" // string | Filter by called number. Current reports use an exact match; legacy reports use a contains match. (optional)
	direction := "direction_example" // string | Filter by Direction (optional)
	sourceIp := "192.0.2.10" // string | Filter by caller IP. This filter applies to legacy reports only. (optional)
	caller := "caller_example" // string | Backward-compatible alias of `source`. (optional)
	callee := "callee_example" // string | Backward-compatible alias of `destination`. (optional)
	callDirection := "callDirection_example" // string | Backward-compatible alias of `direction`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AccountAPI.VoiceReports(context.Background()).StartDate(startDate).EndDate(endDate).PageNumber(pageNumber).PageSize(pageSize).Page(page).Limit(limit).Start(start).End(end).CountryCode(countryCode).Source(source).Destination(destination).Direction(direction).SourceIp(sourceIp).Caller(caller).Callee(callee).CallDirection(callDirection).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AccountAPI.VoiceReports``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VoiceReports`: GetVoiceReports
	fmt.Fprintf(os.Stdout, "Response from `AccountAPI.VoiceReports`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVoiceReportsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startDate** | **string** | Inclusive UTC start date. | 
 **endDate** | **string** | Inclusive UTC end date; the range cannot exceed 31 days. | 
 **pageNumber** | **int32** | Page number, starting at 1 | [default to 1]
 **pageSize** | **int32** | Items per page | [default to 10]
 **page** | **int32** | Backward-compatible alias of &#x60;page_number&#x60;. | 
 **limit** | **int32** | Backward-compatible alias of &#x60;page_size&#x60;. | 
 **start** | **string** | Backward-compatible alias of &#x60;start_date&#x60;. | 
 **end** | **string** | Backward-compatible alias of &#x60;end_date&#x60;. | 
 **countryCode** | **string** | Filter by called-number country or area code. | 
 **source** | **string** | Filter by caller number. Current reports use an exact match; legacy reports use a contains match. | 
 **destination** | **string** | Filter by called number. Current reports use an exact match; legacy reports use a contains match. | 
 **direction** | **string** | Filter by Direction | 
 **sourceIp** | **string** | Filter by caller IP. This filter applies to legacy reports only. | 
 **caller** | **string** | Backward-compatible alias of &#x60;source&#x60;. | 
 **callee** | **string** | Backward-compatible alias of &#x60;destination&#x60;. | 
 **callDirection** | **string** | Backward-compatible alias of &#x60;direction&#x60;. | 

### Return type

[**GetVoiceReports**](GetVoiceReports.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

