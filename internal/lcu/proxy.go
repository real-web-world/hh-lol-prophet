package lcu

import (
	"net/http/httputil"
	"net/url"
)

// NewReverseProxy 创建指向 LCU 的反向代理，携带 Basic Auth。
func NewReverseProxy(client *Client) (*httputil.ReverseProxy, error) {
	target, err := url.Parse(client.BaseURL())
	if err != nil {
		return nil, err
	}
	proxy := httputil.NewSingleHostReverseProxy(target.Clone())
	proxy.Transport = client.HTTPClient().Transport
	proxy.Rewrite = func(preq *httputil.ProxyRequest) {
		preq.Out.URL.Scheme = "https"
		preq.Out.URL.Host = target.Host
		preq.Out.Header["X-Forwarded-For"] = nil
		preq.Out.Header.Set("Authorization", client.authHeader)
	}
	return proxy, nil
}
