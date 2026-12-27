# \AIAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateChatCompletion**](AIAPI.md#CreateChatCompletion) | **Post** /ai/chat/completions/ | Chat completion
[**CreateOpenAIChatCompletion**](AIAPI.md#CreateOpenAIChatCompletion) | **Post** /ai/openai/chat/completions/ | Chat completion (OpenAI format)
[**CreateOpenAITranscription**](AIAPI.md#CreateOpenAITranscription) | **Post** /ai/openai/audio/transcriptions/ | Transcribe audio (OpenAI format)
[**CreateTranscription**](AIAPI.md#CreateTranscription) | **Post** /ai/audio/transcriptions/ | Transcribe audio
[**GetAIModel**](AIAPI.md#GetAIModel) | **Get** /ai/openai/models/{model_id}/ | Get a model (OpenAI format)
[**GetAIRequest**](AIAPI.md#GetAIRequest) | **Get** /ai/requests/{request_id}/ | Get an AI request
[**ListAIModels**](AIAPI.md#ListAIModels) | **Get** /ai/openai/models/ | List models (OpenAI format)



## CreateChatCompletion

> AIRequest CreateChatCompletion(ctx).ChatCompletionRequest(chatCompletionRequest).IdempotencyKey(idempotencyKey).Execute()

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
	chatCompletionRequest := *openapiclient.NewChatCompletionRequest("your-model", []openapiclient.ChatMessage{*openapiclient.NewChatMessage("Role_example")}) // ChatCompletionRequest | 
	idempotencyKey := "order-1042-summary" // string | Optional, 8 to 128 characters, different for each new request. A repeat with the same key gets the first answer and is charged once. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIAPI.CreateChatCompletion(context.Background()).ChatCompletionRequest(chatCompletionRequest).IdempotencyKey(idempotencyKey).Execute()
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
 **chatCompletionRequest** | [**ChatCompletionRequest**](ChatCompletionRequest.md) |  | 
 **idempotencyKey** | **string** | Optional, 8 to 128 characters, different for each new request. A repeat with the same key gets the first answer and is charged once. | 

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


## CreateOpenAIChatCompletion

> OpenAIChatResponse CreateOpenAIChatCompletion(ctx).OpenAIChatRequest(openAIChatRequest).IdempotencyKey(idempotencyKey).Execute()

Chat completion (OpenAI format)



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
	openAIChatRequest := *openapiclient.NewOpenAIChatRequest("your-model", []openapiclient.ChatMessage{*openapiclient.NewChatMessage("Role_example")}) // OpenAIChatRequest | 
	idempotencyKey := "order-1042-summary" // string | Optional, 8 to 128 characters, different for each new request. A repeat with the same key gets the first answer and is charged once. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIAPI.CreateOpenAIChatCompletion(context.Background()).OpenAIChatRequest(openAIChatRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIAPI.CreateOpenAIChatCompletion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOpenAIChatCompletion`: OpenAIChatResponse
	fmt.Fprintf(os.Stdout, "Response from `AIAPI.CreateOpenAIChatCompletion`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOpenAIChatCompletionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **openAIChatRequest** | [**OpenAIChatRequest**](OpenAIChatRequest.md) |  | 
 **idempotencyKey** | **string** | Optional, 8 to 128 characters, different for each new request. A repeat with the same key gets the first answer and is charged once. | 

### Return type

[**OpenAIChatResponse**](OpenAIChatResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, text/event-stream

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateOpenAITranscription

> OpenAITranscription CreateOpenAITranscription(ctx).File(file).Model(model).IdempotencyKey(idempotencyKey).Language(language).Prompt(prompt).Temperature(temperature).ResponseFormat(responseFormat).Execute()

Transcribe audio (OpenAI format)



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
	file := os.NewFile(1234, "some_file") // *os.File | The audio file. Size and length are limited by your account.
	model := "model_example" // string | 
	idempotencyKey := "order-1042-summary" // string | Optional, 8 to 128 characters, different for each new request. A repeat with the same key gets the first answer and is charged once. (optional)
	language := "language_example" // string |  (optional)
	prompt := "prompt_example" // string |  (optional)
	temperature := float32(8.14) // float32 |  (optional)
	responseFormat := "responseFormat_example" // string |  (optional) (default to "json")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIAPI.CreateOpenAITranscription(context.Background()).File(file).Model(model).IdempotencyKey(idempotencyKey).Language(language).Prompt(prompt).Temperature(temperature).ResponseFormat(responseFormat).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIAPI.CreateOpenAITranscription``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateOpenAITranscription`: OpenAITranscription
	fmt.Fprintf(os.Stdout, "Response from `AIAPI.CreateOpenAITranscription`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateOpenAITranscriptionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **file** | ***os.File** | The audio file. Size and length are limited by your account. | 
 **model** | **string** |  | 
 **idempotencyKey** | **string** | Optional, 8 to 128 characters, different for each new request. A repeat with the same key gets the first answer and is charged once. | 
 **language** | **string** |  | 
 **prompt** | **string** |  | 
 **temperature** | **float32** |  | 
 **responseFormat** | **string** |  | [default to &quot;json&quot;]

### Return type

[**OpenAITranscription**](OpenAITranscription.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json, text/plain

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateTranscription

> AIRequest CreateTranscription(ctx).File(file).Model(model).IdempotencyKey(idempotencyKey).ExtraArgs(extraArgs).Async(async).Execute()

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
	file := os.NewFile(1234, "some_file") // *os.File | The audio file. Size and length are limited by your account.
	model := "model_example" // string | A model enabled for your account.
	idempotencyKey := "order-1042-summary" // string | Optional, 8 to 128 characters, different for each new request. A repeat with the same key gets the first answer and is charged once. (optional)
	extraArgs := "extraArgs_example" // string | Optional JSON text with `language`, `prompt` or `temperature`. (optional)
	async := "async_example" // string | `false`: wait for the result. (optional) (default to "true")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIAPI.CreateTranscription(context.Background()).File(file).Model(model).IdempotencyKey(idempotencyKey).ExtraArgs(extraArgs).Async(async).Execute()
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
 **file** | ***os.File** | The audio file. Size and length are limited by your account. | 
 **model** | **string** | A model enabled for your account. | 
 **idempotencyKey** | **string** | Optional, 8 to 128 characters, different for each new request. A repeat with the same key gets the first answer and is charged once. | 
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


## GetAIModel

> AIModel GetAIModel(ctx, modelId).Execute()

Get a model (OpenAI format)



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
	modelId := "modelId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIAPI.GetAIModel(context.Background(), modelId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIAPI.GetAIModel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIModel`: AIModel
	fmt.Fprintf(os.Stdout, "Response from `AIAPI.GetAIModel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**modelId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIModelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AIModel**](AIModel.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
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


## ListAIModels

> AIModelList ListAIModels(ctx).Execute()

List models (OpenAI format)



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
	resp, r, err := apiClient.AIAPI.ListAIModels(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIAPI.ListAIModels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAIModels`: AIModelList
	fmt.Fprintf(os.Stdout, "Response from `AIAPI.ListAIModels`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListAIModelsRequest struct via the builder pattern


### Return type

[**AIModelList**](AIModelList.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

