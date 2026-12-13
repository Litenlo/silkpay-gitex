//go:build js && wasm

package main

// GitHub Pages runs the same Go handlers in a dedicated browser worker.
// No application data is sent to GitHub. SQL.js owns the tab's SQLite engine.
import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"syscall/js"
)

type browserDriver struct{}
type connection struct{ db js.Value }
type results struct {
	columns []string
	rows    js.Value
	index   int
}

func (browserDriver) Open(name string) (driver.Conn, error) {
	if name != ":memory:" {
		return nil, errors.New("browser supports in-memory SQLite only")
	}
	return &connection{js.Global().Get("ledger")}, nil
}

func (c *connection) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *connection) Close() error                        { return nil }
func (c *connection) Begin() (driver.Tx, error)           { _, err := c.execute("BEGIN", nil); return c, err }
func (c *connection) Commit() error                       { _, err := c.execute("COMMIT", nil); return err }
func (c *connection) Rollback() error                     { _, err := c.execute("ROLLBACK", nil); return err }

func (c *connection) execute(query string, args []driver.NamedValue) (out js.Value, err error) {
	defer func() {
		if fault := recover(); fault != nil {
			err = fmt.Errorf("sqlite: %v", fault)
		}
	}()
	if len(args) == 0 {
		return c.db.Call("exec", query), nil
	}
	params := make([]any, len(args))
	for i, binding := range args {
		switch v := binding.Value.(type) {
		case []byte:
			blob := js.Global().Get("Uint8Array").New(len(v))
			js.CopyBytesToJS(blob, v)
			params[i] = blob
		case int64:
			if v > 1<<53-1 || v < -(1<<53-1) {
				return out, errors.New("integer outside browser range")
			}
			params[i] = float64(v)
		default:
			params[i] = v
		}
	}
	return c.db.Call("exec", query, params), nil
}

func (c *connection) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if _, err := c.execute(query, args); err != nil {
		return nil, err
	}
	return driver.RowsAffected(c.db.Call("getRowsModified").Int()), nil
}

func (c *connection) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := c.execute(query, args)
	if err != nil {
		return nil, err
	}
	if data.Length() == 0 {
		return &results{}, nil
	}
	table := data.Index(0)
	names := table.Get("columns")
	r := &results{rows: table.Get("values")}
	for i := 0; i < names.Length(); i++ {
		r.columns = append(r.columns, names.Index(i).String())
	}
	return r, nil
}
func (r *results) Columns() []string { return r.columns }
func (r *results) Close() error      { return nil }
func (r *results) Next(dest []driver.Value) error {
	if r.rows.IsUndefined() || r.index == r.rows.Length() {
		return io.EOF
	}
	row := r.rows.Index(r.index)
	r.index++
	for i := range dest {
		v := row.Index(i)
		switch v.Type() {
		case js.TypeString:
			dest[i] = v.String()
		case js.TypeNull:
			dest[i] = nil
		case js.TypeNumber:
			n := v.Float()
			if float64(int64(n)) == n {
				dest[i] = int64(n)
			} else {
				dest[i] = n
			}
		case js.TypeObject:
			b := make([]byte, v.Length())
			js.CopyBytesToGo(b, v)
			dest[i] = b
		default:
			return errors.New("unexpected SQLite type")
		}
	}
	return nil
}

type browserResponse struct {
	bytes.Buffer
	header http.Header
	status int
}

func (r *browserResponse) Header() http.Header    { return r.header }
func (r *browserResponse) WriteHeader(status int) { r.status = status }

func runShowcase() error {
	sql.Register("sqlite", browserDriver{})
	db, err := openDemoDB(context.Background(), ":memory:", "demo-only")
	if err != nil {
		return err
	}
	defer db.Close()
	mux := http.NewServeMux()
	newCustomerAPI(db).registerBankAPI(mux)
	call := js.FuncOf(func(_ js.Value, args []js.Value) any {
		r, err := http.NewRequest(args[0].String(), args[1].String(), strings.NewReader(args[2].String()))
		if err != nil || !strings.HasPrefix(r.URL.Path, "/api/") {
			return nil
		}
		r.Header.Set("Content-Type", "application/json")
		if value := args[3].String(); value != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: value})
		}
		w := &browserResponse{header: make(http.Header), status: 200}
		mux.ServeHTTP(w, r)
		result := map[string]any{"status": w.status, "body": w.String()}
		for _, cookie := range (&http.Response{Header: w.header}).Cookies() {
			if cookie.Name == sessionCookie {
				result["session"] = cookie.Value
			}
		}
		return result
	})
	defer call.Release()
	js.Global().Call("bankReady", call)
	select {}
}
