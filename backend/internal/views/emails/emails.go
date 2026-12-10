// Package emails renders the transactional emails queued in the email_outbox table.
// Each template is one file in templates/ with three sections (subject, html, text).
package emails

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"io/fs"
	"strings"
	texttemplate "text/template"
)

//go:embed templates/*.tmpl
var files embed.FS

// Rendered is a finished email body.
type Rendered struct {
	Subject string
	HTML    string
	Text    string
}

type compiled struct {
	subject *texttemplate.Template
	html    *htmltemplate.Template
	text    *texttemplate.Template
}

var registry = mustLoad()

// Names lists the available templates.
func Names() []string {
	out := make([]string, 0, len(registry))
	for n := range registry {
		out = append(out, n)
	}
	return out
}

// Has reports whether a template exists.
func Has(name string) bool { _, ok := registry[name]; return ok }

// Render fills a template with the payload of an outbox row. HTML output is auto-escaped, so a
// donor or campaign name can never inject markup.
func Render(name string, data map[string]string) (Rendered, error) {
	c, ok := registry[name]
	if !ok {
		return Rendered{}, fmt.Errorf("emails: unknown template %q", name)
	}
	if data == nil {
		data = map[string]string{}
	}
	var subj, html, text bytes.Buffer
	if err := c.subject.Execute(&subj, data); err != nil {
		return Rendered{}, err
	}
	if err := c.html.Execute(&html, data); err != nil {
		return Rendered{}, err
	}
	if err := c.text.Execute(&text, data); err != nil {
		return Rendered{}, err
	}
	return Rendered{
		Subject: strings.TrimSpace(strings.NewReplacer("\r", " ", "\n", " ").Replace(subj.String())),
		HTML:    layoutTop + html.String() + layoutBottom,
		Text:    strings.TrimSpace(text.String()) + "\n\n— Trust-NGO · Every rupee, traced.\n",
	}, nil
}

const layoutTop = `<!doctype html><html><body style="margin:0;background:#F8FAFC;font-family:Inter,Arial,sans-serif;color:#0F172A">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center" style="padding:24px 12px">
<table role="presentation" width="560" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border:1px solid #E2E8F0;border-radius:8px">
<tr><td style="padding:16px 24px;background:#0F766E;color:#ffffff;font-size:18px;font-weight:600;border-radius:8px 8px 0 0">Trust-NGO</td></tr>
<tr><td style="padding:24px;font-size:15px;line-height:1.6">`

const layoutBottom = `</td></tr>
<tr><td style="padding:16px 24px;font-size:12px;color:#64748B;border-top:1px solid #E2E8F0">Trust-NGO · Every rupee, traced.</td></tr>
</table></td></tr></table></body></html>`

func mustLoad() map[string]compiled {
	entries, err := fs.ReadDir(files, "templates")
	if err != nil {
		panic(err)
	}
	out := make(map[string]compiled, len(entries))
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".tmpl")
		raw, err := files.ReadFile("templates/" + e.Name())
		if err != nil {
			panic(err)
		}
		sections := split(string(raw))
		for _, k := range []string{"subject", "html", "text"} {
			if strings.TrimSpace(sections[k]) == "" {
				panic(fmt.Sprintf("emails: template %s has no %s section", name, k))
			}
		}
		out[name] = compiled{
			subject: texttemplate.Must(texttemplate.New(name + ".subject").Option("missingkey=zero").Parse(sections["subject"])),
			html:    htmltemplate.Must(htmltemplate.New(name + ".html").Option("missingkey=zero").Parse(sections["html"])),
			text:    texttemplate.Must(texttemplate.New(name + ".text").Option("missingkey=zero").Parse(sections["text"])),
		}
	}
	return out
}

// split cuts a template file at its "--- name ---" marker lines.
func split(raw string) map[string]string {
	out := map[string]string{}
	var cur string
	var b strings.Builder
	flush := func() {
		if cur != "" {
			out[cur] = b.String()
		}
		b.Reset()
	}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "--- ") && strings.HasSuffix(t, " ---") {
			flush()
			cur = strings.TrimSpace(t[4 : len(t)-4])
			continue
		}
		if cur != "" {
			b.WriteString(line + "\n")
		}
	}
	flush()
	return out
}
