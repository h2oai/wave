// Copyright 2020 H2O.ai, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package wave

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/h2oai/wave/pkg/assert"
)

func redirectFrom(auth *Auth, url, target string) string {
	res := httptest.NewRecorder()
	auth.redirect(res, httptest.NewRequest(http.MethodGet, url, nil), target)
	return res.Header().Get("Location")
}

func TestAuthRedirectsToAbsolutePathsByDefault(t *testing.T) {
	eq, _, _ := assert.Assert(t)

	auth := &Auth{baseURL: "/foo/"}
	eq(redirectFrom(auth, "/foo/demo", "/foo/_auth/login?next=%2Ffoo%2Fdemo"), "/foo/_auth/login?next=%2Ffoo%2Fdemo")
	eq(redirectFrom(auth, "/foo/_auth/callback", "/foo/demo"), "/foo/demo")
	eq(redirectFrom(auth, "/foo/_auth/logout", "/foo/"), "/foo/")
}

func TestAuthRedirectsRelativeToTheRequestWhenResolvingRelativeURLs(t *testing.T) {
	eq, _, _ := assert.Assert(t)

	auth := &Auth{baseURL: "/", relative: true}
	// Page -> login, login -> init, callback -> page, logout -> base URL.
	eq(redirectFrom(auth, "/demo", "/_auth/login?next=%2Fdemo"), "./_auth/login?next=%2Fdemo")
	eq(redirectFrom(auth, "/apps/demo", "/_auth/login?next=%2Fapps%2Fdemo"), "../_auth/login?next=%2Fapps%2Fdemo")
	eq(redirectFrom(auth, "/_auth/login", "/_auth/init"), "../_auth/init")
	eq(redirectFrom(auth, "/_auth/callback?code=c&state=s", "/apps/demo"), "../apps/demo")
	eq(redirectFrom(auth, "/_auth/logout", "/"), "../")
	// Under a base URL of the server's own.
	eq(redirectFrom(&Auth{baseURL: "/foo/", relative: true}, "/foo/_auth/callback", "/foo/demo"), "../demo")
	// Anything else, such as the identity provider, is left alone.
	eq(redirectFrom(auth, "/_auth/init", "https://idp.example.com/auth?x=1"), "https://idp.example.com/auth?x=1")
}

func TestAuthCookiePath(t *testing.T) {
	eq, _, _ := assert.Assert(t)

	eq((&Auth{baseURL: "/foo/"}).cookiePath(), "/foo/")
	// The browser sees /foo/ under a prefix: a cookie on /foo/ would never come back.
	eq((&Auth{baseURL: "/foo/", relative: true}).cookiePath(), "/")
}

func TestAuthLogoutDeletesTheSessionCookie(t *testing.T) {
	cases := []struct {
		name string
		auth *Auth
		// Path the browser sees in front of the server's own paths.
		prefix string
	}{
		{"root", &Auth{baseURL: "/"}, ""},
		{"base URL", &Auth{baseURL: "/foo/"}, ""},
		{"relative behind a prefix", &Auth{baseURL: "/", relative: true}, "/proxy/10101"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			eq, _, _ := assert.Assert(t)
			c.auth.conf = &AuthConf{}
			c.auth.sessions = map[string]*Session{}
			jar, _ := cookiejar.New(nil)
			browserURL := func(path string) *url.URL {
				u, _ := url.Parse("http://localhost:18310" + c.prefix + path)
				return u
			}
			page := browserURL(c.auth.baseURL + "demo")
			jar.SetCookies(page, []*http.Cookie{{Name: authCookieName, Value: "s", Path: c.auth.cookiePath()}})
			eq(len(jar.Cookies(page)), 1)

			logout := c.auth.baseURL + "_auth/logout"
			req := httptest.NewRequest(http.MethodGet, logout, nil)
			req.AddCookie(&http.Cookie{Name: authCookieName, Value: "s"})
			res := httptest.NewRecorder()
			newLogoutHandler(c.auth, nil).ServeHTTP(res, req)

			jar.SetCookies(browserURL(logout), res.Result().Cookies())
			eq(len(jar.Cookies(page)), 0)
		})
	}
}
