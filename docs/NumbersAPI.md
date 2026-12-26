# \NumbersAPI

All URIs are relative to *https://api.par-infinity.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**InboundCategories**](NumbersAPI.md#InboundCategories) | **Get** /inbound/categories/ | Get Categories
[**InboundCountries**](NumbersAPI.md#InboundCountries) | **Get** /inbound/countries/ | Get Countries
[**InboundCountry**](NumbersAPI.md#InboundCountry) | **Get** /inbound/countries/{country_id}/ | Get Country
[**InboundDestination**](NumbersAPI.md#InboundDestination) | **Get** /inbound/destinations/{destination_id}/ | Get Destination
[**InboundDestinations**](NumbersAPI.md#InboundDestinations) | **Get** /inbound/destinations/ | Get Destinations
[**InboundNumber**](NumbersAPI.md#InboundNumber) | **Get** /inbound/numbers/{number_id}/ | Get Number
[**InboundNumberPatch**](NumbersAPI.md#InboundNumberPatch) | **Patch** /inbound/numbers/{number_id}/ | Update Number
[**InboundNumberRelease**](NumbersAPI.md#InboundNumberRelease) | **Delete** /inbound/numbers/{number_id}/ | Release Number
[**InboundNumbers**](NumbersAPI.md#InboundNumbers) | **Get** /inbound/numbers/ | Get Numbers
[**InboundOrder**](NumbersAPI.md#InboundOrder) | **Get** /inbound/orders/{order_id}/ | Get Order
[**InboundOrders**](NumbersAPI.md#InboundOrders) | **Get** /inbound/orders/ | Get Orders
[**InboundPackage**](NumbersAPI.md#InboundPackage) | **Get** /inbound/packages/{package_id}/ | Get Package
[**InboundPackages**](NumbersAPI.md#InboundPackages) | **Get** /inbound/packages/ | Get Packages
[**InboundTrunkCreate**](NumbersAPI.md#InboundTrunkCreate) | **Post** /inbound/trunks/ | Create Inbound Trunk
[**InboundTrunkDelete**](NumbersAPI.md#InboundTrunkDelete) | **Delete** /inbound/trunks/{trunk_id}/ | Delete Inbound Trunk
[**InboundTrunkGet**](NumbersAPI.md#InboundTrunkGet) | **Get** /inbound/trunks/{trunk_id}/ | Get Inbound Trunk
[**InboundTrunkUpdate**](NumbersAPI.md#InboundTrunkUpdate) | **Patch** /inbound/trunks/{trunk_id}/ | Update Inbound Trunk
[**InboundTrunksList**](NumbersAPI.md#InboundTrunksList) | **Get** /inbound/trunks/ | List Inbound Trunks
[**InboundTypes**](NumbersAPI.md#InboundTypes) | **Get** /inbound/types/ | Get Types
[**PostInboundOrders**](NumbersAPI.md#PostInboundOrders) | **Post** /inbound/orders/ | Create Order



## InboundCategories

> GetInboundCategories InboundCategories(ctx).Execute()

Get Categories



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
	resp, r, err := apiClient.NumbersAPI.InboundCategories(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundCategories``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundCategories`: GetInboundCategories
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundCategories`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiInboundCategoriesRequest struct via the builder pattern


### Return type

[**GetInboundCategories**](GetInboundCategories.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundCountries

> GetInboundCountriesResponse InboundCountries(ctx).Execute()

Get Countries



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
	resp, r, err := apiClient.NumbersAPI.InboundCountries(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundCountries``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundCountries`: GetInboundCountriesResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundCountries`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiInboundCountriesRequest struct via the builder pattern


### Return type

[**GetInboundCountriesResponse**](GetInboundCountriesResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundCountry

> GetInboundCountryResponse InboundCountry(ctx, countryId).Execute()

Get Country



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
	countryId := "countryId_example" // string | Unique ID of the country

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundCountry(context.Background(), countryId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundCountry``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundCountry`: GetInboundCountryResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundCountry`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**countryId** | **string** | Unique ID of the country | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundCountryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetInboundCountryResponse**](GetInboundCountryResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundDestination

> GetInboundDestination InboundDestination(ctx, destinationId).Execute()

Get Destination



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
	destinationId := "destinationId_example" // string | Unique ID of the destination

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundDestination(context.Background(), destinationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundDestination``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundDestination`: GetInboundDestination
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundDestination`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**destinationId** | **string** | Unique ID of the destination | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundDestinationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetInboundDestination**](GetInboundDestination.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundDestinations

> GetInboundDestinations InboundDestinations(ctx).PageNumber(pageNumber).PageSize(pageSize).Name(name).DestinationType(destinationType).CountryId(countryId).Execute()

Get Destinations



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
	name := "Aachen" // string | Filter by destination name (optional)
	destinationType := "toll_free" // string | Filter by destination type (optional)
	countryId := "98c0e625-a96a-495e-a4eb-da26d5e75a2c" // string | Filter by country id (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundDestinations(context.Background()).PageNumber(pageNumber).PageSize(pageSize).Name(name).DestinationType(destinationType).CountryId(countryId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundDestinations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundDestinations`: GetInboundDestinations
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundDestinations`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInboundDestinationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageNumber** | **int32** | Page number, starting at 1 | [default to 1]
 **pageSize** | **int32** | Items per page | [default to 10]
 **name** | **string** | Filter by destination name | 
 **destinationType** | **string** | Filter by destination type | 
 **countryId** | **string** | Filter by country id | 

### Return type

[**GetInboundDestinations**](GetInboundDestinations.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundNumber

> GetInboundNumber InboundNumber(ctx, numberId).Execute()

Get Number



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
	numberId := "numberId_example" // string | Unique ID of the Number

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundNumber(context.Background(), numberId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundNumber``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundNumber`: GetInboundNumber
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundNumber`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**numberId** | **string** | Unique ID of the Number | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundNumberRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetInboundNumber**](GetInboundNumber.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundNumberPatch

> UpdateNumberResponse InboundNumberPatch(ctx, numberId).UpdateNumberRequest(updateNumberRequest).Execute()

Update Number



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
	numberId := "numberId_example" // string | Unique ID of the Number
	updateNumberRequest := *openapiclient.NewUpdateNumberRequest("VoiceForwardType_example", "1000") // UpdateNumberRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundNumberPatch(context.Background(), numberId).UpdateNumberRequest(updateNumberRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundNumberPatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundNumberPatch`: UpdateNumberResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundNumberPatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**numberId** | **string** | Unique ID of the Number | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundNumberPatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **updateNumberRequest** | [**UpdateNumberRequest**](UpdateNumberRequest.md) |  | 

### Return type

[**UpdateNumberResponse**](UpdateNumberResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundNumberRelease

> ReleaseNumberResponse InboundNumberRelease(ctx, numberId).Execute()

Release Number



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
	numberId := "numberId_example" // string | Unique ID of the Number

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundNumberRelease(context.Background(), numberId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundNumberRelease``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundNumberRelease`: ReleaseNumberResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundNumberRelease`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**numberId** | **string** | Unique ID of the Number | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundNumberReleaseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ReleaseNumberResponse**](ReleaseNumberResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundNumbers

> GetInboundNumbers InboundNumbers(ctx).PageNumber(pageNumber).PageSize(pageSize).DestinationId(destinationId).Execute()

Get Numbers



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
	destinationId := "destinationId_example" // string | Filter by destination id (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundNumbers(context.Background()).PageNumber(pageNumber).PageSize(pageSize).DestinationId(destinationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundNumbers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundNumbers`: GetInboundNumbers
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundNumbers`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInboundNumbersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageNumber** | **int32** | Page number, starting at 1 | [default to 1]
 **pageSize** | **int32** | Items per page | [default to 10]
 **destinationId** | **string** | Filter by destination id | 

### Return type

[**GetInboundNumbers**](GetInboundNumbers.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundOrder

> GetInboundOrder InboundOrder(ctx, orderId).Execute()

Get Order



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
	orderId := "orderId_example" // string | Unique ID of the Order

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundOrder(context.Background(), orderId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundOrder``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundOrder`: GetInboundOrder
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundOrder`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orderId** | **string** | Unique ID of the Order | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundOrderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetInboundOrder**](GetInboundOrder.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundOrders

> GetInboundOrders InboundOrders(ctx).PageNumber(pageNumber).PageSize(pageSize).Execute()

Get Orders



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
	resp, r, err := apiClient.NumbersAPI.InboundOrders(context.Background()).PageNumber(pageNumber).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundOrders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundOrders`: GetInboundOrders
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundOrders`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInboundOrdersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageNumber** | **int32** | Page number, starting at 1 | [default to 1]
 **pageSize** | **int32** | Items per page | [default to 10]

### Return type

[**GetInboundOrders**](GetInboundOrders.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundPackage

> GetInboundPackage InboundPackage(ctx, packageId).Execute()

Get Package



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
	packageId := "packageId_example" // string | Unique ID of the package

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundPackage(context.Background(), packageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundPackage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundPackage`: GetInboundPackage
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundPackage`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**packageId** | **string** | Unique ID of the package | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundPackageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetInboundPackage**](GetInboundPackage.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundPackages

> GetInboundPackages InboundPackages(ctx).PageNumber(pageNumber).PageSize(pageSize).DestinationId(destinationId).CategoryId(categoryId).CountryId(countryId).Execute()

Get Packages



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
	destinationId := "b48a8a9d-0c76-46f1-9348-c988953e51d8" // string | Filter by destination id (optional)
	categoryId := "235cd147-0cd7-454a-aff5-a5ce93196c38" // string | Filter by category ID (a UUID from `GET /inbound/categories/`) or, when your account buys bundles, by one bundle: \"<category id>__<plan>\", as returned in `category_id`. (optional)
	countryId := "98c0e625-a96a-495e-a4eb-da26d5e75a2c" // string | Filter by country id (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundPackages(context.Background()).PageNumber(pageNumber).PageSize(pageSize).DestinationId(destinationId).CategoryId(categoryId).CountryId(countryId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundPackages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundPackages`: GetInboundPackages
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundPackages`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInboundPackagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageNumber** | **int32** | Page number, starting at 1 | [default to 1]
 **pageSize** | **int32** | Items per page | [default to 10]
 **destinationId** | **string** | Filter by destination id | 
 **categoryId** | **string** | Filter by category ID (a UUID from &#x60;GET /inbound/categories/&#x60;) or, when your account buys bundles, by one bundle: \&quot;&lt;category id&gt;__&lt;plan&gt;\&quot;, as returned in &#x60;category_id&#x60;. | 
 **countryId** | **string** | Filter by country id | 

### Return type

[**GetInboundPackages**](GetInboundPackages.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundTrunkCreate

> CreateInboundTrunkResponse InboundTrunkCreate(ctx).CreateInboundTrunkRequest(createInboundTrunkRequest).Execute()

Create Inbound Trunk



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
	createInboundTrunkRequest := *openapiclient.NewCreateInboundTrunkRequest("Main PBX", []string{"Destinations_example"}) // CreateInboundTrunkRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundTrunkCreate(context.Background()).CreateInboundTrunkRequest(createInboundTrunkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundTrunkCreate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundTrunkCreate`: CreateInboundTrunkResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundTrunkCreate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInboundTrunkCreateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createInboundTrunkRequest** | [**CreateInboundTrunkRequest**](CreateInboundTrunkRequest.md) |  | 

### Return type

[**CreateInboundTrunkResponse**](CreateInboundTrunkResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundTrunkDelete

> DeleteInboundTrunkResponse InboundTrunkDelete(ctx, trunkId).Execute()

Delete Inbound Trunk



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
	trunkId := "trunkId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundTrunkDelete(context.Background(), trunkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundTrunkDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundTrunkDelete`: DeleteInboundTrunkResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundTrunkDelete`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**trunkId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundTrunkDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DeleteInboundTrunkResponse**](DeleteInboundTrunkResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundTrunkGet

> GetInboundTrunkResponse InboundTrunkGet(ctx, trunkId).Execute()

Get Inbound Trunk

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
	trunkId := "trunkId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundTrunkGet(context.Background(), trunkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundTrunkGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundTrunkGet`: GetInboundTrunkResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundTrunkGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**trunkId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundTrunkGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetInboundTrunkResponse**](GetInboundTrunkResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundTrunkUpdate

> UpdateInboundTrunkResponse InboundTrunkUpdate(ctx, trunkId).UpdateInboundTrunkRequest(updateInboundTrunkRequest).Execute()

Update Inbound Trunk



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
	trunkId := "trunkId_example" // string | 
	updateInboundTrunkRequest := *openapiclient.NewUpdateInboundTrunkRequest() // UpdateInboundTrunkRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.InboundTrunkUpdate(context.Background(), trunkId).UpdateInboundTrunkRequest(updateInboundTrunkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundTrunkUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundTrunkUpdate`: UpdateInboundTrunkResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundTrunkUpdate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**trunkId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiInboundTrunkUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **updateInboundTrunkRequest** | [**UpdateInboundTrunkRequest**](UpdateInboundTrunkRequest.md) |  | 

### Return type

[**UpdateInboundTrunkResponse**](UpdateInboundTrunkResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundTrunksList

> ListInboundTrunksResponse InboundTrunksList(ctx).Execute()

List Inbound Trunks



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
	resp, r, err := apiClient.NumbersAPI.InboundTrunksList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundTrunksList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundTrunksList`: ListInboundTrunksResponse
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundTrunksList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiInboundTrunksListRequest struct via the builder pattern


### Return type

[**ListInboundTrunksResponse**](ListInboundTrunksResponse.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InboundTypes

> GetInboundTypes InboundTypes(ctx).Execute()

Get Types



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
	resp, r, err := apiClient.NumbersAPI.InboundTypes(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.InboundTypes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InboundTypes`: GetInboundTypes
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.InboundTypes`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiInboundTypesRequest struct via the builder pattern


### Return type

[**GetInboundTypes**](GetInboundTypes.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostInboundOrders

> PostInboundOrder PostInboundOrders(ctx).CreateNumberOrderRequest(createNumberOrderRequest).Execute()

Create Order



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
	createNumberOrderRequest := *openapiclient.NewCreateNumberOrderRequest("12345dabuasdni23ndas", "fc817204-79ee-4af1-b69c-1eccd8ec3935", "2nbiu298das34") // CreateNumberOrderRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NumbersAPI.PostInboundOrders(context.Background()).CreateNumberOrderRequest(createNumberOrderRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NumbersAPI.PostInboundOrders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostInboundOrders`: PostInboundOrder
	fmt.Fprintf(os.Stdout, "Response from `NumbersAPI.PostInboundOrders`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPostInboundOrdersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createNumberOrderRequest** | [**CreateNumberOrderRequest**](CreateNumberOrderRequest.md) |  | 

### Return type

[**PostInboundOrder**](PostInboundOrder.md)

### Authorization

[ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

