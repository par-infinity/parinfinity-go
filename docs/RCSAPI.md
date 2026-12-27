# \RCSAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListRcsAgents**](RCSAPI.md#ListRcsAgents) | **Get** /rcs/agents/ | List your RCS agents
[**ListRcsTemplates**](RCSAPI.md#ListRcsTemplates) | **Get** /rcs/templates/ | List your RCS templates
[**RcsCapabilities**](RCSAPI.md#RcsCapabilities) | **Get** /rcs/capabilities/ | Check if a number can receive RCS
[**RcsMessageStatus**](RCSAPI.md#RcsMessageStatus) | **Get** /rcs/status/ | Get the status of an RCS message
[**RevokeRcsMessage**](RCSAPI.md#RevokeRcsMessage) | **Post** /rcs/revoke/ | Take back an RCS message
[**SendRcsMessage**](RCSAPI.md#SendRcsMessage) | **Post** /rcs/send/ | Send an RCS message



## ListRcsAgents

> ListRcsAgentsResponse ListRcsAgents(ctx).Execute()

List your RCS agents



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
	resp, r, err := apiClient.RCSAPI.ListRcsAgents(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RCSAPI.ListRcsAgents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListRcsAgents`: ListRcsAgentsResponse
	fmt.Fprintf(os.Stdout, "Response from `RCSAPI.ListRcsAgents`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListRcsAgentsRequest struct via the builder pattern


### Return type

[**ListRcsAgentsResponse**](ListRcsAgentsResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListRcsTemplates

> ListRcsTemplatesResponse ListRcsTemplates(ctx).Execute()

List your RCS templates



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
	resp, r, err := apiClient.RCSAPI.ListRcsTemplates(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RCSAPI.ListRcsTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListRcsTemplates`: ListRcsTemplatesResponse
	fmt.Fprintf(os.Stdout, "Response from `RCSAPI.ListRcsTemplates`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiListRcsTemplatesRequest struct via the builder pattern


### Return type

[**ListRcsTemplatesResponse**](ListRcsTemplatesResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RcsCapabilities

> RcsCapabilitiesResponse RcsCapabilities(ctx).From(from).To(to).Execute()

Check if a number can receive RCS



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
	from := "my-agent" // string | Agent ID
	to := "12025550123" // string | Number in international format

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RCSAPI.RcsCapabilities(context.Background()).From(from).To(to).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RCSAPI.RcsCapabilities``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RcsCapabilities`: RcsCapabilitiesResponse
	fmt.Fprintf(os.Stdout, "Response from `RCSAPI.RcsCapabilities`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRcsCapabilitiesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **from** | **string** | Agent ID | 
 **to** | **string** | Number in international format | 

### Return type

[**RcsCapabilitiesResponse**](RcsCapabilitiesResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RcsMessageStatus

> RcsMessageStatusResponse RcsMessageStatus(ctx).MessageId(messageId).Execute()

Get the status of an RCS message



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
	messageId := "0b7f2c3e-6a41-4c2d-9d55-2f1e8a7b9c10" // string | `id` from **Send an RCS message**

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RCSAPI.RcsMessageStatus(context.Background()).MessageId(messageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RCSAPI.RcsMessageStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RcsMessageStatus`: RcsMessageStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `RCSAPI.RcsMessageStatus`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRcsMessageStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **messageId** | **string** | &#x60;id&#x60; from **Send an RCS message** | 

### Return type

[**RcsMessageStatusResponse**](RcsMessageStatusResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RevokeRcsMessage

> RevokeRcsMessageResponse RevokeRcsMessage(ctx).RevokeRcsMessageRequest(revokeRcsMessageRequest).Execute()

Take back an RCS message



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
	revokeRcsMessageRequest := *openapiclient.NewRevokeRcsMessageRequest("MessageId_example") // RevokeRcsMessageRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RCSAPI.RevokeRcsMessage(context.Background()).RevokeRcsMessageRequest(revokeRcsMessageRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RCSAPI.RevokeRcsMessage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RevokeRcsMessage`: RevokeRcsMessageResponse
	fmt.Fprintf(os.Stdout, "Response from `RCSAPI.RevokeRcsMessage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRevokeRcsMessageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **revokeRcsMessageRequest** | [**RevokeRcsMessageRequest**](RevokeRcsMessageRequest.md) |  | 

### Return type

[**RevokeRcsMessageResponse**](RevokeRcsMessageResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendRcsMessage

> SendRcsMessageResponse SendRcsMessage(ctx).SendRcsMessageRequest(sendRcsMessageRequest).Execute()

Send an RCS message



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
	sendRcsMessageRequest := *openapiclient.NewSendRcsMessageRequest("my-agent", "12025550123", "MessageType_example") // SendRcsMessageRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.RCSAPI.SendRcsMessage(context.Background()).SendRcsMessageRequest(sendRcsMessageRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RCSAPI.SendRcsMessage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendRcsMessage`: SendRcsMessageResponse
	fmt.Fprintf(os.Stdout, "Response from `RCSAPI.SendRcsMessage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendRcsMessageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **sendRcsMessageRequest** | [**SendRcsMessageRequest**](SendRcsMessageRequest.md) |  | 

### Return type

[**SendRcsMessageResponse**](SendRcsMessageResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

