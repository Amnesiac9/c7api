package c7api

// genericRateLimiter is waited on before each attempt. It's optional: pass nil to not wait.
//
// Commerce7 has no rate limit on cursor based lists, so requests with a cursor don't need one.
// See https://developer.commerce7.com/docs/commerce7-apis
type genericRateLimiter interface {
	Wait()
}
