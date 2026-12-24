package c7api

// genericRateLimiter is waited on before each attempt. It's optional.
//
// Commerce7 has no rate limit on requests with a cursor, so pass nil for those:
// https://developer.commerce7.com/docs/commerce7-apis
type genericRateLimiter interface {
	Wait()
}
