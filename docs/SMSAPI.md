# \SMSAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**Send3CX**](SMSAPI.md#Send3CX) | **Post** /sms/3cx/ | 3CX SMS provider
[**SendSMS**](SMSAPI.md#SendSMS) | **Post** /sms/send/ | Send a SMS
[**SendSMSBatch**](SMSAPI.md#SendSMSBatch) | **Post** /sms/send/batch/ | Send Bulk SMS
[**SmsStatus**](SMSAPI.md#SmsStatus) | **Get** /sms/status/ | SMS Status



## Send3CX

> Send3CXResponse Send3CX(ctx).Send3CXRequest(send3CXRequest).Execute()

3CX SMS provider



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
	send3CXRequest := *openapiclient.NewSend3CXRequest("+12025550100", openapiclient.Send3CXRequest_to{ArrayOfString: new([]string)}, "Hello from our team") // Send3CXRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SMSAPI.Send3CX(context.Background()).Send3CXRequest(send3CXRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SMSAPI.Send3CX``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Send3CX`: Send3CXResponse
	fmt.Fprintf(os.Stdout, "Response from `SMSAPI.Send3CX`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSend3CXRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **send3CXRequest** | [**Send3CXRequest**](Send3CXRequest.md) |  | 

### Return type

[**Send3CXResponse**](Send3CXResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendSMS

> SmsSendResponse SendSMS(ctx).SmsSend(smsSend).Execute()

Send a SMS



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
	smsSend := *openapiclient.NewSmsSend("123456789", "This is a test message", "bind1") // SmsSend | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SMSAPI.SendSMS(context.Background()).SmsSend(smsSend).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SMSAPI.SendSMS``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendSMS`: SmsSendResponse
	fmt.Fprintf(os.Stdout, "Response from `SMSAPI.SendSMS`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendSMSRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **smsSend** | [**SmsSend**](SmsSend.md) |  | 

### Return type

[**SmsSendResponse**](SmsSendResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SendSMSBatch

> SmsSendResponseBatch SendSMSBatch(ctx).SmsSendBatch(smsSendBatch).Execute()

Send Bulk SMS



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
	smsSendBatch := *openapiclient.NewSmsSendBatch([]string{"PhoneNumbers_example"}, "This is a test message", "bind1", "Test Campaign") // SmsSendBatch | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SMSAPI.SendSMSBatch(context.Background()).SmsSendBatch(smsSendBatch).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SMSAPI.SendSMSBatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendSMSBatch`: SmsSendResponseBatch
	fmt.Fprintf(os.Stdout, "Response from `SMSAPI.SendSMSBatch`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendSMSBatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **smsSendBatch** | [**SmsSendBatch**](SmsSendBatch.md) |  | 

### Return type

[**SmsSendResponseBatch**](SmsSendResponseBatch.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SmsStatus

> SmsStatusResponse SmsStatus(ctx).MessageId(messageId).Date(date).Execute()

SMS Status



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
	messageId := "a1b2c3d4-e5f6-7890-abcd-ef1234567890" // string | One message ID, or up to 10 separated by commas.
	date := "06-12-2026" // string | The UTC day the message was sent, DD-MM-YYYY.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SMSAPI.SmsStatus(context.Background()).MessageId(messageId).Date(date).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SMSAPI.SmsStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SmsStatus`: SmsStatusResponse
	fmt.Fprintf(os.Stdout, "Response from `SMSAPI.SmsStatus`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSmsStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **messageId** | **string** | One message ID, or up to 10 separated by commas. | 
 **date** | **string** | The UTC day the message was sent, DD-MM-YYYY. | 

### Return type

[**SmsStatusResponse**](SmsStatusResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

