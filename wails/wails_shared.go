package wails

import "context"

// routeShared forwards the AI-assistant, LSP-operator and cash totals routes to
// the handlers the HTTP API uses. The full-access gate has already run; ok is
// false for a route they do not serve.
func (app *WailsApp) routeShared(ctx context.Context, route, method, body string) (WailsRequestRouterResponse, bool) {
	if app.httpSvc == nil {
		return WailsRequestRouterResponse{}, false
	}
	resp, ok, err := app.httpSvc.ServeDesktop(ctx, method, route, body)
	if !ok {
		return WailsRequestRouterResponse{}, false
	}
	if err != nil {
		return WailsRequestRouterResponse{Body: nil, Error: err.Error()}, true
	}
	if resp == nil {
		return WailsRequestRouterResponse{Body: nil, Error: ""}, true
	}
	return WailsRequestRouterResponse{Body: resp, Error: ""}, true
}
