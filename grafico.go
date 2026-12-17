package main

import (
	"fmt"
	"strings"
)

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

func grafico(s Summary) string {
	max := 1.0
	for _, b := range s.Bars {
		if b.Value > max {
			max = b.Value
		}
	}
	h := 90 + len(s.Bars)*44
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\">\n", h)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" rx=\"24\" fill=\"#171208\"/>\n", h)
	fmt.Fprintf(&b, "<text x=\"32\" y=\"48\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\" fill=\"#fbf3e2\">ARA 1180 — Grief Companion</text>\n")
	for i, bar := range s.Bars {
		y := 76 + i*44
		w := int(420 * bar.Value / max)
		label := bar.Label
		if len([]rune(label)) > 30 {
			label = string([]rune(label)[:30])
		}
		fmt.Fprintf(&b, "<text x=\"32\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#fbf3e2\">%s</text>\n", y+17, xmlEsc(label))
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"11\" fill=\"#e7c98a\"/>\n", y, w)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#fbf3e2\">%.0f</text>\n", 312+w, y+17, bar.Value)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
