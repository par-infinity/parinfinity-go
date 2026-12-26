# \VoiceAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CallRecordings**](VoiceAPI.md#CallRecordings) | **Get** /call/recordings/ | List Call Recordings
[**GetCallRecording**](VoiceAPI.md#GetCallRecording) | **Get** /call/recording/{call_id}/ | Download a call recording
[**MakeVoiceCall**](VoiceAPI.md#MakeVoiceCall) | **Post** /voice/call/ | Make a Voice call



## CallRecordings

> ListCallRecordingsResponse CallRecordings(ctx).Date(date).PageNumber(pageNumber).PageSize(pageSize).Execute()

List Call Recordings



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
	date := "06-12-2026" // string | UTC day, DD-MM-YYYY (default today). (optional)
	pageNumber := int32(56) // int32 |  (optional) (default to 1)
	pageSize := int32(56) // int32 |  (optional) (default to 10)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VoiceAPI.CallRecordings(context.Background()).Date(date).PageNumber(pageNumber).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VoiceAPI.CallRecordings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CallRecordings`: ListCallRecordingsResponse
	fmt.Fprintf(os.Stdout, "Response from `VoiceAPI.CallRecordings`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCallRecordingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **date** | **string** | UTC day, DD-MM-YYYY (default today). | 
 **pageNumber** | **int32** |  | [default to 1]
 **pageSize** | **int32** |  | [default to 10]

### Return type

[**ListCallRecordingsResponse**](ListCallRecordingsResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCallRecording

> *os.File GetCallRecording(ctx, callId).Date(date).Execute()

Download a call recording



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
	callId := "7f00a920-7c0d-47c4-a0f7-d4bf45b7714f" // string | Letters, digits and `@ . _ : + -`, 6 to 128 characters. A trailing `.mp3` is ignored.
	date := "19-11-2026" // string | The call's start day (UTC), `DD-MM-YYYY`; that day and the day before are searched. Without it, the last 3 days are searched. Send it for older calls.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VoiceAPI.GetCallRecording(context.Background(), callId).Date(date).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VoiceAPI.GetCallRecording``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCallRecording`: *os.File
	fmt.Fprintf(os.Stdout, "Response from `VoiceAPI.GetCallRecording`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**callId** | **string** | Letters, digits and &#x60;@ . _ : + -&#x60;, 6 to 128 characters. A trailing &#x60;.mp3&#x60; is ignored. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCallRecordingRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **date** | **string** | The call&#39;s start day (UTC), &#x60;DD-MM-YYYY&#x60;; that day and the day before are searched. Without it, the last 3 days are searched. Send it for older calls.  | 

### Return type

[***os.File**](*os.File.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: audio/mpeg, audio/wav, application/octet-stream, application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MakeVoiceCall

> PostVoiceCall MakeVoiceCall(ctx).MakeVoiceCallRequest(makeVoiceCallRequest).Execute()

Make a Voice call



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
	makeVoiceCallRequest := *openapiclient.NewMakeVoiceCallRequest("15551928124", "15559381231", "123456789", "FromType_example") // MakeVoiceCallRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VoiceAPI.MakeVoiceCall(context.Background()).MakeVoiceCallRequest(makeVoiceCallRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VoiceAPI.MakeVoiceCall``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MakeVoiceCall`: PostVoiceCall
	fmt.Fprintf(os.Stdout, "Response from `VoiceAPI.MakeVoiceCall`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMakeVoiceCallRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **makeVoiceCallRequest** | [**MakeVoiceCallRequest**](MakeVoiceCallRequest.md) |  | 

### Return type

[**PostVoiceCall**](PostVoiceCall.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

