// Package common provides shared types and helpers for WeChat Open Platform SDKs.
//
// FetchAccessToken makes one stateless call. Token caching (memory, Redis)
// belongs in the application layer: cache the result and pass access_token
// into the subpackage APIs, which take it as a plain argument.
package common
