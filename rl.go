package c7api

import "net/http"

type genericRateLimiter interface {
	Wait()
}

// limiterFor returns the limiter a v1 request should wait on. Commerce7 has no rate limit on
// cursor based lists, so those get none, even when the caller passes one.
//
// https://developer.commerce7.com/docs/commerce7-apis
func limiterFor(method string, queries map[string]string, rl genericRateLimiter) genericRateLimiter {
	if method == http.MethodGet && queries["cursor"] != "" {
		return nil
	}
	return rl
}
