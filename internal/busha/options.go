package busha

import "net/http"

type RequestOption func(*http.Request)

func WithProfileID(customerID string) RequestOption {
	return func(r *http.Request) {
		if customerID != "" {
			r.Header.Set("X-BU-PROFILE-ID", customerID)
		}
	}
}

func WithPublicKeyOnly() RequestOption {
	return func(r *http.Request) {
		r.Header.Del("Authorization")
	}
}

func WithoutAuth() RequestOption {
	return func(r *http.Request) {
		r.Header.Del("Authorization")
		r.Header.Del("X-BU-PUBLIC-KEY")
	}
}
