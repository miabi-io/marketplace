/*
 * Copyright 2026 Jonas Kaninda
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

package seo

import (
	"bytes"
	"embed"
	"encoding/json"
	"html/template"
	"strings"

	"github.com/jkaninda/logger"
	"github.com/miabi-io/marketplace/internal/api"
	"github.com/miabi-io/marketplace/internal/catalog"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

//go:embed templates/body.html
var bodyFS embed.FS

var bodyTmpl = template.Must(template.ParseFS(bodyFS, "templates/body.html"))

type listBody struct {
	Heading, Intro string
	Categories     []catalog.CategoryFacet
	Page           catalog.Page
	Prev, Next     string
}

type templateBody struct {
	Entry                  catalog.Listing
	Category, CategorySlug string
	Detail                 api.Detail
	Readme                 template.HTML
}

func execBody(name string, data any) string {
	var b bytes.Buffer
	if err := bodyTmpl.ExecuteTemplate(&b, name, data); err != nil {
		logger.Error("prerender failed", "template", name, "error", err)
		return ""
	}
	return b.String()
}

// READMEs are community-contributed: goldmark drops raw HTML and unsafe link schemes unless told otherwise.
var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(demoteHeadings{}, 100))),
)

// demoteHeadings keeps the page's own h1 the only one; MarkdownView.vue does the same.
type demoteHeadings struct{}

func (demoteHeadings) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level < 6 {
			h.Level++
		}
	}
}

func renderMarkdown(src string) template.HTML {
	if strings.TrimSpace(src) == "" {
		return ""
	}
	var b bytes.Buffer
	if err := markdown.Convert([]byte(src), &b); err != nil {
		return ""
	}
	return template.HTML(b.String())
}

// seedScript carries the API answers the SPA asks for first, so mounting it repaints the page without a loading state.
func seedScript(seed map[string]any) string {
	if len(seed) == 0 {
		return ""
	}
	data, err := json.Marshal(seed)
	if err != nil {
		return ""
	}
	return `<script type="application/json" id="seed">` + string(data) + `</script>`
}
