package ksef

import "github.com/lwasak/fv-cli/internal/config"

// BaseURL returns the built-in KSeF API base URL of env, or "" for an unknown environment.
// [endpoints] in the config can override it, but only within the Ministry's domain and never
// with the address of another environment (validate.Endpoints).
func BaseURL(env config.Env) string { return config.DefaultKSeFURL(env) }
