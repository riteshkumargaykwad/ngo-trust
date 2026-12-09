package utils

import "context"

type ctxKey int

const clientIPKey ctxKey = 1

// WithClientIP stores the caller's IP in the context so services can record it in the audit log
// without knowing anything about HTTP.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPKey, ip)
}

// ClientIP returns the IP stored by WithClientIP, or "".
func ClientIP(ctx context.Context) string {
	ip, _ := ctx.Value(clientIPKey).(string)
	return ip
}
