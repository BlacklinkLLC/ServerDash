package api

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"serverdash/internal/store"
)

// auditWriter streams an export as CSV or as a JSON array.
type auditWriter struct {
	csv *csv.Writer
	raw io.Writer
	n   int
}

func newAuditWriter(w http.ResponseWriter, format string) *auditWriter {
	if format == "json" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, "[")
		return &auditWriter{raw: w}
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	c := csv.NewWriter(w)
	_ = c.Write([]string{"time", "user", "role", "action", "target", "result", "ip", "detail"})
	return &auditWriter{csv: c}
}

func (a *auditWriter) add(e store.AuditEntry) {
	if a.csv != nil {
		_ = a.csv.Write([]string{e.At.Format(time.RFC3339), csvCell(e.User), e.Role, e.Action, csvCell(e.Target), e.Result, e.IP, csvCell(e.Detail)})
		return
	}
	if a.n > 0 {
		_, _ = io.WriteString(a.raw, ",")
	}
	a.n++
	b, _ := json.Marshal(e)
	_, _ = a.raw.Write(append([]byte("\n"), b...))
}

func (a *auditWriter) finish() {
	if a.csv != nil {
		a.csv.Flush()
		return
	}
	_, _ = io.WriteString(a.raw, "\n]\n")
}

// csvCell stops spreadsheets from running a cell as a formula. Names in the
// log can come from people who shouldn't get to do that to an admin.
func csvCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
