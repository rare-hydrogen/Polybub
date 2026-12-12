package GlobalWrapper

import (
	"Polybub/Auth/OAuth2"
	"net/http"
)

type WrappedData struct {
	Claims OAuth2.Claims
	Data   any
}

func WrapData(data any, req *http.Request) WrappedData {
	var claims OAuth2.Claims
	claims, err := OAuth2.GetClaimsFromRequest(req)
	if err != nil {
		claims = OAuth2.Claims{}
	}

	return WrappedData{
		claims,
		data,
	}
}
