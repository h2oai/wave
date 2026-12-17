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

import { Dict, S } from './core'

// The module reads the page once, on load: set up the page, then load it.
const load = (page: S, attrs: Dict<S>) => {
  window.history.pushState({}, '', page)
  for (const a of ['data-base-url', 'data-relative-base-url']) document.body.removeAttribute(a)
  for (const [k, v] of Object.entries(attrs)) document.body.setAttribute(k, v)
  let url: typeof import('./url') | undefined
  jest.isolateModules(() => { url = require('./url') })
  return url!
}

describe('url.ts', () => {
  afterAll(() => window.history.pushState({}, '', '/'))

  it('leaves URLs as they are by default', () => {
    const { baseURL, toBrowserURL, toServerURL } = load('/foo/demo', { 'data-base-url': '/foo/' })
    expect(baseURL).toBe('/foo/')
    expect(toBrowserURL('/foo/_f/a.png')).toBe('/foo/_f/a.png')
    expect(toServerURL('/foo/demo')).toBe('/foo/demo')
  })

  it('maps server paths under the prefix the browser sees', () => {
    const { baseURL, toBrowserURL, toServerURL } = load('/proxy/10101/demo', { 'data-base-url': '/', 'data-relative-base-url': './' })
    expect(baseURL).toBe('/proxy/10101/')
    expect(toBrowserURL('/_f/a.png')).toBe('/proxy/10101/_f/a.png')
    expect(toBrowserURL('/demo#tab')).toBe('/proxy/10101/demo#tab')
    expect(toServerURL('/proxy/10101/demo')).toBe('/demo')
  })

  it('finds the base URL from pages below it', () => {
    const { baseURL, toServerURL } = load('/proxy/10101/apps/demo', { 'data-base-url': '/', 'data-relative-base-url': '../' })
    expect(baseURL).toBe('/proxy/10101/')
    expect(toServerURL('/proxy/10101/apps/demo')).toBe('/apps/demo')
  })

  it('maps under a base URL of the server\'s own', () => {
    const { baseURL, toBrowserURL } = load('/proxy/10101/foo/demo', { 'data-base-url': '/foo/', 'data-relative-base-url': './' })
    expect(baseURL).toBe('/proxy/10101/foo/')
    expect(toBrowserURL('/foo/_f/a.png')).toBe('/proxy/10101/foo/_f/a.png')
  })

  it('leaves other URLs alone', () => {
    const { toBrowserURL } = load('/proxy/10101/demo', { 'data-base-url': '/', 'data-relative-base-url': './' })
    expect(toBrowserURL(undefined as unknown as S)).toBeUndefined()
    for (const u of ['https://h2o.ai/a.png', '//cdn.example.com/a.js', 'data:image/png;base64,AAAA', '#tab', '?q=1', 'a.png', ''])
      expect(toBrowserURL(u)).toBe(u)
  })
})
