# \WhatsAppAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SendWhatsappMessage**](WhatsAppAPI.md#SendWhatsappMessage) | **Post** /whatsapp/send/ | Send a WhatsApp message
[**WhatsappBusiness**](WhatsAppAPI.md#WhatsappBusiness) | **Get** /whatsapp/business/{business_id}/ | Get a WhatsApp business
[**WhatsappBusinesses**](WhatsAppAPI.md#WhatsappBusinesses) | **Get** /whatsapp/business/ | List WhatsApp businesses
[**WhatsappInteractive**](WhatsAppAPI.md#WhatsappInteractive) | **Get** /whatsapp/interactive/{interactive_id}/ | Get an interactive message
[**WhatsappInteractives**](WhatsAppAPI.md#WhatsappInteractives) | **Get** /whatsapp/interactives/ | List interactive messages
[**WhatsappMessageStatus**](WhatsAppAPI.md#WhatsappMessageStatus) | **Get** /whatsapp/status/ | Get the status of a WhatsApp message
[**WhatsappNumber**](WhatsAppAPI.md#WhatsappNumber) | **Get** /whatsapp/number/{number_id}/ | Get a WhatsApp number
[**WhatsappNumbers**](WhatsAppAPI.md#WhatsappNumbers) | **Get** /whatsapp/numbers/ | List WhatsApp numbers
[**WhatsappTemplate**](WhatsAppAPI.md#WhatsappTemplate) | **Get** /whatsapp/template/{template_id}/ | Get a WhatsApp template
[**WhatsappTemplates**](WhatsAppAPI.md#WhatsappTemplates) | **Get** /whatsapp/templates/ | List WhatsApp templates



## SendWhatsappMessage

> SendWhatsappMessageResponse SendWhatsappMessage(ctx).SendWhatsappMessageRequest(sendWhatsappMessageRequest).Execute()

Send a WhatsApp message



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
	sendWhatsappMessageRequest := *openapiclient.NewSendWhatsappMessageRequest("text", "15551234567", "12025550123") // SendWhatsappMessageRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WhatsAppAPI.SendWhatsappMessage(context.Background()).SendWhatsappMessageRequest(sendWhatsappMessageRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.SendWhatsappMessage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendWhatsappMessage`: SendWhatsappMessageResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.SendWhatsappMessage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendWhatsappMessageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **sendWhatsappMessageRequest** | [**SendWhatsappMessageRequest**](SendWhatsappMessageRequest.md) |  | 

### Return type

[**SendWhatsappMessageResponse**](SendWhatsappMessageResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappBusiness

> ListWhatsappBusinessesResponse WhatsappBusiness(ctx, businessId).Execute()

Get a WhatsApp business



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
	businessId := "businessId_example" // string | `business_id` from **List WhatsApp businesses**

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WhatsAppAPI.WhatsappBusiness(context.Background(), businessId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappBusiness``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappBusiness`: ListWhatsappBusinessesResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappBusiness`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**businessId** | **string** | &#x60;business_id&#x60; from **List WhatsApp businesses** | 

### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappBusinessRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ListWhatsappBusinessesResponse**](ListWhatsappBusinessesResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappBusinesses

> ListWhatsappBusinessesResponse WhatsappBusinesses(ctx).Execute()

List WhatsApp businesses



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
	resp, r, err := apiClient.WhatsAppAPI.WhatsappBusinesses(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappBusinesses``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappBusinesses`: ListWhatsappBusinessesResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappBusinesses`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappBusinessesRequest struct via the builder pattern


### Return type

[**ListWhatsappBusinessesResponse**](ListWhatsappBusinessesResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappInteractive

> GetWhatsappInteractiveResponse WhatsappInteractive(ctx, interactiveId).Execute()

Get an interactive message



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
	interactiveId := "interactiveId_example" // string | `interactive_id` from **List interactive messages**

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WhatsAppAPI.WhatsappInteractive(context.Background(), interactiveId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappInteractive``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappInteractive`: GetWhatsappInteractiveResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappInteractive`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**interactiveId** | **string** | &#x60;interactive_id&#x60; from **List interactive messages** | 

### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappInteractiveRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetWhatsappInteractiveResponse**](GetWhatsappInteractiveResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappInteractives

> ListWhatsappInteractivesResponse WhatsappInteractives(ctx).Execute()

List interactive messages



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
	resp, r, err := apiClient.WhatsAppAPI.WhatsappInteractives(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappInteractives``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappInteractives`: ListWhatsappInteractivesResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappInteractives`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappInteractivesRequest struct via the builder pattern


### Return type

[**ListWhatsappInteractivesResponse**](ListWhatsappInteractivesResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappMessageStatus

> GetWhatsappMessageStatusResponse WhatsappMessageStatus(ctx).MessageId(messageId).Execute()

Get the status of a WhatsApp message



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
	messageId := "0b7f2c3e-6a41-4c2d-9d55-2f1e8a7b9c10" // string | `id` or `wa_id` from **Send a WhatsApp message**

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WhatsAppAPI.WhatsappMessageStatus(context.Background()).MessageId(messageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappMessageStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappMessageStatus`: GetWhatsappMessageStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappMessageStatus`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappMessageStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **messageId** | **string** | &#x60;id&#x60; or &#x60;wa_id&#x60; from **Send a WhatsApp message** | 

### Return type

[**GetWhatsappMessageStatusResponse**](GetWhatsappMessageStatusResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappNumber

> ListWhatsappNumbersResponse WhatsappNumber(ctx, numberId).Execute()

Get a WhatsApp number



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
	numberId := "numberId_example" // string | `phone_number_id` from **List WhatsApp numbers**

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WhatsAppAPI.WhatsappNumber(context.Background(), numberId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappNumber``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappNumber`: ListWhatsappNumbersResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappNumber`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**numberId** | **string** | &#x60;phone_number_id&#x60; from **List WhatsApp numbers** | 

### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappNumberRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ListWhatsappNumbersResponse**](ListWhatsappNumbersResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappNumbers

> ListWhatsappNumbersResponse WhatsappNumbers(ctx).Execute()

List WhatsApp numbers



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
	resp, r, err := apiClient.WhatsAppAPI.WhatsappNumbers(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappNumbers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappNumbers`: ListWhatsappNumbersResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappNumbers`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappNumbersRequest struct via the builder pattern


### Return type

[**ListWhatsappNumbersResponse**](ListWhatsappNumbersResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappTemplate

> GetWhatsappTemplateResponse WhatsappTemplate(ctx, templateId).Execute()

Get a WhatsApp template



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
	templateId := "templateId_example" // string | `template_id` from **List WhatsApp templates**

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WhatsAppAPI.WhatsappTemplate(context.Background(), templateId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappTemplate`: GetWhatsappTemplateResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | &#x60;template_id&#x60; from **List WhatsApp templates** | 

### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetWhatsappTemplateResponse**](GetWhatsappTemplateResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WhatsappTemplates

> ListWhatsappTemplatesResponse WhatsappTemplates(ctx).Execute()

List WhatsApp templates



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
	resp, r, err := apiClient.WhatsAppAPI.WhatsappTemplates(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WhatsAppAPI.WhatsappTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WhatsappTemplates`: ListWhatsappTemplatesResponse
	fmt.Fprintf(os.Stdout, "Response from `WhatsAppAPI.WhatsappTemplates`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiWhatsappTemplatesRequest struct via the builder pattern


### Return type

[**ListWhatsappTemplatesResponse**](ListWhatsappTemplatesResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

