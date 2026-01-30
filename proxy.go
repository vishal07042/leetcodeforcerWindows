package main

import (
	"crypto/tls"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func startProxy() {
	targetURL, _ := url.Parse("https://leetcode.com")
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Custom Director to rewrite the request
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = targetURL.Host
		req.URL.Scheme = targetURL.Scheme
		req.URL.Host = targetURL.Host

		// Set headers to look like a real browser
		req.Header.Set("Origin", "https://leetcode.com")
		req.Header.Set("Referer", "https://leetcode.com/")

		// Important: Pass cookies correctly?
		// The browser (WebView) will send cookies for 'localhost' by default if we don't handle domains.
		// BUT since we are proxying, the browser sees 'localhost'.
		// The cookies set by LeetCode will be for 'leetcode.com'.
		// We need to rewrite cookie domains in the response!
	}

	// Transport to handle TLS (Cloudflare might dislike standard Go transport, but let's try)
	proxy.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Just in case
	}

	// ModifyResponse to strip security headers and rewrite cookies
	proxy.ModifyResponse = func(resp *http.Response) error {
		// Strip framing protections
		resp.Header.Del("X-Frame-Options")
		resp.Header.Del("Content-Security-Policy")
		resp.Header.Del("X-Content-Type-Options")

		// Rewrite set-cookie domains
		cookies := resp.Cookies()
		resp.Header.Del("Set-Cookie") // Remove original
		for _, cookie := range cookies {
			cookie.Domain = ""    // Defaults to host (localhost)
			cookie.Secure = false // Localhost is problematic with Secure sometimes, but usually fine.
			// SameSite might need adjustment
			cookie.SameSite = http.SameSiteLaxMode
			resp.Header.Add("Set-Cookie", cookie.String())
		}

		// Allow CORS for our frontend fetcing
		resp.Header.Set("Access-Control-Allow-Origin", "*")
		resp.Header.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		resp.Header.Set("Access-Control-Allow-Headers", "*")

		return nil
	}

	// Create a handler that sets CORS for preflight
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			w.WriteHeader(http.StatusOK)
			return
		}
		proxy.ServeHTTP(w, r)
	}

	log.Println("Starting Proxy Server on :12345")
	// Run in goroutine
	go func() {
		if err := http.ListenAndServe(":12345", http.HandlerFunc(handler)); err != nil {
			log.Fatal("Proxy failed:", err)
		}
	}()
}
