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

import { S } from './core'

const
  bodyEl = document.getElementsByTagName('body')[0],
  serverBaseURL = bodyEl.getAttribute('data-base-url') ?? '/',
  // Set when resolving relative URLs: the path from this page to the base URL, which a proxy may serve under a prefix the server never sees.
  relativeBase = bodyEl.getAttribute('data-relative-base-url')

export const
  /** The base URL as the browser sees it. */
  baseURL = relativeBase ? new URL(relativeBase, window.location.href).pathname : serverBaseURL,
  /** Maps a path the server sees, under its base URL, to the path the browser sees. Leaves other URLs as they are. */
  toBrowserURL = (url: S): S => url?.startsWith(serverBaseURL) && !url.startsWith('//') ? baseURL + url.substring(serverBaseURL.length) : url,
  /** Maps a path the browser sees, under the base URL, to the path the server sees. */
  toServerURL = (url: S): S => url?.startsWith(baseURL) ? serverBaseURL + url.substring(baseURL.length) : url
