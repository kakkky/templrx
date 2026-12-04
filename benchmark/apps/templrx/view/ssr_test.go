package view

import (
	"bytes"
	"context"
	"html/template"
	"io"
	"strconv"
	"testing"
)

var htmlTemplate = template.Must(template.New("t").Parse(`<table class="table"><tbody>` +
	`{{range .}}<tr id="r{{.ID}}"><td class="col-md-1">{{.ID}}</td><td class="col-md-4"><a class="lbl">{{.Label}}</a></td><td class="col-md-1"><a class="remove">x</a></td></tr>{{end}}` +
	`</tbody></table>`))

func benchmarkSSR(b *testing.B, render func(io.Writer, []Row) error) {
	for _, n := range []int{10, 1000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			rows := BuildRows(1, n)
			var buf bytes.Buffer
			if err := render(&buf, rows); err != nil {
				b.Fatal(err)
			}
			size := buf.Len()
			b.ReportAllocs()
			for b.Loop() {
				buf.Reset()
				if err := render(&buf, rows); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(size), "bytes/page")
		})
	}
}

func BenchmarkSSRHTMLTemplate(b *testing.B) {
	benchmarkSSR(b, func(w io.Writer, rows []Row) error { return htmlTemplate.Execute(w, rows) })
}

func BenchmarkSSRTempl(b *testing.B) {
	benchmarkSSR(b, func(w io.Writer, rows []Row) error { return SSRTable(rows).Render(context.Background(), w) })
}

func BenchmarkSSRTemplrx(b *testing.B) {
	benchmarkSSR(b, func(w io.Writer, rows []Row) error { return SSRTableRx(rows).Render(context.Background(), w) })
}
