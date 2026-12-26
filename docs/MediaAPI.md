# \MediaAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ClientMedia**](MediaAPI.md#ClientMedia) | **Get** /media/ | List media



## ClientMedia

> ListMediaResponse ClientMedia(ctx).Execute()

List media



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
	resp, r, err := apiClient.MediaAPI.ClientMedia(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MediaAPI.ClientMedia``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ClientMedia`: ListMediaResponse
	fmt.Fprintf(os.Stdout, "Response from `MediaAPI.ClientMedia`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiClientMediaRequest struct via the builder pattern


### Return type

[**ListMediaResponse**](ListMediaResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

