package c7api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const SLEEP_TIME = 500 * time.Millisecond
const PageSize = 50

func Get[T any](url string, queries map[string]string, reqBody *[]byte, tenant string, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*T, error) {
	return GetContext[T](context.Background(), url, queries, reqBody, tenant, c7AppAuthEncoded, retryCount, rl)
}

// GetContext is Get with a caller-supplied context. Cancelling ctx aborts the
// in-flight request and any pending retry backoff.
func GetContext[T any](ctx context.Context, url string, queries map[string]string, reqBody *[]byte, tenant string, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*T, error) {
	data, err := RequestWithRetryAndReadContext(ctx, http.MethodGet, url, queries, reqBody, tenant, c7AppAuthEncoded, retryCount, rl)
	if err != nil {
		return nil, err
	}
	var v T
	err = json.Unmarshal(*data, &v)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func Post[T any](object *T, url string, tenant string, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*[]byte, error) {
	return PostContext(context.Background(), object, url, tenant, c7AppAuthEncoded, retryCount, rl)
}

// PostContext is Post with a caller-supplied context. Cancelling ctx aborts the
// in-flight request and any pending retry backoff.
func PostContext[T any](ctx context.Context, object *T, url string, tenant string, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*[]byte, error) {

	if object == nil {
		return nil, errors.New("object cannot be nil")
	}

	bytes, err := json.Marshal(object)
	if err != nil {
		return nil, fmt.Errorf("marshalling: %w", err)
	}

	data, err := RequestWithRetryAndReadContext(ctx, http.MethodPost, url, nil, &bytes, tenant, c7AppAuthEncoded, retryCount, rl)
	if err != nil {
		return nil, fmt.Errorf("c7 post request: %w", err)
	}
	return data, nil
}

func Put[T any](object *T, url string, tenant string, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*[]byte, error) {
	return PutContext(context.Background(), object, url, tenant, c7AppAuthEncoded, retryCount, rl)
}

// PutContext is Put with a caller-supplied context. Cancelling ctx aborts the
// in-flight request and any pending retry backoff.
func PutContext[T any](ctx context.Context, object *T, url string, tenant string, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*[]byte, error) {

	if object == nil {
		return nil, errors.New("object cannot be nil")
	}

	bytes, err := json.Marshal(object)
	if err != nil {
		return nil, fmt.Errorf("marshalling: %w", err)
	}

	data, err := RequestWithRetryAndReadContext(ctx, http.MethodPut, url, nil, &bytes, tenant, c7AppAuthEncoded, retryCount, rl)
	if err != nil {
		return nil, fmt.Errorf("c7 put request: %w", err)
	}
	return data, nil
}

// Basic request. Will return the response or error if any.
func Request(method string, url string, reqBody *[]byte, tenant string, c7AppAuthEncoded string, errorOnNotOK bool) (*http.Response, error) {
	return RequestContext(context.Background(), method, url, reqBody, tenant, c7AppAuthEncoded, errorOnNotOK)
}

// RequestContext is Request with a caller-supplied context. Note that the
// returned response body is still open, and the context must stay alive until
// the caller has finished reading it.
func RequestContext(ctx context.Context, method string, url string, reqBody *[]byte, tenant string, c7AppAuthEncoded string, errorOnNotOK bool) (*http.Response, error) {
	//
	if url == "" || tenant == "" || c7AppAuthEncoded == "" {
		return nil, fmt.Errorf("error getting JSON from C7: nil or blank value in arguments")
	}

	if ctx == nil {
		ctx = context.Background()
	}

	if reqBody == nil {
		reqBody = &[]byte{}
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewBuffer(*reqBody))
	if err != nil {
		return nil, fmt.Errorf("error creating GET request for C7: %v", err)
	}

	req.Header.Set("tenant", tenant)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Authorization", c7AppAuthEncoded)

	response, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making GET request to C7: %v", err)
	}

	if errorOnNotOK && !ResponseIsOK(response.StatusCode) {
		return response, errors.New("reponse status not within 200-299: " + response.Status)
	}

	return response, nil

}

// Basic requests to C7 endpoint wrapped in retry logic with exponential backoff for TooManyRequest responses.
//
// Reads out the response body and returns the bytes.
//
// Min Retry Count: 0 | Max Retry Count: 10
//
// The rate limiter is optional. Commerce7 has no rate limit on requests with a cursor, so pass nil
// for those: https://developer.commerce7.com/docs/commerce7-apis
func RequestWithRetryAndRead(method string, url string, queries map[string]string, reqBody *[]byte, tenant string, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*[]byte, error) {
	return requestWithRetryAndRead(context.Background(), method, url, queries, reqBody, tenant, c7AppAuthEncoded, retryCount, rl, nil)
}

