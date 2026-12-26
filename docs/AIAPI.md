# \AIAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateChatCompletion**](AIAPI.md#CreateChatCompletion) | **Post** /ai/chat/completions/ | Chat completion
[**CreateTranscription**](AIAPI.md#CreateTranscription) | **Post** /ai/audio/transcriptions/ | Transcribe audio
[**GetAIRequest**](AIAPI.md#GetAIRequest) | **Get** /ai/requests/{request_id}/ | Get an AI request



## CreateChatCompletion

> AIRequest CreateChatCompletion(ctx).IdempotencyKey(idempotencyKey).ChatCompletionRequest(chatCompletionRequest).Execute()

Chat completion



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
	idempotencyKey := "order-1042-summary" // string | 8 to 128 characters, different for each new request.
	chatCompletionRequest := *openapiclient.NewChatCompletionRequest("your-model", []openapiclient.ChatMessage{*openapiclient.NewChatMessage("Role_example")}) // ChatCompletionRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIAPI.CreateChatCompletion(context.Background()).IdempotencyKey(idempotencyKey).ChatCompletionRequest(chatCompletionRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIAPI.CreateChatCompletion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateChatCompletion`: AIRequest
	fmt.Fprintf(os.Stdout, "Response from `AIAPI.CreateChatCompletion`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateChatCompletionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **idempotencyKey** | **string** | 8 to 128 characters, different for each new request. | 
 **chatCompletionRequest** | [**ChatCompletionRequest**](ChatCompletionRequest.md) |  | 

### Return type

[**AIRequest**](AIRequest.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateTranscription

> AIRequest CreateTranscription(ctx).IdempotencyKey(idempotencyKey).File(file).Model(model).ExtraArgs(extraArgs).Async(async).Execute()

Transcribe audio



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
	idempotencyKey := "order-1042-summary" // string | 8 to 128 characters, different for each new request.
	file := os.NewFile(1234, "some_file") // *os.File | The audio file. Size and length are limited by your account.
	model := "model_example" // string | A model enabled for your account.
	extraArgs := "extraArgs_example" // string | Optional JSON text with `language`, `prompt` or `temperature`. (optional)
	async := "async_example" // string | `false`: wait for the result. (optional) (default to "true")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIAPI.CreateTranscription(context.Background()).IdempotencyKey(idempotencyKey).File(file).Model(model).ExtraArgs(extraArgs).Async(async).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIAPI.CreateTranscription``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTranscription`: AIRequest
	fmt.Fprintf(os.Stdout, "Response from `AIAPI.CreateTranscription`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateTranscriptionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **idempotencyKey** | **string** | 8 to 128 characters, different for each new request. | 
 **file** | ***os.File** | The audio file. Size and length are limited by your account. | 
 **model** | **string** | A model enabled for your account. | 
 **extraArgs** | **string** | Optional JSON text with &#x60;language&#x60;, &#x60;prompt&#x60; or &#x60;temperature&#x60;. | 
 **async** | **string** | &#x60;false&#x60;: wait for the result. | [default to &quot;true&quot;]

### Return type

[**AIRequest**](AIRequest.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAIRequest

> AIRequest GetAIRequest(ctx, requestId).Execute()

Get an AI request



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
	requestId := "requestId_example" // string | `request_id` from the answer of the request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIAPI.GetAIRequest(context.Background(), requestId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIAPI.GetAIRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIRequest`: AIRequest
	fmt.Fprintf(os.Stdout, "Response from `AIAPI.GetAIRequest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**requestId** | **string** | &#x60;request_id&#x60; from the answer of the request | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AIRequest**](AIRequest.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

