package options

import (
	"context"
	"io"
	"strings"

	"github.com/goark/errs"
	"github.com/goark/ml/ecode"
	"github.com/goark/ml/facade/history"
	"github.com/goark/ml/makelink"
	"github.com/goark/webinfo"
)

// Options holds settings for link generation.
type Options struct {
	linkStyle   makelink.Style
	hist        *history.HistoryFile
	userAgent   string
	forceHTTP11 bool
}

// New returns a new Options instance.
func New(s makelink.Style, hist *history.HistoryFile, userAgent string, forceHTTP11 bool) *Options {
	if hist == nil {
		hist = history.NewFile(0, "")
	}
	if userAgent == "" {
		userAgent = strings.Join([]string{webinfo.DefaultUserAgent(), "ml/1.0 (+https://github.com/goark/ml)"}, " ")
	}
	return &Options{linkStyle: s, hist: hist, userAgent: userAgent, forceHTTP11: forceHTTP11}
}

// History returns the history store.
func (c *Options) History() *history.HistoryFile { return c.hist }

// MakeLink creates an encoded link from the given URL.
func (c *Options) MakeLink(ctx context.Context, urlStr string) (io.Reader, error) {
	if c == nil {
		return nil, errs.Wrap(ecode.ErrNullPointer)
	}
	lnk, err := makelink.New(ctx, urlStr, c.userAgent, c.forceHTTP11)
	if err != nil {
		return nil, errs.Wrap(err)
	}
	c.History().Add(urlStr)
	return lnk.Encode(c.linkStyle), nil
}

/* Copyright 2017-2026 Spiegel
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * 	http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