// RequestWithRetryAndReadContext is RequestWithRetryAndRead with a
// caller-supplied context. Cancelling ctx aborts the in-flight request and any
// pending retry backoff, and returns ctx.Err().
func RequestWithRetryAndReadContext(ctx context.Context, method string, url string, queries map[string]string, reqBody *[]byte, tenant string, c7AppAuthEncoded string, retryCount int, rl genericRateLimiter) (*[]byte, error) {
	return requestWithRetryAndRead(ctx, method, url, queries, reqBody, tenant, c7AppAuthEncoded, retryCount, rl, nil)
}

// Returns the fulfillment ids if there is any fulfillments on a C7 order.
//
// Usually this will return just one, but can return multiple if there are partial fulfillments or errors with C7.
func GetFulfillmentIds(OrderNumber int, tenant string, auth string, attempts int, rl genericRateLimiter) ([]string, error) {

	orderUrl := Endpoints.Order + "?q=" + strconv.Itoa(OrderNumber)
	fulfillments := []string{}
	// Get the order from C7
	ordersBytes, err := RequestWithRetryAndRead("GET", orderUrl, nil, nil, tenant, auth, attempts, rl)
	if err != nil {
		return fulfillments, err
	}

	// Unmarshal the order
	var orders C7OrdersFulfillmentsOnly
	err = json.Unmarshal(*ordersBytes, &orders)
	if err != nil {
		return fulfillments, err
	}

	// Get the fulfillment ID
	if len(orders.Orders) == 0 {
		return fulfillments, errors.New("no orders found")
	}
	if len(orders.Orders[0].Fulfillments) == 0 {
		return fulfillments, errors.New("no fulfillments found")
	}
	for _, order := range orders.Orders {
		if order.OrderNumber == OrderNumber {
			// fulfillments are always an array of len 1 in C7 unless there were multiple fulfillments that are still valid.
			for _, fulfillment := range order.Fulfillments {
				fulfillments = append(fulfillments, fulfillment.ID)
			}
			return fulfillments, nil
		}
	}
	return fulfillments, errors.New("no matching order found")

}

func GetFulfillmentsByOrderNumber(OrderNumber int, tenant string, auth string, attempts int, rl genericRateLimiter) (*[]C7OrderFulfillment, error) {

	orderUrl := Endpoints.Order + "?q=" + strconv.Itoa(OrderNumber)
	// Get the order from C7
	ordersBytes, err := RequestWithRetryAndRead("GET", orderUrl, nil, nil, tenant, auth, attempts, rl)
	if err != nil {
		return nil, err
	}

	// Unmarshal the order
	var orders C7Orders
	err = json.Unmarshal(*ordersBytes, &orders)
	if err != nil {
		return nil, err
	}

	// Get the fulfillment ID
	if len(orders.Orders) == 0 {
		return nil, errors.New("no orders found")
	}
	if len(orders.Orders[0].Fulfillments) == 0 {
		return nil, errors.New("no fulfillments found")
	}
	for _, order := range orders.Orders {
		if order.OrderNumber == OrderNumber {
			return &order.Fulfillments, nil
		}
	}
	return nil, errors.New("no matching order found")

}

func DeleteFulfillmentById(orderId string, fulfillmentId string, tenant string, auth string, attempts int, rl genericRateLimiter) (*[]byte, error) {

	deleteUrl := Endpoints.Order + "/" + orderId + "/fulfillment/" + fulfillmentId
	// DELETE /order/{:id}/fulfillment/{:id}
	return RequestWithRetryAndRead("DELETE", deleteUrl, nil, nil, tenant, auth, attempts, rl)

}

func MarkNoFulfillmentRequired(orderId string, shipTime time.Time, tenant string, auth string, attempts int, rl genericRateLimiter) error {
	// POST // https://api.commerce7.com/v1/order/b9f10447-4285-4dc2-add2-b38798dba8f9/fulfillment

	// Create new Fulfillment from struct
	var fulfillment FulfillmentAllItems
	fulfillment.SendTransactionEmail = false
	fulfillment.Type = "No Fulfillment Required"
	fulfillment.FulfillmentDate = shipTime

	url := Endpoints.Order + "/" + orderId + "/fulfillment/all"

	// Convert Fulfillment struct to JSON
	fulfillmentJSON, err := json.Marshal(fulfillment)
	if err != nil {
		return errors.New("error marshaling NFR fulfillment into JSON: " + err.Error())
	}

	// Post the fulfillment to C7
	_, err = RequestWithRetryAndRead("POST", url, nil, &fulfillmentJSON, tenant, auth, attempts, rl)
	if err != nil {
		return errors.New("error posting NFR fulfillment to C7: " + err.Error())
	}

	return nil
}

func IsCarrierSupported(carrier string) bool {
	switch strings.ToUpper(carrier) {
	case "UPS":
		return true
	case "FEDEX":
		return true
	case "GSO":
		return true
	case "ATS HEALTHCARE":
		return true
	case "AUSTRALIA POST":
		return true
	default:
		return false
	}
}

func ResponseIsOK(statusCode int) bool {
	return statusCode >= 200 && statusCode <= 299
}
