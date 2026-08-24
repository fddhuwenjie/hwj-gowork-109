package httpx

import "context"

type ctxKey string

const ctxKeyParams ctxKey = "httpx.path_params"
const ctxKeyRequestID ctxKey = "httpx.request_id"

func withParams(ctx context.Context, params map[string]string) context.Context {
	return context.WithValue(ctx, ctxKeyParams, params)
}

// RequestID 从上下文取请求 ID。
func RequestID(ctx context.Context) string {
	if v := ctx.Value(ctxKeyRequestID); v != nil {
		return v.(string)
	}
	return ""
}

func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKeyRequestID, id)
}
