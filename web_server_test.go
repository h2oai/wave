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
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/h2oai/wave/pkg/assert"
)

const testIndexPage = `<!doctype html><html><head><meta charset="utf-8" /><link rel="manifest" href="manifest.json" />` +
	`<script type="module" src="./wave-static/index.js"></script></head><body><div id="wave-root"></div></body></html>`

func TestRelativeBase(t *testing.T) {
	eq, _, _ := assert.Assert(t)

	eq(relativeBase("/"), "./")
	eq(relativeBase("/demo"), "./")
	eq(relativeBase("/apps/demo"), "../")
	eq(relativeBase("/apps/demo/"), "../../")
	eq(relativeBase("/a/b/c"), "../../")
}

func TestMungeIndexPageKeepsAbsoluteAssetsByDefault(t *testing.T) {
	eq, _, no := assert.Assert(t)

	page, err := mungeIndexPage("/foo/", testIndexPage, "n", false)
	no(err)
	eq(strings.Contains(page, `src="/foo/wave-static/index.js"`), true)
	eq(strings.Contains(page, `<body data-base-url="/foo/" data-nonce="n">`), true)
	eq(strings.Contains(page, "data-relative-base"), false)
}

func TestMungeIndexPageKeepsRelativeAssetsWhenResolvingRelativeURLs(t *testing.T) {
	eq, _, no := assert.Assert(t)

	page, err := mungeIndexPage("/", testIndexPage, "n", true)
	no(err)
	eq(strings.Contains(page, `src="./wave-static/index.js"`), true)
	eq(strings.Contains(page, `<body data-base-url="/" data-nonce="n" data-relative-base="./">`), true)
}

func serveIndex(t *testing.T, resolveRelativeURLs bool, baseURL, url string) string {
	t.Helper()
	index, err := mungeIndexPage(baseURL, testIndexPage, "n", resolveRelativeURLs)
	if err != nil {
		t.Fatal(err)
	}
	files := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	res := httptest.NewRecorder()
	handleStatic([]byte(index), files, http.Header{}, baseURL, resolveRelativeURLs).ServeHTTP(res, httptest.NewRequest(http.MethodGet, url, nil))
	return res.Body.String()
}

func TestHandleStaticPointsPagesBelowTheBaseURLBackToIt(t *testing.T) {
	eq, _, _ := assert.Assert(t)

	for url, base := range map[string]string{"/": "./", "/demo": "./", "/apps/demo": "../", "/a/b/c": "../../"} {
		page := serveIndex(t, true, "/", url)
		eq(strings.Contains(page, `src="`+base+`wave-static/index.js"`), true)
		eq(strings.Contains(page, `data-relative-base="`+base+`"`), true)
	}
	// Relative to the server's own base URL, which may be set too.
	eq(strings.Contains(serveIndex(t, true, "/foo/", "/foo/apps/demo"), `src="../wave-static/index.js"`), true)
}

func TestHandleStaticServesTheSamePageToEveryPathByDefault(t *testing.T) {
	eq, _, _ := assert.Assert(t)

	eq(serveIndex(t, false, "/foo/", "/foo/apps/demo"), serveIndex(t, false, "/foo/", "/foo/"))
	eq(strings.Contains(serveIndex(t, false, "/foo/", "/foo/apps/demo"), `src="/foo/wave-static/index.js"`), true)
}

func TestAddTrailingSlashRedirectsRelativeToTheRequest(t *testing.T) {
	eq, _, _ := assert.Assert(t)

	for url, want := range map[string]string{"/myapp": "myapp/", "/foo/bar": "bar/", "/myapp?x=1": "myapp/?x=1"} {
		res := httptest.NewRecorder()
		addTrailingSlash().ServeHTTP(res, httptest.NewRequest(http.MethodGet, url, nil))
		eq(res.Code, http.StatusTemporaryRedirect)
		eq(res.Header().Get("Location"), want)
	}
}
