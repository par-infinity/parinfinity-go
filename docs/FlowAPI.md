# \FlowAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ExecuteFlow**](FlowAPI.md#ExecuteFlow) | **Post** /flow/{flow_id}/ | Start a flow



## ExecuteFlow

> ExecuteFlowResponse ExecuteFlow(ctx, flowId).RequestBody(requestBody).Execute()

Start a flow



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
	flowId := "flowId_example" // string | The flow's ID: the last part of the URL shown in the flow builder
	requestBody := map[string]interface{}{"key": interface{}(123)} // map[string]interface{} | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FlowAPI.ExecuteFlow(context.Background(), flowId).RequestBody(requestBody).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FlowAPI.ExecuteFlow``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExecuteFlow`: ExecuteFlowResponse
	fmt.Fprintf(os.Stdout, "Response from `FlowAPI.ExecuteFlow`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**flowId** | **string** | The flow&#39;s ID: the last part of the URL shown in the flow builder | 

### Other Parameters

Other parameters are passed through a pointer to a apiExecuteFlowRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **requestBody** | **map[string]interface{}** |  | 

### Return type

[**ExecuteFlowResponse**](ExecuteFlowResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

